package wa

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"syncgame/api/internal/game"
)

// Rimbra sends through Rimbra's WhatsApp API (Social notifications). It links
// an ordinary number, so it can only send text: buttons and lists are turned
// into numbered options with RenderText.
type Rimbra struct {
	Key     string
	From    string // optional sender number; empty = the workspace's latest
	BaseURL string
	HTTP    *http.Client
}

func NewRimbra(key, from string) *Rimbra {
	return &Rimbra{Key: key, From: from, BaseURL: "https://api.rimbra.app/ntf/v1", HTTP: RimbraHTTPClient()}
}

// RimbraHTTPClient talks to Rimbra's API over HTTP/1.1 and IPv4. From inside
// Rimbra's hosting, requests with Go's defaults connected but never got an
// answer, while the same API answered at once from outside.
func RimbraHTTPClient() *http.Client {
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	tr := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: func(ctx context.Context, _, addr string) (net.Conn, error) {
			return dialer.DialContext(ctx, "tcp4", addr)
		},
		ForceAttemptHTTP2:     false,
		TLSNextProto:          map[string]func(string, *tls.Conn) http.RoundTripper{},
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 25 * time.Second,
		MaxIdleConnsPerHost:   4,
		IdleConnTimeout:       60 * time.Second,
	}
	return &http.Client{Transport: tr, Timeout: 30 * time.Second}
}

func plus(phone string) string {
	d := Digits(phone)
	if d == "" {
		return ""
	}
	return "+" + d
}

func (c *Rimbra) Send(ctx context.Context, to string, m game.Message) (string, error) {
	body := map[string]any{"channel": "whatsapp", "to": plus(to), "content": map[string]string{"text": RenderText(m)}}
	if c.From != "" {
		body["from"] = plus(c.From)
	}
	raw, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/messages", bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode/100 != 2 {
		return "", fmt.Errorf("rimbra whatsapp %d: %s", resp.StatusCode, strings.TrimSpace(string(out)))
	}
	var msg struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(out, &msg); err != nil || msg.ID == "" {
		return "", fmt.Errorf("rimbra whatsapp: unexpected response %s", strconv.Quote(string(out)))
	}
	return msg.ID, nil
}

// RenderText turns a message into plain WhatsApp text, numbering any options.
func RenderText(m game.Message) string {
	var b strings.Builder
	b.WriteString(m.Body)
	switch m.Kind {
	case "buttons":
		b.WriteString("\n")
		for i, btn := range m.Buttons {
			fmt.Fprintf(&b, "\n*%d* · %s", i+1, btn.Title)
		}
		if len(m.Buttons) > 1 {
			b.WriteString("\n\n_Reply with a number._")
		} else if len(m.Buttons) == 1 {
			b.WriteString("\n\n_Reply 1._")
		}
	case "list":
		b.WriteString("\n")
		for i, r := range m.Rows {
			fmt.Fprintf(&b, "\n*%d* · %s", i+1, r.Title)
			if r.Description != "" {
				b.WriteString(" — " + r.Description)
			}
		}
		b.WriteString("\n\n_Reply with a number._")
	}
	return b.String()
}

// OptionIDs are the reply IDs a numbered message offers, in order.
func OptionIDs(m game.Message) []string {
	var ids []string
	for _, b := range m.Buttons {
		ids = append(ids, b.ID)
	}
	for _, r := range m.Rows {
		ids = append(ids, r.ID)
	}
	return ids
}

// Digits keeps only the digits of a phone number.
func Digits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ValidRimbraSignature checks X-Rimbra-Signature: sha256=HMAC(secret, "{timestamp}.{body}"),
// rejecting timestamps more than five minutes away to stop replays.
func ValidRimbraSignature(secret string, body []byte, timestamp, signature string, now time.Time) bool {
	if secret == "" {
		return false
	}
	ts, err := strconv.ParseFloat(timestamp, 64)
	if err != nil || math.Abs(float64(now.Unix())-ts) > 300 {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)
	want := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(want), []byte(signature))
}

// RimbraEvent is a webhook request: {event, created_at, data}.
type RimbraEvent struct {
	Event     string         `json:"event"`
	CreatedAt string         `json:"created_at"`
	Data      map[string]any `json:"data"`
}

// The incoming-message fields are read loosely, trying the likely names,
// because Rimbra's docs don't list them.
func pick(m map[string]any, paths ...string) string {
	for _, p := range paths {
		var cur any = m
		for _, k := range strings.Split(p, ".") {
			mm, ok := cur.(map[string]any)
			if !ok {
				cur = nil
				break
			}
			cur = mm[k]
		}
		switch v := cur.(type) {
		case string:
			if v != "" {
				return v
			}
		case float64:
			return strconv.FormatFloat(v, 'f', -1, 64)
		}
	}
	return ""
}

// Inbound reads a message.received event. ok is false when no sender was found.
func (e RimbraEvent) Inbound() (in Inbound, ok bool) {
	d := e.Data
	in.ID = pick(d, "id", "message_id", "message.id", "wamid")
	in.From = Digits(pick(d, "from", "phone", "sender", "from_phone", "contact.phone", "contact.number", "sender.phone", "message.from"))
	in.Name = pick(d, "name", "contact.name", "sender.name", "profile_name", "push_name", "pushname", "contact.push_name")
	in.Text = pick(d, "text", "body", "content.text", "message.text", "message.body", "text.body")
	return in, in.From != ""
}

// MessageID is the message a message.sent or message.failed event is about.
func (e RimbraEvent) MessageID() string {
	return pick(e.Data, "id", "message_id", "message.id")
}

// Keys lists the data field names, for logging an event we could not read
// without logging anyone's number or words.
func (e RimbraEvent) Keys() []string {
	var ks []string
	for k := range e.Data {
		ks = append(ks, k)
	}
	return ks
}

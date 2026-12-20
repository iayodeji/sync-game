// Package wa talks to the WhatsApp Cloud API: it verifies and parses
// webhooks and sends text, reply-button and list messages.
package wa

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"syncgame/api/internal/game"
)

// Sender delivers one message and returns the provider's message ID.
type Sender interface {
	Send(ctx context.Context, to string, m game.Message) (string, error)
}

// ValidSignature checks the X-Hub-Signature-256 header against the app secret.
func ValidSignature(secret string, body []byte, header string) bool {
	sig, err := hex.DecodeString(strings.TrimPrefix(header, "sha256="))
	if err != nil || len(sig) == 0 {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hmac.Equal(sig, mac.Sum(nil))
}

// ---- webhook payload ----

type Webhook struct {
	Entry []struct {
		Changes []struct {
			Value struct {
				Contacts []struct {
					Profile struct {
						Name string `json:"name"`
					} `json:"profile"`
					WaID string `json:"wa_id"`
				} `json:"contacts"`
				Messages []struct {
					ID        string `json:"id"`
					From      string `json:"from"`
					Timestamp string `json:"timestamp"`
					Type      string `json:"type"`
					Text      struct {
						Body string `json:"body"`
					} `json:"text"`
					Interactive struct {
						Type        string `json:"type"`
						ButtonReply struct {
							ID    string `json:"id"`
							Title string `json:"title"`
						} `json:"button_reply"`
						ListReply struct {
							ID    string `json:"id"`
							Title string `json:"title"`
						} `json:"list_reply"`
					} `json:"interactive"`
					Button struct {
						Text    string `json:"text"`
						Payload string `json:"payload"`
					} `json:"button"`
				} `json:"messages"`
				Statuses []struct {
					ID          string `json:"id"`
					Status      string `json:"status"`
					RecipientID string `json:"recipient_id"`
				} `json:"statuses"`
			} `json:"value"`
		} `json:"changes"`
	} `json:"entry"`
}

// Inbound is a player's message, flattened.
type Inbound struct {
	ID      string
	From    string
	Name    string
	Text    string // free text, if any
	ReplyID string // button or list reply ID, if any
}

// Status is a delivery receipt for a message we sent.
type Status struct {
	MessageID string
	Status    string // sent, delivered, read, failed
	To        string
}

func (w Webhook) Parse() ([]Inbound, []Status) {
	var ins []Inbound
	var sts []Status
	for _, e := range w.Entry {
		for _, c := range e.Changes {
			names := map[string]string{}
			for _, ct := range c.Value.Contacts {
				names[ct.WaID] = ct.Profile.Name
			}
			for _, m := range c.Value.Messages {
				in := Inbound{ID: m.ID, From: m.From, Name: names[m.From]}
				switch m.Type {
				case "text":
					in.Text = m.Text.Body
				case "interactive":
					in.ReplyID = m.Interactive.ButtonReply.ID + m.Interactive.ListReply.ID
					in.Text = m.Interactive.ButtonReply.Title + m.Interactive.ListReply.Title
				case "button":
					in.ReplyID, in.Text = m.Button.Payload, m.Button.Text
				default:
					in.Text = "" // stickers, images and so on still count as a Snap reply
				}
				ins = append(ins, in)
			}
			for _, s := range c.Value.Statuses {
				sts = append(sts, Status{MessageID: s.ID, Status: s.Status, To: s.RecipientID})
			}
		}
	}
	return ins, sts
}

// ---- Cloud API sender ----

type Cloud struct {
	PhoneNumberID string
	Token         string
	APIVersion    string // e.g. v21.0
	HTTP          *http.Client
}

func NewCloud(phoneNumberID, token, version string) *Cloud {
	if version == "" {
		version = "v21.0"
	}
	return &Cloud{PhoneNumberID: phoneNumberID, Token: token, APIVersion: version,
		HTTP: &http.Client{Timeout: 10 * time.Second}}
}

// Payload builds the Cloud API JSON body for a message.
func Payload(to string, m game.Message) map[string]any {
	base := map[string]any{"messaging_product": "whatsapp", "recipient_type": "individual", "to": to}
	switch m.Kind {
	case "buttons":
		btns := make([]map[string]any, 0, len(m.Buttons))
		for _, b := range m.Buttons {
			btns = append(btns, map[string]any{"type": "reply", "reply": map[string]string{"id": b.ID, "title": b.Title}})
		}
		base["type"] = "interactive"
		base["interactive"] = map[string]any{"type": "button", "body": map[string]string{"text": m.Body},
			"action": map[string]any{"buttons": btns}}
	case "list":
		rows := make([]map[string]string, 0, len(m.Rows))
		for _, r := range m.Rows {
			row := map[string]string{"id": r.ID, "title": r.Title}
			if r.Description != "" {
				row["description"] = r.Description
			}
			rows = append(rows, row)
		}
		base["type"] = "interactive"
		base["interactive"] = map[string]any{"type": "list", "body": map[string]string{"text": m.Body},
			"action": map[string]any{"button": m.ListButton, "sections": []map[string]any{{"title": "Decks", "rows": rows}}}}
	default:
		base["type"] = "text"
		base["text"] = map[string]any{"body": m.Body, "preview_url": strings.Contains(m.Body, "https://")}
	}
	return base
}

func (c *Cloud) Send(ctx context.Context, to string, m game.Message) (string, error) {
	body, _ := json.Marshal(Payload(to, m))
	url := fmt.Sprintf("https://graph.facebook.com/%s/%s/messages", c.APIVersion, c.PhoneNumberID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode/100 != 2 {
		return "", fmt.Errorf("whatsapp %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var out struct {
		Messages []struct {
			ID string `json:"id"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || len(out.Messages) == 0 {
		return "", fmt.Errorf("whatsapp: unexpected response %s", strconv.Quote(string(raw)))
	}
	return out.Messages[0].ID, nil
}

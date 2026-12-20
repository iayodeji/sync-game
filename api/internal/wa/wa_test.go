package wa

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"testing"
	"time"

	"syncgame/api/internal/game"
)

func TestValidSignature(t *testing.T) {
	body := []byte(`{"x":1}`)
	mac := hmac.New(sha256.New, []byte("secret"))
	mac.Write(body)
	good := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if !ValidSignature("secret", body, good) {
		t.Fatal("valid signature rejected")
	}
	for _, bad := range []string{"", "sha256=", "sha256=00", good + "00"} {
		if ValidSignature("secret", body, bad) {
			t.Fatalf("accepted %q", bad)
		}
	}
	if ValidSignature("other", body, good) {
		t.Fatal("accepted signature for another secret")
	}
}

func TestParseWebhook(t *testing.T) {
	raw := `{"entry":[{"changes":[{"value":{
	  "contacts":[{"profile":{"name":"Tolu Ade"},"wa_id":"2348011111111"}],
	  "messages":[
	    {"id":"m1","from":"2348011111111","type":"text","text":{"body":"play"}},
	    {"id":"m2","from":"2348011111111","type":"interactive","interactive":{"type":"button_reply","button_reply":{"id":"a:1:0","title":"Party jollof"}}},
	    {"id":"m3","from":"2348011111111","type":"interactive","interactive":{"type":"list_reply","list_reply":{"id":"deck:squad","title":"Squad"}}}
	  ],
	  "statuses":[{"id":"wamid.1","status":"delivered","recipient_id":"2348022222222"}]
	}}]}]}`
	var w Webhook
	if err := json.Unmarshal([]byte(raw), &w); err != nil {
		t.Fatal(err)
	}
	ins, sts := w.Parse()
	if len(ins) != 3 || len(sts) != 1 {
		t.Fatalf("got %d messages and %d statuses", len(ins), len(sts))
	}
	if ins[0].Text != "play" || ins[0].Name != "Tolu Ade" {
		t.Fatalf("text message %+v", ins[0])
	}
	if ins[1].ReplyID != "a:1:0" || ins[2].ReplyID != "deck:squad" {
		t.Fatalf("replies %+v %+v", ins[1], ins[2])
	}
	if sts[0].MessageID != "wamid.1" || sts[0].Status != "delivered" {
		t.Fatalf("status %+v", sts[0])
	}
}

func TestPayloadShapes(t *testing.T) {
	btn := Payload("1", game.Message{Kind: "buttons", Body: "Q?", Buttons: []game.Button{{ID: "a:1:0", Title: "A"}}})
	if btn["type"] != "interactive" {
		t.Fatalf("buttons payload %v", btn)
	}
	list := Payload("1", game.Message{Kind: "list", Body: "Pick", ListButton: "See decks", Rows: []game.Row{{ID: "deck:x", Title: "X"}}})
	raw, _ := json.Marshal(list)
	if !json.Valid(raw) || list["type"] != "interactive" {
		t.Fatalf("list payload %s", raw)
	}
	txt := Payload("1", game.Message{Kind: "text", Body: "hi"})
	if txt["type"] != "text" {
		t.Fatalf("text payload %v", txt)
	}
}

func TestRenderTextNumbersOptions(t *testing.T) {
	got := RenderText(game.Message{Kind: "buttons", Body: "*Round 1*\nParty jollof or home jollof?",
		Buttons: []game.Button{{ID: "a:1:0", Title: "Party jollof"}, {ID: "a:1:1", Title: "Home jollof"}, {ID: "a:1:2", Title: "Both"}}})
	want := "*Round 1*\nParty jollof or home jollof?\n\n*1* · Party jollof\n*2* · Home jollof\n*3* · Both\n\n_Reply with a number._"
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	if ids := OptionIDs(game.Message{Kind: "list", Rows: []game.Row{{ID: "deck:a"}, {ID: "deck:b"}}}); len(ids) != 2 || ids[1] != "deck:b" {
		t.Fatalf("ids %v", ids)
	}
	if RenderText(game.Message{Kind: "text", Body: "hi"}) != "hi" {
		t.Fatal("plain text changed")
	}
}

func TestValidRimbraSignature(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	ts := "1800000000"
	body := []byte(`{"event":"message.received"}`)
	mac := hmac.New(sha256.New, []byte("whsec_test"))
	mac.Write([]byte(ts + "." + string(body)))
	sig := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if !ValidRimbraSignature("whsec_test", body, ts, sig, now) {
		t.Fatal("valid signature rejected")
	}
	if ValidRimbraSignature("whsec_test", body, ts, sig, now.Add(10*time.Minute)) {
		t.Fatal("old timestamp accepted")
	}
	if ValidRimbraSignature("whsec_other", body, ts, sig, now) || ValidRimbraSignature("", body, ts, sig, now) {
		t.Fatal("wrong secret accepted")
	}
	if ValidRimbraSignature("whsec_test", []byte(`{"event":"x"}`), ts, sig, now) {
		t.Fatal("changed body accepted")
	}
}

func TestRimbraInboundShapes(t *testing.T) {
	for _, raw := range []string{
		`{"event":"message.received","data":{"id":"m1","from":"+2348011111111","name":"Tolu","text":"2"}}`,
		`{"event":"message.received","data":{"message_id":"m1","contact":{"phone":"2348011111111","name":"Tolu"},"content":{"text":"2"}}}`,
	} {
		var ev RimbraEvent
		if err := json.Unmarshal([]byte(raw), &ev); err != nil {
			t.Fatal(err)
		}
		in, ok := ev.Inbound()
		if !ok || in.From != "2348011111111" || in.Text != "2" || in.Name != "Tolu" || in.ID != "m1" {
			t.Fatalf("%s -> %+v", raw, in)
		}
	}
}

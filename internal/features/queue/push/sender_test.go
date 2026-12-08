package queue_push

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/Vadick-do/table_flow/internal/core/domain"
)

func TestSendCall(t *testing.T) {
	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	sender, err := New(public, private, "mailto:push@example.com")
	if err != nil {
		t.Fatal(err)
	}
	receiver, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	auth := make([]byte, 16)
	if _, err := rand.Read(auth); err != nil {
		t.Fatal(err)
	}
	sub := domain.PushSubscription{
		Endpoint: "https://fcm.googleapis.com/fcm/send/test",
		P256dh:   base64.RawURLEncoding.EncodeToString(receiver.PublicKey().Bytes()),
		Auth:     base64.RawURLEncoding.EncodeToString(auth),
	}
	if !ValidSubscription(sub) {
		t.Fatal("valid browser subscription was rejected")
	}
	for _, endpoint := range []string{
		"http://fcm.googleapis.com/fcm/send/test",
		"https://fcm.googleapis.com@localhost/test",
		"https://updates.push.services.mozilla.com.example.com/test",
		"https://fcm.googleapis.com:444/test",
	} {
		invalid := sub
		invalid.Endpoint = endpoint
		if ValidSubscription(invalid) {
			t.Errorf("unexpectedly accepted %q", endpoint)
		}
	}

	deadline := time.Now().Add(time.Minute)
	entry := domain.QueueEntry{SessionToken: strings.Repeat("a", 64), TicketNumber: "A-12", HoldUntil: &deadline}
	providerStatus := http.StatusCreated
	calls := 0
	sender.options.HTTPClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		calls++
		if request.Method != "POST" || request.URL.String() != sub.Endpoint ||
			request.Header.Get("Content-Encoding") != "aes128gcm" ||
			!strings.HasPrefix(request.Header.Get("Authorization"), "vapid ") || request.Header.Get("TTL") == "" {
			t.Fatal("invalid Web Push request")
		}

		body, err := io.ReadAll(request.Body)
		if err != nil {
			t.Fatal(err)
		}
		payload := decryptPush(t, body, receiver, auth)
		if payload["path"] != "/ticket/"+entry.SessionToken || payload["number"] != entry.TicketNumber {
			t.Fatal("notification must open the called ticket")
		}
		return &http.Response{StatusCode: providerStatus, Body: http.NoBody}, nil
	})}

	if sent, expired := sender.Send(context.Background(), entry, sub); !sent || expired {
		t.Fatal("provider accepted a notification")
	}
	providerStatus = http.StatusGone
	if sent, expired := sender.Send(context.Background(), entry, sub); sent || !expired {
		t.Fatal("provider reported an expired subscription")
	}
	deadline = time.Now().Add(-time.Second)
	if sent, expired := sender.Send(context.Background(), entry, sub); sent || expired || calls != 2 {
		t.Fatal("an expired call must not send a notification")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) { return f(request) }

func decryptPush(t *testing.T, body []byte, receiver *ecdh.PrivateKey, auth []byte) map[string]string {
	t.Helper()
	const headerLength = 21
	if len(body) <= headerLength || len(body) <= headerLength+int(body[20]) {
		t.Fatal("invalid encrypted record")
	}
	keyEnd := headerLength + int(body[20])
	senderKey, err := ecdh.P256().NewPublicKey(body[headerLength:keyEnd])
	if err != nil {
		t.Fatal(err)
	}
	shared, err := receiver.ECDH(senderKey)
	if err != nil {
		t.Fatal(err)
	}
	contextInfo := append([]byte("WebPush: info\x00"), receiver.PublicKey().Bytes()...)
	contextInfo = append(contextInfo, senderKey.Bytes()...)
	derive := func(secret, salt []byte, info string, length int) []byte {
		key, err := hkdf.Key(sha256.New, secret, salt, info, length)
		if err != nil {
			t.Fatal(err)
		}
		return key
	}
	ikm := derive(shared, auth, string(contextInfo), 32)
	block, err := aes.NewCipher(derive(ikm, body[:16], "Content-Encoding: aes128gcm\x00", 16))
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	data, err := gcm.Open(nil, derive(ikm, body[:16], "Content-Encoding: nonce\x00", 12), body[keyEnd:], nil)
	if err != nil {
		t.Fatal(err)
	}
	data = bytes.TrimRight(data, "\x00")
	if len(data) == 0 || data[len(data)-1] != 2 {
		t.Fatal("invalid Web Push padding")
	}
	var payload map[string]string
	if err := json.Unmarshal(data[:len(data)-1], &payload); err != nil {
		t.Fatal(err)
	}
	return payload
}

package queue_push

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/Vadick-do/table_flow/internal/core/domain"
)

type Sender struct {
	PublicKey string
	options   webpush.Options
}

func New(publicKey, privateKey, subject string) (*Sender, error) {
	if publicKey == "" && privateKey == "" && subject == "" {
		return &Sender{}, nil
	}
	privateBytes, err := decodeKey(privateKey)
	if err != nil {
		return nil, fmt.Errorf("invalid WEB_PUSH_PRIVATE_KEY")
	}
	key, err := ecdh.P256().NewPrivateKey(privateBytes)
	publicBytes, publicErr := decodeKey(publicKey)
	if err != nil || publicErr != nil || !bytes.Equal(key.PublicKey().Bytes(), publicBytes) {
		return nil, fmt.Errorf("WEB_PUSH_PUBLIC_KEY and WEB_PUSH_PRIVATE_KEY must be a VAPID key pair")
	}

	contact := strings.TrimPrefix(subject, "mailto:")
	if address, err := mail.ParseAddress(contact); err == nil && address.Address == contact {
		subject = contact
	} else if site, err := url.Parse(subject); err != nil || site.Scheme != "https" || site.Hostname() == "" || site.User != nil {
		return nil, fmt.Errorf("WEB_PUSH_SUBJECT must be an email address or HTTPS URL")
	}

	return &Sender{PublicKey: publicKey, options: webpush.Options{
		Subscriber: subject, VAPIDPublicKey: publicKey, VAPIDPrivateKey: privateKey,
		HTTPClient: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		Urgency:    webpush.UrgencyHigh,
	}}, nil
}

func ValidSubscription(subscription domain.PushSubscription) bool {
	endpoint, err := url.Parse(subscription.Endpoint)
	if err != nil || len(subscription.Endpoint) > 2048 || endpoint.Scheme != "https" ||
		endpoint.User != nil || endpoint.Fragment != "" || endpoint.Path == "" ||
		(endpoint.Port() != "" && endpoint.Port() != "443") {
		return false
	}

	host := strings.ToLower(endpoint.Hostname())
	if host != "fcm.googleapis.com" && host != "push.services.mozilla.com" &&
		!strings.HasSuffix(host, ".push.services.mozilla.com") &&
		!strings.HasSuffix(host, ".push.apple.com") &&
		!strings.HasSuffix(host, ".notify.windows.com") {
		return false
	}
	publicKey, publicErr := decodeKey(subscription.P256dh)
	auth, authErr := decodeKey(subscription.Auth)
	_, curveErr := ecdh.P256().NewPublicKey(publicKey)
	return publicErr == nil && curveErr == nil && authErr == nil && len(auth) == 16
}

func decodeKey(value string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(strings.TrimRight(value, "="))
}

// Send reports whether the provider accepted the message and whether the endpoint expired.
func (s *Sender) Send(ctx context.Context, entry domain.QueueEntry, sub domain.PushSubscription) (sent, expired bool) {
	if entry.HoldUntil == nil || !ValidSubscription(sub) {
		return false, false
	}
	ttl := int(time.Until(*entry.HoldUntil).Seconds())
	if ttl <= 0 {
		return false, false
	}
	payload, _ := json.Marshal(struct {
		Path   string `json:"path"`
		Number string `json:"number"`
	}{Path: "/ticket/" + entry.SessionToken, Number: entry.TicketNumber})

	options := s.options
	options.TTL = ttl
	response, err := webpush.SendNotificationWithContext(ctx, payload, &webpush.Subscription{
		Endpoint: sub.Endpoint,
		Keys:     webpush.Keys{P256dh: sub.P256dh, Auth: sub.Auth},
	}, &options)
	if err != nil {
		return false, false
	}
	defer response.Body.Close()
	return response.StatusCode >= 200 && response.StatusCode < 300,
		response.StatusCode == http.StatusNotFound || response.StatusCode == http.StatusGone
}

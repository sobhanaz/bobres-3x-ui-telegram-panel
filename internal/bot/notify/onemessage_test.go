package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	corev1 "github.com/sobhanaz/bobres-3x-ui-telegram-panel/gen/proto/core/v1"
	"github.com/sobhanaz/bobres-3x-ui-telegram-panel/internal/bot/i18n"
	"github.com/sobhanaz/bobres-3x-ui-telegram-panel/internal/bot/settings"
	"github.com/sobhanaz/bobres-3x-ui-telegram-panel/internal/bot/tg"
	"github.com/sobhanaz/bobres-3x-ui-telegram-panel/internal/events"
	"google.golang.org/grpc"
)

var qrPNG = []byte("\x89PNG-qr-of-the-link")

const (
	germanyConfig = "vless://u@de.example:443?security=tls#Germany-abc"
	turkeyConfig  = "vless://u@tr.example:443?security=tls&type=tcp#turkey-tcp-tls-abc"
)

// cardNotifier is bundleNotifier whose service has a QR code, a page and two configs, the owner's words picking the Turkey one.
func cardNotifier(t *testing.T) (*Notifier, *bundleCore, *fakeTG, *settings.Store) {
	t.Helper()
	n, core, tgf, set := bundleNotifier(t)
	core.links = &corev1.SubscriptionLinks{ConfigLinks: []string{germanyConfig, turkeyConfig}, QrPng: qrPNG, PageUrl: "https://page.example/s/abc"}
	set.Replace(map[string]string{"delivery.config_match": "turkey"})
	return n, core, tgf, set
}

// cardPurchase is purchase with the plan's names, as core's event has them.
func cardPurchase() events.SubscriptionProvisionedEvent {
	e := purchase()
	e.PlanNames = map[string]string{"en": "National internet | v2ray", "fa": "اینترنت ملی | v2ray"}
	return e
}

func keyboardJSON(t *testing.T, kb *tg.Keyboard) string {
	t.Helper()
	b, err := json.Marshal(kb)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// A new service comes in one message: the QR code as a photo, and under it the details, the config the owner's words pick (from the customer's own
// subscription) and the subscription link, with the buttons of the ready message. Nothing else goes out: no ready message, no config of its own.
func TestDeliveryInOneMessage(t *testing.T) {
	n, _, tgf, _ := cardNotifier(t)
	deliver(t, n, cardPurchase())

	if msgs := tgf.take(); len(msgs) != 0 {
		t.Fatalf("only the photo goes out: %+v", msgs)
	}
	photos := tgf.takePhotos()
	if len(photos) != 1 {
		t.Fatalf("%d photos", len(photos))
	}
	p := photos[0]
	if p.chat != adminTG || !bytes.Equal(p.data, qrPNG) {
		t.Errorf("the photo is the QR code, for the customer: %+v", p)
	}
	for _, want := range []string{
		"Your service is ready",
		"National internet | v2ray",
		i18n.Bytes("en", 50<<30),
		"<code>vless://u@tr.example:443?security=tls&amp;type=tcp#turkey-tcp-tls-abc</code>",
		"<code>https://sub.example.com/sub/x</code>",
		"<code>sub1</code>", // the short id of the service, as My services shows it
	} {
		if !strings.Contains(p.caption, want) {
			t.Errorf("the caption lacks %q:\n%s", want, p.caption)
		}
	}
	if strings.Contains(p.caption, "Germany") {
		t.Errorf("the config is the Turkey one, not the first: %q", p.caption)
	}
	if strings.Index(p.caption, "turkey-tcp-tls-abc") > strings.Index(p.caption, "https://sub.example.com") {
		t.Errorf("the config comes before the link, as in the other bots: %q", p.caption)
	}
	if got := i18n.TextLength(p.caption); got > i18n.MaxCaption {
		t.Errorf("caption of %d characters: Telegram takes %d", got, i18n.MaxCaption)
	}
	kb := keyboardJSON(t, p.kb)
	if !strings.Contains(kb, "sub:sub-1") || !strings.Contains(kb, "page.example/s/abc") {
		t.Errorf("the buttons are My services and the page: %s", kb)
	}
}

// The words in delivery.config_match pick the config; without them the first config is in the message, as for the direct config before.
func TestOneMessageConfigFollowsTheWords(t *testing.T) {
	n, _, tgf, set := cardNotifier(t)
	set.Replace(map[string]string{})
	deliver(t, n, cardPurchase())
	if p := tgf.takePhotos(); len(p) != 1 || !strings.Contains(p[0].caption, "Germany-abc") || strings.Contains(p[0].caption, "turkey-tcp-tls") {
		t.Errorf("no words: the first config: %+v", p)
	}
}

// In the customer's language, and in the plan's name of that language.
func TestOneMessageInThePersianOfTheCustomer(t *testing.T) {
	n, _, tgf, _ := cardNotifier(t)
	e := cardPurchase()
	e.TelegramID = ownerTG
	deliver(t, n, e)
	p := tgf.takePhotos()
	if len(p) != 1 || !strings.Contains(p[0].caption, "سرویس شما آماده شد") || !strings.Contains(p[0].caption, "اینترنت ملی | v2ray") ||
		!strings.Contains(p[0].caption, "کانفیگ اتصال") {
		t.Errorf("the Persian caption: %+v", p)
	}
}

// The details are what the service has: a waiting service says it runs from its first connection, an unlimited one says so, a reseller's service
// carries the name they gave it, and an older event without the plan's names has no plan line.
func TestOneMessageDetails(t *testing.T) {
	n, _, tgf, _ := cardNotifier(t)

	e := cardPurchase()
	e.FirstUseDays, e.TrafficBytes, e.ClientName, e.Label = 30, 0, "my-config", "Ali's phone"
	deliver(t, n, e)
	p := tgf.takePhotos()
	if len(p) != 1 {
		t.Fatalf("%d photos", len(p))
	}
	for _, want := range []string{"30 days from the first connection", "unlimited", "<code>my-config</code>", "Ali&#39;s phone"} {
		if !strings.Contains(p[0].caption, want) {
			t.Errorf("the caption lacks %q:\n%s", want, p[0].caption)
		}
	}
	if !strings.Contains(strings.SplitN(p[0].caption, "\n", 2)[0], "Ali") {
		t.Errorf("the reseller's label is the first line: %q", p[0].caption)
	}

	deliver(t, n, purchase()) // an event without the plan's names
	p = tgf.takePhotos()
	if len(p) != 1 || strings.Contains(p[0].caption, "Plan:") {
		t.Errorf("no names, no plan line: %+v", p)
	}
}

// The owner's switch brings the classic layout back: the ready message, the QR code, then the direct config, each on its own.
func TestOneMessageSwitchedOff(t *testing.T) {
	n, _, tgf, set := cardNotifier(t)
	set.Replace(map[string]string{"delivery.one_message": "false", "delivery.config_match": "turkey"})
	deliver(t, n, cardPurchase())

	if order := tgf.takeOrder(); !reflect.DeepEqual(order, []string{"msg", "photo", "msg"}) {
		t.Fatalf("order: %v", order)
	}
	msgs, photos := tgf.take(), tgf.takePhotos()
	if !strings.Contains(msgs[0].text, "Your service is ready") || !strings.Contains(photos[0].caption, "Scan this QR code") ||
		!strings.Contains(msgs[1].text, "Direct config") || !strings.Contains(msgs[1].text, "turkey-tcp-tls-abc") {
		t.Errorf("the classic layout: %+v %+v", msgs, photos)
	}
}

// A config that does not fit under the QR code (Telegram takes 1024 characters there) follows as a message of its own, and the photo has the rest.
func TestOneMessageConfigTooLongForTheCaption(t *testing.T) {
	n, core, tgf, _ := cardNotifier(t)
	long := "vless://u@h.example:443?path=" + strings.Repeat("a", 1100) + "#turkey"
	core.links = &corev1.SubscriptionLinks{ConfigLinks: []string{long}, QrPng: qrPNG}
	deliver(t, n, cardPurchase())

	if order := tgf.takeOrder(); !reflect.DeepEqual(order, []string{"photo", "msg"}) {
		t.Fatalf("order: %v", order)
	}
	photos, msgs := tgf.takePhotos(), tgf.take()
	if strings.Contains(photos[0].caption, "aaaa") || !strings.Contains(photos[0].caption, "https://sub.example.com/sub/x") {
		t.Errorf("the photo has the link and not the config: %q", photos[0].caption)
	}
	if !strings.Contains(msgs[0].text, "Direct config") || !strings.Contains(msgs[0].text, "aaaa") {
		t.Errorf("the config follows on its own: %q", msgs[0].text)
	}
}

// The config is for a purchase (and the free test while the store wants it), never when the owner switched the bundle off: the message is the
// same without it, and no config follows.
func TestOneMessageWithoutTheConfig(t *testing.T) {
	for name, c := range map[string]struct {
		settings map[string]string
		change   func(*events.SubscriptionProvisionedEvent)
	}{
		"bundle off":     {map[string]string{"delivery.bundle": "false"}, func(*events.SubscriptionProvisionedEvent) {}},
		"trial left out": {map[string]string{"delivery.bundle_trial": "false"}, func(e *events.SubscriptionProvisionedEvent) { e.Trial = true }},
	} {
		n, _, tgf, set := cardNotifier(t)
		s := map[string]string{"delivery.config_match": "turkey"}
		for k, v := range c.settings {
			s[k] = v
		}
		set.Replace(s)
		e := cardPurchase()
		c.change(&e)
		deliver(t, n, e)
		photos, msgs := tgf.takePhotos(), tgf.take()
		if len(photos) != 1 || len(msgs) != 0 {
			t.Errorf("%s: %d photos, %d messages", name, len(photos), len(msgs))
			continue
		}
		if strings.Contains(photos[0].caption, "tr.example") || strings.Contains(photos[0].caption, "Connection config") ||
			!strings.Contains(photos[0].caption, "https://sub.example.com/sub/x") {
			t.Errorf("%s: the link and no config: %q", name, photos[0].caption)
		}
	}
}

// The free test brings the config like a purchase while delivery.bundle_trial is on (it is, by default).
func TestOneMessageForTheFreeTest(t *testing.T) {
	n, _, tgf, _ := cardNotifier(t)
	e := cardPurchase()
	e.Trial = true
	deliver(t, n, e)
	if p := tgf.takePhotos(); len(p) != 1 || !strings.Contains(p[0].caption, "turkey-tcp-tls-abc") {
		t.Errorf("the free test's message: %+v", p)
	}
}

// The video and the tutorial still follow the one message, and the config is not sent again after it.
func TestOneMessageIsFollowedByTheVideoAndTheTutorial(t *testing.T) {
	n, _, tgf, set := cardNotifier(t)
	set.Replace(map[string]string{"delivery.config_match": "turkey", "delivery.video_post": "https://t.me/heisen_tutorial/12", "delivery.tutorial": tutorialID})
	deliver(t, n, cardPurchase())
	if order := tgf.takeOrder(); !reflect.DeepEqual(order, []string{"photo", "copy", "msg"}) {
		t.Fatalf("order: %v (the one message, the video, the tutorial)", order)
	}
}

// When the one message cannot be made the customer still gets the classic layout, and the event is done (it would not be sent again).
func TestOneMessageFallsBackToTheClassicLayout(t *testing.T) {
	for name, c := range map[string]struct {
		prepare func(*bundleCore, *fakeTG, *events.SubscriptionProvisionedEvent)
		order   []string
	}{
		"no QR code": {func(core *bundleCore, _ *fakeTG, _ *events.SubscriptionProvisionedEvent) { core.links.QrPng = nil }, []string{"msg", "msg"}},
		"Telegram refuses the photo": {func(_ *bundleCore, f *fakeTG, _ *events.SubscriptionProvisionedEvent) {
			f.photoErr = errors.New("wrong file")
		},
			[]string{"msg", "msg"}},
		"details too long for a caption": {func(_ *bundleCore, _ *fakeTG, e *events.SubscriptionProvisionedEvent) {
			e.Label = strings.Repeat("x", 1100)
		},
			[]string{"msg", "photo", "msg"}},
	} {
		n, core, tgf, _ := cardNotifier(t)
		e := cardPurchase()
		c.prepare(core, tgf, &e)
		deliver(t, n, e)
		if order := tgf.takeOrder(); !reflect.DeepEqual(order, c.order) {
			t.Errorf("%s: order %v, want %v", name, order, c.order)
			continue
		}
		msgs := tgf.take()
		if !strings.Contains(msgs[0].text, "Your service is ready") || !strings.Contains(msgs[1].text, "Direct config") {
			t.Errorf("%s: the classic messages: %+v", name, msgs)
		}
	}
}

// blockedLinksCore also takes the "this user blocked the bot" mark.
type blockedLinksCore struct {
	*bundleCore
	blocked []int64
}

func (c *blockedLinksCore) SetUserBotBlocked(_ context.Context, in *corev1.SetUserBotBlockedRequest, _ ...grpc.CallOption) (*corev1.SetUserBotBlockedResponse, error) {
	c.blocked = append(c.blocked, in.GetTelegramId())
	return &corev1.SetUserBotBlockedResponse{}, nil
}

// A customer who blocked the bot is marked, nothing else is tried for them, and the delivery counts as done.
func TestOneMessageToACustomerWhoBlockedTheBot(t *testing.T) {
	n, core, tgf, _ := cardNotifier(t)
	bc := &blockedLinksCore{bundleCore: core}
	n.core = bc
	tgf.photoErr = &tg.APIError{Code: 403, Description: "Forbidden: bot was blocked by the user"}
	deliver(t, n, cardPurchase())
	if got := tgf.takeOrder(); len(got) != 0 {
		t.Errorf("nothing goes out: %v", got)
	}
	if !reflect.DeepEqual(bc.blocked, []int64{adminTG}) {
		t.Errorf("the block is recorded in core: %v", bc.blocked)
	}
}

// A reseller who buys a service gets the config in the one message too, under the name they gave the service, and neither the video nor the
// tutorial: a reseller's customers are the ones to teach.
func TestOneMessageForAReseller(t *testing.T) {
	n, _, tgf, set := cardNotifier(t)
	set.Replace(map[string]string{"delivery.config_match": ":443", "delivery.video_post": "https://t.me/heisen_tutorial/12", "delivery.tutorial": tutorialID})
	e := cardPurchase()
	e.Reseller, e.Label = true, "Ali's phone"
	deliver(t, n, e)

	if order := tgf.takeOrder(); !reflect.DeepEqual(order, []string{"photo"}) {
		t.Fatalf("only the one message, no video and no tutorial: %v", order)
	}
	p := tgf.takePhotos()
	if len(p) != 1 || !strings.Contains(p[0].caption, "Connection config") || !strings.Contains(p[0].caption, "Germany-abc") ||
		!strings.Contains(p[0].caption, "https://sub.example.com/sub/x") || !strings.Contains(strings.SplitN(p[0].caption, "\n", 2)[0], "Ali") {
		t.Errorf("the reseller's message: %+v", p)
	}

	// With the owner's switch off, a reseller gets no config either.
	set.Replace(map[string]string{"delivery.bundle": "false"})
	deliver(t, n, e)
	if p := tgf.takePhotos(); len(p) != 1 || strings.Contains(p[0].caption, "Connection config") {
		t.Errorf("the bundle switched off: %+v", p)
	}
}

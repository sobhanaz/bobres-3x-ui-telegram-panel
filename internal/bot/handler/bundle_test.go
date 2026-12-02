package handler

import (
	"strings"
	"testing"
)

// What a delivered service brings, through the whole stack (core, its provisioner, the event feed and the notifier): after the ready message the
// customer gets the owner's tutorial video (a channel post, copied) and the tutorial they picked; the free test too, until the owner switches that
// off; and nothing when the owner has switched it all off.
func TestDeliveryBringsTheVideoAndTheTutorial(t *testing.T) {
	w, _ := helpWorld(t)
	tut := w.addHelp(helpT("Connect on Android", "Open <b>v2rayNG</b>", helpLink("https://youtu.be/abc", "Watch", "تماشا")))
	w.setInCore("delivery.video_post", "https://t.me/heisen_tutorial/12")
	w.setInCore("delivery.tutorial", tut.ID)
	w.reloadSettings()

	// A free test brings them.
	carol := w.customer(301, "carol")
	carol.press("trial")
	carol.eventuallySees("Your service is ready")
	if got := w.tg.copiedTo(301); len(got) != 1 || got[0].from != "@heisen_tutorial" || got[0].id != 12 || got[0].kb != nil {
		t.Fatalf("the video of the free test: %+v", got)
	}
	carol.sees("Connection config") // the config is in the one message, under the QR code
	carol.sees("<b>Connect on Android</b>\n\nOpen <b>v2rayNG</b>")
	if m := w.tg.last(301); m.kb == nil || len(m.kb.InlineKeyboard) != 1 || m.kb.InlineKeyboard[0][0].URL != "https://youtu.be/abc" || m.kb.InlineKeyboard[0][0].Text != "Watch" {
		t.Errorf("the tutorial's last message: %+v", m)
	}

	// A purchase brings them.
	erin := w.customer(303, "erin")
	w.fund(303, 200_000)
	erin.press("buy")
	erin.press("plan:")
	erin.press("pay:w:")
	erin.eventuallySees("Your service is ready")
	if got := w.tg.copiedTo(303); len(got) != 1 || got[0].from != "@heisen_tutorial" || got[0].id != 12 {
		t.Fatalf("the video of a purchase: %+v", got)
	}
	erin.sees("<b>Connect on Android</b>")

	// The owner takes the free test out of it: the next free test has only its link; a purchase still brings them.
	w.setInCore("delivery.bundle_trial", "false")
	w.reloadSettings()
	dave := w.customer(302, "dave")
	dave.press("trial")
	dave.eventuallySees("Your service is ready")
	if n := len(w.tg.copiedTo(302)); n != 0 || dave.count("Connect on Android") != 0 {
		t.Errorf("the free test with its switch off: %d copies, %d tutorials", n, dave.count("Connect on Android"))
	}

	// And with the whole of it switched off, a purchase has only its link.
	w.setInCore("delivery.bundle", "false")
	w.reloadSettings()
	frank := w.customer(304, "frank")
	w.fund(304, 200_000)
	frank.press("buy")
	frank.press("plan:")
	frank.press("pay:w:")
	frank.eventuallySees("Your service is ready")
	if n := len(w.tg.copiedTo(304)); n != 0 || frank.count("Connect on Android") != 0 {
		t.Errorf("a purchase with the bundle off: %d copies, %d tutorials", n, frank.count("Connect on Android"))
	}
	for _, m := range w.tg.all(304) {
		if strings.Contains(m.text, "Direct config") || strings.Contains(m.text, "Connection config") {
			t.Errorf("a config with the bundle off: %q", m.text)
		}
	}
}

// With delivery.one_message switched off the old layout is back, through the whole stack: the ready text with the link, then the QR code as its own
// photo, then the direct config as its own message.
func TestDeliveryClassicLayoutWhenSwitchedOff(t *testing.T) {
	w, _ := helpWorld(t)
	w.setInCore("delivery.one_message", "false")
	w.reloadSettings()

	carol := w.customer(305, "carol")
	carol.press("trial")
	carol.eventuallySees("Your service is ready")
	carol.eventuallySees("Direct config")
	var ready, qr, config *msg
	for _, m := range w.tg.all(305) {
		switch {
		case m.photo && strings.Contains(m.text, "Scan this QR code"):
			qr = m
		case !m.photo && strings.Contains(m.text, "Your service is ready"):
			ready = m
		case !m.photo && strings.Contains(m.text, "Direct config"):
			config = m
		case m.photo && strings.Contains(m.text, "Your service is ready"):
			t.Errorf("the ready message is not a photo in the classic layout: %q", m.text)
		}
	}
	if ready == nil || qr == nil || config == nil {
		t.Fatalf("the ready text, the QR code and the config, each on its own: %v %v %v", ready, qr, config)
	}
}

// A reseller who buys a service on credit, through the whole stack, gets the one message with the config in it (the fake panel's own config, from
// the service's own subscription), and no video and no tutorial: those teach a customer, and a reseller's customers are the ones to teach.
func TestResellerGetsTheConfigInTheOneMessage(t *testing.T) {
	w, _ := helpWorld(t)
	tut := w.addHelp(helpT("Connect on Android", "Open <b>v2rayNG</b>", helpLink("https://youtu.be/abc", "Watch", "تماشا")))
	w.setInCore("delivery.video_post", "https://t.me/heisen_tutorial/12")
	w.setInCore("delivery.tutorial", tut.ID)
	w.reloadSettings()

	rs := w.customer(1601, "rsl")
	w.makeReseller(1601, 20, 10, 200_000)
	rs.text("/menu")
	rs.press("rs")
	rs.press("rs:buy")
	rs.press("rs:p:")
	rs.text("Ali's phone")
	rs.press("pay:w:")
	rs.eventuallySees("Your service is ready")

	var card *msg
	for _, m := range w.tg.all(1601) {
		if m.photo && strings.Contains(m.text, "Your service is ready") {
			card = m
		}
	}
	if card == nil || !strings.Contains(card.text, "Connection config") || !strings.Contains(card.text, "vless://") {
		t.Fatalf("the reseller's one message has the config and the link: %+v", card)
	}
	if n := len(w.tg.copiedTo(1601)); n != 0 || rs.count("Connect on Android") != 0 {
		t.Errorf("a reseller gets no video and no tutorial: %d copies, %d tutorials", n, rs.count("Connect on Android"))
	}
}

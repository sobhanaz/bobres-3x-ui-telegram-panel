package handler

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/sobhanaz/bobres-3x-ui-telegram-panel/internal/bot/i18n"
	"github.com/sobhanaz/bobres-3x-ui-telegram-panel/internal/bot/state"
	"github.com/sobhanaz/bobres-3x-ui-telegram-panel/internal/bot/tg"
)

// --- the bottom menu, as the user's chat holds it ---

// menus are the messages that brought the user a bottom menu.
func (p *person) menus() []*msg {
	var out []*msg
	for _, m := range p.w.tg.all(p.id) {
		if m.menu != nil {
			out = append(out, m)
		}
	}
	return out
}

// lastMenu is the bottom menu the user has now: the newest one sent.
func (p *person) lastMenu() *tg.Menu {
	p.w.t.Helper()
	ms := p.menus()
	if len(ms) == 0 {
		p.w.t.Fatalf("user %d: no bottom menu", p.id)
	}
	return ms[len(ms)-1].menu
}

// tapMenu taps a button of the bottom menu: its label comes as a message.
func (p *person) tapMenu(lang, key string) { p.text(p.w.h.cat.T(lang, key)) }

// menuStyles are the colors of the bottom menu's buttons; the others have none.
var menuStyles = map[string]string{
	"btn.buy": tg.StyleSuccess, "btn.trial": tg.StyleSuccess, "btn.bulk": tg.StyleSuccess,
	"btn.services": tg.StylePrimary, "btn.wallet": tg.StylePrimary, "btn.support": tg.StylePrimary,
	"btn.reseller": tg.StylePrimary, "btn.invite": tg.StylePrimary,
	"btn.reseller_apply": tg.StylePrimary, "btn.top_users": tg.StylePrimary,
}

// applyRow is the bottom menu's row of a customer who can apply to become a
// reseller (the license includes resellers: it does in the trial the tests
// run in); resellers and staff do not have it.
var applyRow = []string{"btn.reseller_apply"}

// hasMenu checks the user's bottom menu: rows of text keys in lang, colored
// as menuStyles says, resized (not persistent: the customer can minimize it), with the hint.
func (p *person) hasMenu(lang string, rows ...[]string) {
	p.w.t.Helper()
	cat := p.w.h.cat
	want := &tg.Menu{Resize: true, Placeholder: cat.T(lang, "menu.placeholder")}
	for _, keys := range rows {
		var row []tg.MenuButton
		for _, k := range keys {
			row = append(row, tg.MenuButton{Text: cat.T(lang, k), Style: menuStyles[k]})
		}
		want.Row(row...)
	}
	if got := p.lastMenu(); !reflect.DeepEqual(got, want) {
		p.w.t.Fatalf("user %d: bottom menu\n got %+v\nwant %+v", p.id, got, want)
	}
}

// menuRows are the bottom menu's rows: Buy and Free trial, each on a row of
// its own, then the buttons everybody has (Bulk purchase, My services, Wallet,
// Support) and the keys of more, in their order, two to a row. A row with the
// Dashboard (staff) stays a row of its own, last.
func menuRows(more ...[]string) [][]string {
	rest := []string{"btn.bulk", "btn.services", "btn.wallet", "btn.support"}
	var staff [][]string
	for _, row := range more {
		if slices.Contains(row, "btn.dashboard") {
			staff = append(staff, row)
			continue
		}
		rest = append(rest, row...)
	}
	rows := [][]string{{"btn.buy"}, {"btn.trial"}}
	for i := 0; i < len(rest); i += 2 {
		rows = append(rows, rest[i:min(i+2, len(rest))])
	}
	return append(rows, staff...)
}

// offers reports whether a message has a button whose callback data or link
// starts with prefix.
func offers(m *msg, prefix string) bool {
	for _, b := range buttons(m) {
		if strings.HasPrefix(b.CallbackData, prefix) || b.URL != "" && strings.HasPrefix(b.URL, prefix) {
			return true
		}
	}
	return false
}

func texts(ms []*msg) []string {
	out := make([]string, 0, len(ms))
	for _, m := range ms {
		out = append(out, m.text)
	}
	return out
}

// restart is a new bot process: the same core, Telegram and Redis (the
// state store), nothing else kept, and the settings not loaded yet (the
// notifier keeps the old ones).
func (w *world) restart() {
	w.h = New(w.stack.Core, w.tg, w.h.state, i18n.MustLoad(), w.h.limiter, w.h.cfg, nil)
}

// --- tests ---

// The bottom menu comes with the welcome, in the user's language, with the
// buttons of their role; /menu sends it again.
func TestBottomMenuPerRoleAndLanguage(t *testing.T) {
	w := newWorld(t)
	owner := setupStore(t, w)
	cat := w.h.cat

	en := w.customer(2001, "menu_en")
	if ms := en.menus(); len(ms) != 1 || ms[0].text != cat.T("en", "welcome", "brand", "TestVPN") {
		t.Fatalf("the welcome brings the menu: %v", texts(ms))
	}
	en.hasMenu("en", menuRows([]string{"btn.language"}, applyRow)...)
	fa := w.person(2002, "menu_fa")
	fa.text("/start")
	fa.press("lang:fa")
	fa.hasMenu("fa", menuRows([]string{"btn.language"}, applyRow)...)

	owner.text("/set referral.reward_percent 10") // Invite friends, for all but resellers
	owner.sees("referral.reward_percent")
	en.text("/menu")
	en.hasMenu("en", menuRows([]string{"btn.invite", "btn.language"}, []string{"btn.reseller_apply", "btn.top_users"})...)
	if text := en.menus()[len(en.menus())-1].text; text != cat.T("en", "menu.keyboard") || !strings.Contains(en.last().text, "Main menu") {
		t.Fatalf("/menu: %q, then %q", text, en.last().text)
	}
	w.makeReseller(2001, 0, 10, 0)
	en.text("/menu")
	en.hasMenu("en", menuRows([]string{"btn.reseller", "btn.language"}, []string{"btn.top_users"})...) // no Become a reseller
	w.role(2002, "support")
	fa.text("/menu")
	fa.hasMenu("fa", menuRows([]string{"btn.invite", "btn.language"}, []string{"btn.top_users"}, []string{"btn.dashboard"})...)
	owner.text("/menu")
	owner.hasMenu("en", menuRows([]string{"btn.invite", "btn.language"}, []string{"btn.top_users"}, []string{"btn.admin", "btn.dashboard"})...)
}

// Every button of the bottom menu does what the same inline button does, in
// both languages, for the roles that have it.
func TestMenuLabelsRoute(t *testing.T) {
	w := newWorld(t)
	owner := setupStore(t, w)
	owner.text("/set referral.reward_percent 10")
	owner.sees("referral.reward_percent")
	fa := func(id int64, name string) *person {
		p := w.person(id, name)
		p.text("/start")
		p.press("lang:fa")
		return p
	}
	people := map[string]map[string]*person{ // language -> role -> who taps
		"en": {"customer": w.customer(2101, "route_en"), "reseller": w.customer(2102, "route_en_rs"), "staff": owner},
		"fa": {"customer": fa(2103, "route_fa"), "reseller": fa(2104, "route_fa_rs"), "staff": fa(2105, "route_fa_adm")},
	}
	w.makeReseller(2102, 0, 10, 0)
	w.makeReseller(2104, 0, 10, 0)
	w.role(2105, "admin")
	cat := w.h.cat
	for _, c := range []struct {
		key, role string
		// offers: what the answer offers (a button's callback data or a
		// link, by prefix); text: else the text key of the answer.
		offers, text string
	}{
		{"btn.buy", "customer", "plan:", ""},
		{"btn.services", "customer", "", "subs.empty"},
		{"btn.wallet", "customer", "wtop", ""},
		{"btn.trial", "customer", "", "trial.started"},
		{"btn.support", "customer", "tk:n:", ""},
		{"btn.language", "customer", "lang:fa", ""},
		{"btn.invite", "customer", "https://t.me/share/url", ""},
		{"btn.top_users", "customer", "ref", ""},
		{"btn.reseller_apply", "customer", "cancel", ""},
		{"btn.top_users", "reseller", "ref", ""},
		{"btn.reseller", "reseller", "rs:buy", ""},
		{"btn.admin", "staff", "adm:pend", ""},
		{"btn.dashboard", "staff", "", "admin.dashboard_unavailable"},
	} {
		for _, lang := range i18n.Languages {
			p := people[lang][c.role]
			p.tapMenu(lang, c.key)
			got := p.last()
			if c.offers != "" && len(buttons(got)) == 0 {
				got = p.lastKeyboard() // the invite screen is followed by its promo card, which has no buttons
			}
			if c.text != "" && got.text != cat.T(lang, c.text) || c.offers != "" && !offers(got, c.offers) {
				t.Errorf("%s %s: answered %q %v", lang, c.key, got.text, callbacks(got))
			}
		}
	}
}

// A keyboard from before a language switch or a text edit keeps working: the
// labels of every language, and the built-in ones, still route.
func TestOldMenuLabelsStillRoute(t *testing.T) {
	w := newWorld(t)
	owner := setupStore(t, w)
	cat := w.h.cat
	u := w.customer(2111, "old")
	u.tapMenu("fa", "btn.buy") // the Persian keyboard, kept after a switch to English
	u.lastHas(cat.T("en", "plans.title"))

	owner.text("/set texts.en.btn.wallet 💰 My wallet")
	owner.sees("Saved")
	for _, label := range []string{"💰 My wallet", cat.Default("en", "btn.wallet"), cat.T("fa", "btn.wallet")} {
		u.text(label)
		if !hasCallback(u.last(), "wtop") {
			t.Fatalf("%q: answered %q", label, u.last().text)
		}
	}
	u.text(cat.T("en", "btn.home")) // an inline button's label typed: just text
	u.lastHas("Main menu")
}

// The labels are known from the start (a tap is never taken for an answer,
// even before the settings load), the current texts before the built-in
// ones, and other text is not a tap.
func TestMenuLabelsAtStartAndAfterEdits(t *testing.T) {
	cat := i18n.MustLoad()
	h := New(nil, newFakeTG(), state.NewMemory(), cat, nil, Config{}, nil)
	want := map[string]string{"btn.buy": "buy", "btn.services": "subs", "btn.wallet": "wallet", "btn.trial": "trial",
		"btn.support": "support", "btn.language": "lang", "btn.invite": "ref", "btn.reseller": "rs",
		"btn.reseller_apply": "ap", "btn.top_users": "top", "btn.admin": "adm", "btn.dashboard": "dash"}
	for _, lang := range i18n.Languages {
		for key, data := range want {
			if got, ok := h.menuAction(cat.T(lang, key)); !ok || got != data {
				t.Errorf("%s %s: %q %v", lang, key, got, ok)
			}
		}
	}
	for _, text := range []string{"", "hello", cat.T("en", "btn.home"), cat.T("fa", "btn.cancel")} {
		if got, ok := h.menuAction(text); ok {
			t.Errorf("%q taken for %q", text, got)
		}
	}
	// Buy renamed, and its old label given to My services: that label is
	// My services now.
	cat.SetOverrides(map[string]string{"texts.en.btn.buy": "🛍 Shop", "texts.en.btn.services": cat.Default("en", "btn.buy")})
	h.loadMenuLabels()
	if got, _ := h.menuAction(cat.Default("en", "btn.buy")); got != "subs" {
		t.Errorf("a built-in label another button now has: %q", got)
	}
	if got, _ := h.menuAction("🛍 Shop"); got != "buy" {
		t.Errorf("the new label: %q", got)
	}
	if got, _ := h.menuAction(cat.Default("en", "btn.services")); got != "subs" {
		t.Errorf("the old label of My services: %q", got)
	}
}

// A label stays known while the bot runs, though its text was edited again
// or reset since (a keyboard sent with it may still be shown), unless a
// button has that text now.
func TestEditedLabelsStayKnown(t *testing.T) {
	cat := i18n.MustLoad()
	h := New(nil, newFakeTG(), state.NewMemory(), cat, nil, Config{}, nil)
	edit := func(overrides map[string]string) {
		cat.SetOverrides(overrides)
		h.loadMenuLabels()
	}
	edit(map[string]string{"texts.en.btn.wallet": "💰 My wallet"})
	edit(map[string]string{"texts.en.btn.wallet": "👛 Purse"})
	edit(nil)
	for _, label := range []string{"💰 My wallet", "👛 Purse", cat.Default("en", "btn.wallet")} {
		if got, ok := h.menuAction(label); !ok || got != "wallet" {
			t.Errorf("%q: %q %v", label, got, ok)
		}
	}
	edit(map[string]string{"texts.en.btn.services": "💰 My wallet"})
	if got, _ := h.menuAction("💰 My wallet"); got != "subs" {
		t.Errorf("an old label My services has now: %q", got)
	}
}

// A tap on the bottom menu is never taken for what a question asked: during
// a card payment Buy shows the plans and closes the question (the label is
// not the bank reference), and so it does before the settings ever loaded.
func TestMenuTapLeavesTheQuestion(t *testing.T) {
	w := newWorld(t)
	cat := w.h.cat
	early := w.customer(2201, "early") // nothing has loaded the settings yet
	early.press("wallet")
	early.press("wtop")
	early.press("wcustom")
	early.tapMenu("en", "btn.buy")
	early.lastHas(cat.T("en", "plans.empty"))
	if st, _ := w.h.state.Get(context.Background(), 2201); st.Scene != "" {
		t.Fatalf("the amount question is still open: %+v", st)
	}

	owner := setupStore(t, w)
	u := w.customer(2202, "scene")
	u.press("buy")
	u.press("plan:")
	u.press("pay:c:")
	u.photo("receipt-scene", "") // the bank reference is asked
	u.lastHas("bank tracking/reference number")
	u.tapMenu("en", "btn.buy")
	u.lastHas(cat.T("en", "plans.title"))
	if st, _ := w.h.state.Get(context.Background(), 2202); st.Scene != "" {
		t.Fatalf("the reference question is still open: %+v", st)
	}
	u.text("998877") // no question now: just text
	u.lastHas("Main menu")
	if owner.count("New payment to review") != 0 {
		t.Fatal("a label or the text after it was taken for the bank reference")
	}
}

// What a button answers with a popup comes as a message after a tap on the
// bottom menu, which has no popup; a button's popup stays a popup.
func TestMenuTapsGetPopupsAsMessages(t *testing.T) {
	w := newWorld(t)
	owner := setupStore(t, w)
	cat := w.h.cat
	nu := w.person(2301, "pop")
	nu.text("/start")
	nu.press("lang:en")
	if got := w.tg.all(2301); len(got) != 2 {
		t.Fatalf("registering: %v", texts(got)) // the picker, the welcome with the menu
	}
	nu.tapMenu("en", "btn.trial")
	nu.lastHas(cat.T("en", "trial.started"))
	nu.tapMenu("en", "btn.trial")
	nu.lastHas(cat.T("en", "trial.used"))
	nu.tapMenu("en", "btn.admin") // typed, or an old staff keyboard
	nu.lastHas(cat.T("en", "admin.forbidden"))
	nu.tapMenu("en", "btn.dashboard")
	nu.lastHas(cat.T("en", "admin.forbidden"))
	shown := len(w.tg.all(2301))
	nu.tap("trial") // the inline button
	nu.toast(cat.T("en", "trial.used"))
	if n := len(w.tg.all(2301)); n != shown {
		t.Fatalf("a button's popup also came as a message: %d messages, want %d", n, shown)
	}

	owner.text("/trial off")
	other := w.customer(2302, "pop2")
	other.tapMenu("en", "btn.trial")
	other.lastHas(cat.T("en", "trial.unavailable"))
}

// A payment under way passes the gates, a tap on the bottom menu never rides
// on it; going on with a ticket lets Support through the required channel
// (never maintenance), nothing else.
func TestMenuTapsDoNotPassTheGates(t *testing.T) {
	w := newWorld(t)
	owner := setupStore(t, w)
	ctx := context.Background()
	paying := w.customer(2401, "gate_m")
	ticket := w.customer(2402, "gate_t")
	ref := w.customer(2403, "gate_j")
	paying.press("buy")
	paying.press("plan:")
	paying.press("pay:c:") // a receipt is awaited
	ticket.text("/menu")
	ticket.press("support")
	ticket.text("help me please")
	ref.press("buy")
	ref.press("plan:")
	ref.press("pay:c:")
	ref.photo("receipt-gate", "") // its bank reference is awaited

	owner.text("/set maintenance.enabled true")
	owner.sees("Saved")
	paying.tapMenu("en", "btn.trial")
	paying.lastHas("under maintenance")
	if subs, err := w.stack.Store.ListSubscriptions(ctx, w.stack.Store.Conn(), w.storeUser(2401).ID, 10); err != nil || len(subs) != 0 {
		t.Fatalf("a trial started during maintenance: %d %v", len(subs), err)
	}
	paying.photo("receipt-gate-m", "REF-1") // the payment itself still goes through
	paying.lastHas("Received")
	ticket.tapMenu("en", "btn.support") // maintenance holds Support like the rest, ticket or none
	ticket.lastHas("under maintenance")
	ticket.tapMenu("en", "btn.buy")
	ticket.lastHas("under maintenance")

	owner.text("/set maintenance.enabled false")
	owner.text("/set join.channel @testchan")
	owner.sees("Saved")
	ticket.tapMenu("en", "btn.support") // the channel lets the conversation go on
	ticket.lastHas("help me please")
	ticket.tapMenu("en", "btn.buy")
	ticket.lastHas("Join our channel")
	alerts := owner.count("New payment to review")
	ref.tapMenu("en", "btn.buy")
	ref.lastHas("Join our channel")
	if owner.count("New payment to review") != alerts {
		t.Fatal("the label was taken for the bank reference")
	}
	ref.text("554433")
	ref.lastHas("Received")
}

// The bottom menu reaches every user, the ones from before it existed too,
// ahead of the answer to their next update; again when it changes (a role,
// an edited label, the language); never with every update, and not while a
// gate holds the user back.
func TestBottomMenuReachesEveryone(t *testing.T) {
	w := newWorld(t)
	owner := setupStore(t, w)
	ctx := context.Background()
	cat := w.h.cat
	u := w.customer(2501, "sig")
	u.press("buy")
	u.text("hello")
	if n := len(u.menus()); n != 1 {
		t.Fatalf("%d menus: sent again with nothing changed", n)
	}
	forget := func() { // as for a user from before the bottom menu
		if err := w.h.state.SaveMenu(ctx, u.id, state.SentMenu{}); err != nil {
			t.Fatal(err)
		}
	}

	forget()
	before := len(w.tg.all(u.id))
	u.text("hello")
	got := w.tg.all(u.id)[before:]
	if len(got) != 2 || got[0].menu == nil || got[0].text != cat.T("en", "menu.keyboard") || !strings.Contains(got[1].text, "Main menu") {
		t.Fatalf("a message: %v", texts(got))
	}
	// A tap: the answer comes below the menu as a new message; the tapped
	// menu stays as it was.
	forget()
	home := u.last()
	before = len(w.tg.all(u.id))
	u.press("wallet")
	got = w.tg.all(u.id)[before:]
	if len(got) != 2 || got[0].menu == nil || !hasCallback(got[1], "wtop") || !strings.Contains(home.text, "Main menu") {
		t.Fatalf("a tap: %v; the tapped menu now %q", texts(got), home.text)
	}

	w.makeReseller(u.id, 0, 10, 0)
	u.text("hello")
	u.hasMenu("en", menuRows([]string{"btn.reseller", "btn.language"})...)
	owner.text("/set texts.en.btn.wallet 💰 My wallet")
	owner.sees("Saved")
	n := len(u.menus())
	u.press("subs")
	if len(u.menus()) != n+1 || u.lastMenu().Keyboard[3][0].Text != "💰 My wallet" {
		t.Fatalf("after the edit: %d menus, %+v", len(u.menus()), u.lastMenu())
	}
	// /menu and a language change send one menu, even when none is known.
	forget()
	n = len(u.menus())
	u.text("/menu")
	if len(u.menus()) != n+1 {
		t.Fatalf("/menu sent %d menus", len(u.menus())-n)
	}
	u.tapMenu("en", "btn.language")
	forget()
	u.press("lang:fa")
	u.toast(cat.T("fa", "lang.changed"))
	u.hasMenu("fa", menuRows([]string{"btn.reseller", "btn.language"})...)
	if len(u.menus()) != n+2 {
		t.Fatalf("the language change sent %d menus", len(u.menus())-n-1)
	}
	n = len(u.menus())
	u.text("سلام")
	if len(u.menus()) != n {
		t.Fatal("the menu was sent again after the language change")
	}

	forget()
	owner.text("/set maintenance.enabled true")
	owner.sees("Saved")
	u.text("/paysupport") // let through, the user still held back
	if len(u.menus()) != n {
		t.Fatal("a user held back by maintenance got the menu")
	}
	owner.text("/set maintenance.enabled false")
	u.text("سلام")
	if len(u.menus()) != n+1 {
		t.Fatal("no menu once let in")
	}
}

// A label on the user's keyboard is a tap, never the answer to a question,
// however often its text was edited since: while the bot runs it knows every
// label it had, and after a restart the menu each user was sent says what
// its labels do, at the gates too.
func TestOldLabelOnTheKeyboardIsATap(t *testing.T) {
	w := newWorld(t)
	owner := setupStore(t, w)
	owner.text("/set texts.en.btn.wallet 💰 My wallet")
	owner.sees("Saved")
	asked := func(id int64, name string) *person { // the edited label on the keyboard, a bank reference asked
		p := w.customer(id, name)
		p.press("buy")
		p.press("plan:")
		p.press("pay:c:")
		p.photo("receipt-"+name, "")
		p.lastHas("bank tracking/reference number")
		return p
	}
	u, v := asked(2701, "label_run"), asked(2702, "label_restart")
	isTap := func(p *person) {
		t.Helper()
		if !hasCallback(p.last(), "wtop") || owner.count("New payment to review") != 0 {
			t.Fatalf("user %d: answered %q, %d payments to review", p.id, p.last().text, owner.count("New payment to review"))
		}
		if st, _ := w.h.state.Get(context.Background(), p.id); st.Scene != "" {
			t.Fatalf("user %d: the question is still open: %+v", p.id, st)
		}
	}

	owner.text("/set texts.en.btn.wallet 👛 Purse")
	owner.sees("Saved")
	u.text("💰 My wallet")
	isTap(u)

	owner.text("/set texts.en.btn.wallet") // back to the built-in label
	owner.sees("Saved")
	w.restart()
	if err := w.h.RefreshSettings(context.Background()); err != nil {
		t.Fatal(err)
	}
	owner.text("/set maintenance.enabled true")
	owner.sees("Saved")
	v.text("💰 My wallet") // not the payment under way
	v.lastHas("under maintenance")
	owner.text("/set maintenance.enabled false")
	v.text("💰 My wallet")
	isTap(v)
}

// Maintenance holds Support whether a ticket is open or not (the report: it
// showed the ticket, or nothing at all). The required channel lets Support go
// on with the open ticket; with none open (support closed it, though the scene
// still names it) the tap gets the join prompt, not the prompt to start a
// ticket.
func TestGatedSupportTapNeedsAnOpenTicket(t *testing.T) {
	w := newWorld(t)
	owner := setupStore(t, w)
	u := w.customer(2711, "gated_support")
	u.text("/menu")
	u.press("support")
	u.text("my first message")
	owner.text("/set maintenance.enabled true")
	owner.sees("Saved")
	u.tapMenu("en", "btn.support")
	u.lastHas("under maintenance")
	owner.text("/set maintenance.enabled false")
	owner.text("/set join.channel @testchan")
	owner.sees("Saved")
	u.tapMenu("en", "btn.support")
	u.lastHas("my first message")
	if _, err := w.dom().SetTicketStatus(context.Background(), w.storeUser(ownerID), w.openTicket(2711).ID, "closed", ""); err != nil {
		t.Fatal(err)
	}
	u.tapMenu("en", "btn.support")
	u.lastHas("Join our channel")
}

// Support pressed when the bottom menu is sent ahead of the answer answers
// below it, as the other buttons do: the menu pressed stays as it was.
func TestSupportAnswersBelowAFreshMenu(t *testing.T) {
	w := newWorld(t)
	setupStore(t, w)
	u := w.customer(2721, "support_keep")
	u.text("/menu") // the welcome comes without the home screen
	home := u.last()
	if err := w.h.state.SaveMenu(context.Background(), u.id, state.SentMenu{}); err != nil { // as for a user from before the bottom menu
		t.Fatal(err)
	}
	before := len(w.tg.all(u.id))
	u.press("support")
	got := w.tg.all(u.id)[before:]
	if len(got) != 2 || got[0].menu == nil || !offers(got[1], "tk:n:") || !strings.Contains(home.text, "Main menu") {
		t.Fatalf("Support: %v; the menu pressed now %q", texts(got), home.text)
	}
}

// A restarted bot sends no bottom menu ahead of answers before its settings
// load: built without the edited labels and the switches, it would not be
// the user's, and the right one would follow once they load.
func TestNoMenuRefreshBeforeTheSettingsLoad(t *testing.T) {
	w := newWorld(t)
	owner := setupStore(t, w)
	owner.text("/set referral.reward_percent 10")
	owner.text("/set texts.en.btn.wallet 💰 My wallet")
	owner.sees("Saved")
	u := w.customer(2731, "restarted")
	n := len(u.menus())
	w.restart() // and core cannot be reached for its first refresh
	u.text("hello")
	u.lastHas("Main menu")
	if err := w.h.RefreshSettings(context.Background()); err != nil {
		t.Fatal(err)
	}
	u.text("hello")
	if len(u.menus()) != n {
		t.Fatalf("%d menus sent around the restart", len(u.menus())-n)
	}
	owner.text("/set texts.en.btn.wallet 👛 Purse") // a change still reaches the user
	owner.sees("Saved")
	u.text("hello")
	if len(u.menus()) != n+1 || u.lastMenu().Keyboard[3][0].Text != "👛 Purse" {
		t.Fatalf("after the edit: %d menus, %+v", len(u.menus())-n, u.lastMenu())
	}
}

// A newcomer the gates hold back still gets the welcome (the language picker
// becomes it), without the bottom menu, which comes once they are let in.
func TestHeldNewcomerGetsTheWelcome(t *testing.T) {
	w := newWorld(t)
	owner := setupStore(t, w)
	welcome := w.h.cat.T("en", "welcome", "brand", "TestVPN")
	register := func(id int64, name string) *person {
		t.Helper()
		p := w.person(id, name)
		p.text("/start")
		picker := p.last()
		p.press("lang:en")
		if picker.text != welcome || len(p.menus()) != 0 {
			t.Fatalf("user %d: the picker became %q; %d menus", id, picker.text, len(p.menus()))
		}
		return p
	}
	owner.text("/set maintenance.enabled true")
	owner.sees("Saved")
	m := register(2741, "held_mnt")
	m.lastHas("under maintenance")
	owner.text("/set maintenance.enabled false")
	m.text("hello")
	if len(m.menus()) != 1 {
		t.Fatalf("%d menus once let in", len(m.menus()))
	}

	owner.text("/set join.channel @testchan")
	owner.sees("Saved")
	j := register(2742, "held_join")
	j.lastHas("Join our channel")
	w.tg.setMember(2742, "member")
	j.press("jn")
	j.text("hello")
	if len(j.menus()) != 1 {
		t.Fatalf("%d menus once a member", len(j.menus()))
	}
}

// styleOf is the color of a message's button whose callback data (or link)
// is data, else starts with it.
func styleOf(t *testing.T, m *msg, data string) string {
	t.Helper()
	for _, exact := range []bool{true, false} {
		for _, b := range buttons(m) {
			id := b.CallbackData
			if id == "" {
				id = b.URL
			}
			if exact && id == data || !exact && strings.HasPrefix(id, data) {
				return b.Style
			}
		}
	}
	t.Fatalf("no button %q: %v", data, callbacks(m))
	return ""
}

// Buttons are colored by what they do: green pays or confirms, blue opens a
// main action, red cancels or refuses; navigation and lists keep the app's
// look.
func TestButtonColors(t *testing.T) {
	w := newWorld(t)
	owner := setupStore(t, w)
	owner.text("/set payments.usdt_trc20 " + trc20)
	owner.text("/set payments.usdt_rate 60000")
	u := w.customer(2601, "colors")
	u.text("/menu") // the welcome comes without the home screen
	colors := func(what string, m *msg, want map[string]string) {
		t.Helper()
		for data, style := range want {
			if got := styleOf(t, m, data); got != style {
				t.Errorf("%s, %s: %q, want %q", what, data, got, style)
			}
		}
	}
	colors("home", u.last(), map[string]string{"buy": tg.StyleSuccess, "subs": tg.StylePrimary, "wallet": tg.StylePrimary,
		"trial": tg.StyleSuccess, "support": tg.StylePrimary, "lang": ""})
	u.press("wallet")
	colors("wallet", u.shown(), map[string]string{"wtop": tg.StylePrimary, "whist": "", "home": ""})
	u.press("home")
	u.press("buy")
	colors("plans", u.shown(), map[string]string{"plan:": "", "home": ""})
	u.press("plan:")
	colors("checkout", u.shown(), map[string]string{"pay:w:": tg.StyleSuccess, "pay:z:": tg.StyleSuccess,
		"pay:c:": tg.StyleSuccess, "pay:x:": tg.StyleSuccess, "dc:": "", "buy": "", "home": ""})
	u.press("pay:c:")
	colors("card details", u.shown(), map[string]string{"cancel": tg.StyleDanger})
	u.photo("receipt-colors", "REF-5")

	owner.press("adm:pi:")
	item := owner.last()
	colors("review", item, map[string]string{"adm:ok:": tg.StyleSuccess, "adm:no:": tg.StyleDanger, "adm:pend": ""})
	owner.press("adm:no:")
	colors("reasons", item, map[string]string{"adm:nr:0:": tg.StyleDanger, "adm:nr:1:": tg.StyleDanger,
		"adm:nr:2:": tg.StyleDanger, "adm:nx:": tg.StyleDanger, "adm:pi:": ""})
}

// With the Mini App on and a public address, the bottom menu has a Store
// item after Buy and Free trial: a plain text button, never a web app button, because a Mini App
// opened from a reply keyboard button gets no sign-in data from Telegram. The
// rest of the menu is unchanged, and the item goes when the app does (the menu
// is sent again by itself when it changes).
func TestBottomMenuHasTheStoreItemWhileTheMiniAppIsOn(t *testing.T) {
	w := newWorld(t)
	setupStore(t, w)
	cat := w.h.cat
	u := w.customer(2101, "store_en")
	u.hasMenu("en", menuRows([]string{"btn.language"}, applyRow)...)

	const app = "https://shop.example.com/app/"
	w.h.miniApp.Store(&[]string{app}[0])
	u.text("/menu")
	got := u.lastMenu()
	store := got.Keyboard[2] // after Buy and Free trial
	if len(store) != 1 || store[0].Text != cat.T("en", "btn.store") || store[0].Style != tg.StylePrimary {
		t.Fatalf("the Store item: %+v", got.Keyboard)
	}
	if raw, _ := json.Marshal(got); strings.Contains(string(raw), "web_app") {
		t.Fatalf("a reply keyboard button opens no Mini App (it would get no sign-in data): %s", raw)
	}
	rest := *got
	rest.Keyboard = slices.Concat(got.Keyboard[:2], got.Keyboard[3:])
	want := &tg.Menu{Resize: true, Placeholder: cat.T("en", "menu.placeholder")}
	for _, keys := range menuRows([]string{"btn.language"}, applyRow) {
		var row []tg.MenuButton
		for _, k := range keys {
			row = append(row, tg.MenuButton{Text: cat.T("en", k), Style: menuStyles[k]})
		}
		want.Row(row...)
	}
	if !reflect.DeepEqual(&rest, want) {
		t.Fatalf("the rest of the menu\n got %+v\nwant %+v", &rest, want)
	}
	// In Persian too, from the Persian text.
	fa := w.person(2102, "store_fa")
	fa.text("/start")
	fa.press("lang:fa")
	if m := fa.lastMenu(); m.Keyboard[2][0].Text != cat.T("fa", "btn.store") || len(m.Keyboard[2]) != 1 {
		t.Fatalf("Persian: %+v", m.Keyboard)
	}

	// A tap on it is answered with the button that opens the app.
	u.tapMenu("en", "btn.store")
	m := u.last()
	var open *tg.Button
	for _, b := range buttons(m) {
		if b.WebApp != nil {
			open = &b
		}
	}
	if open == nil || open.WebApp.URL != app || open.Text != cat.T("en", "btn.store") || open.Style != tg.StylePrimary {
		t.Fatalf("the answer to the Store item: %q %+v", m.text, buttons(m))
	}
	if !strings.Contains(m.text, "Store") || !offers(m, "home") {
		t.Fatalf("the answer: %q", m.text)
	}

	// The app goes: the menu is sent again without the item, by itself, and an
	// old menu's Store item still leads somewhere useful (the plans).
	w.h.miniApp.Store(&[]string{""}[0])
	u.text("hello")
	if m := u.lastMenu(); slices.Contains(menuLabels(m), cat.T("en", "btn.store")) {
		t.Fatalf("after the app went: %+v", m.Keyboard)
	}
	u.tapMenu("en", "btn.store")
	if m := u.last(); !offers(m, "plan:") || buttonsHaveWebApp(m) {
		t.Fatalf("an old Store item without the app: %q %+v", m.text, buttons(m))
	}
}

func buttonsHaveWebApp(m *msg) bool {
	for _, b := range buttons(m) {
		if b.WebApp != nil {
			return true
		}
	}
	return false
}

// The home screen opens the app with its Store button, after Buy and Free
// trial, while the app is on (an inline web app button gives the app the
// sign-in data), and has no such button otherwise.
func TestHomeOpensTheMiniAppWhileItIsOn(t *testing.T) {
	w := newWorld(t)
	setupStore(t, w)
	u := w.customer(2103, "home_app")

	u.text("/menu")
	if buttonsHaveWebApp(u.last()) {
		t.Fatalf("the home screen without an app: %+v", buttons(u.last()))
	}
	const app = "https://shop.example.com/app/"
	w.h.miniApp.Store(&[]string{app}[0])
	u.text("/menu")
	third := u.last().kb.InlineKeyboard[2]
	if len(third) != 1 || third[0].WebApp == nil || third[0].WebApp.URL != app || third[0].Text != w.h.cat.T("en", "btn.store") {
		t.Fatalf("the home screen's third row: %+v", u.last().kb.InlineKeyboard)
	}
}

// The bottom menu is not persistent: on a phone the customer can minimize it and see the whole chat (the keyboard icon in
// the message box opens it again). A customer who still has the old, persistent menu is sent the new one at their next
// message, once.
func TestBottomMenuCanBeMinimized(t *testing.T) {
	w := newWorld(t)
	setupStore(t, w)
	u := w.customer(5501, "minimize")
	m := u.lastMenu()
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if m.IsPersistent || strings.Contains(string(raw), "is_persistent") || !m.Resize {
		t.Fatalf("the menu must be resized and not persistent: %s", raw)
	}

	// What the bot remembered for this customer was the persistent menu: they get the new one before the answer.
	old := *m
	old.IsPersistent = true
	if err := w.h.state.SaveMenu(context.Background(), u.id, state.SentMenu{Sig: fingerprint(&old)}); err != nil {
		t.Fatal(err)
	}
	n := len(u.menus())
	u.press("wallet")
	if got := u.menus(); len(got) != n+1 || got[len(got)-1].menu.IsPersistent {
		t.Fatalf("the customer with the old menu was not sent the new one: %d menus, was %d", len(got), n)
	}
	u.press("home")
	if got := len(u.menus()); got != n+1 {
		t.Fatalf("the menu was sent again with nothing changed: %d menus", got)
	}
}

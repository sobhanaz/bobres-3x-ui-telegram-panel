package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	corev1 "github.com/sobhanaz/bobres-3x-ui-telegram-panel/gen/proto/core/v1"
	"github.com/sobhanaz/bobres-3x-ui-telegram-panel/internal/bot/state"
	"github.com/sobhanaz/bobres-3x-ui-telegram-panel/internal/bot/tg"
	"github.com/sobhanaz/bobres-3x-ui-telegram-panel/internal/logging"
	"google.golang.org/grpc"
)

// logBuf is a log a test reads: the handler's lines, as the bot's own logger writes them (redaction included, so a field of the trail that the
// logger would hide shows here as hidden).
type logBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *logBuf) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

// entries are the log lines so far, each as its fields.
func (l *logBuf) entries() []map[string]any {
	l.mu.Lock()
	defer l.mu.Unlock()
	var out []map[string]any
	for _, ln := range strings.Split(strings.TrimSpace(l.b.String()), "\n") {
		var m map[string]any
		if ln != "" && json.Unmarshal([]byte(ln), &m) == nil {
			out = append(out, m)
		}
	}
	return out
}

// with are the lines whose message starts with msg.
func (l *logBuf) with(msg string) []map[string]any {
	var out []map[string]any
	for _, e := range l.entries() {
		if m, _ := e["msg"].(string); strings.HasPrefix(m, msg) {
			out = append(out, e)
		}
	}
	return out
}

// captureLog makes the handler log into a buffer at level ("debug", "info" or "warn").
func (w *world) captureLog(level string) *logBuf {
	buf := &logBuf{}
	w.h.log = logging.NewWithWriter(buf, "bot", level, "json")
	return buf
}

// refusingTG refuses the first messages that hold needle, the way Telegram refuses a message it does not like (an invalid button, say).
type refusingTG struct {
	*fakeTG
	mu     sync.Mutex
	needle string
	left   int
}

func (f *refusingTG) SendMessage(ctx context.Context, chatID int64, text string, kb *tg.Keyboard) (*tg.Message, error) {
	f.mu.Lock()
	refuse := f.left > 0 && strings.Contains(text, f.needle)
	if refuse {
		f.left--
	}
	f.mu.Unlock()
	if refuse {
		return nil, &tg.APIError{Code: 400, Description: "Bad Request: BUTTON_DATA_INVALID"}
	}
	return f.fakeTG.SendMessage(ctx, chatID, text, kb)
}

// An update that must answer (a tap on the bottom menu) and answers is one Info line with what it did: the route, the plans core sent, the message
// that went out. Nothing is said in Warn, and nothing is added to the chat.
func TestTapThatAnswersIsOneInfoLine(t *testing.T) {
	w := newWorld(t)
	setupStore(t, w)
	u := w.customer(3101, "traced")
	buf := w.captureLog("info")
	before := len(w.tg.all(3101))

	u.text(w.h.cat.T("en", "btn.buy"))

	if got := len(w.tg.all(3101)) - before; got != 1 {
		t.Fatalf("%d messages for one tap", got)
	}
	u.lastHas("Choose a plan")
	if n := len(buf.with("update ended without an answer")); n != 0 {
		t.Fatalf("a tap that answered is told as one that did not: %v", buf.entries())
	}
	served := buf.with("update served")
	if len(served) != 1 {
		t.Fatalf("%d lines for the update: %v", len(served), buf.entries())
	}
	e := served[0]
	trailText, _ := e["trail"].(string)
	if e["level"] != "INFO" || e["action"] != "tap:buy" || e["sent"] != float64(1) || e["update"] == nil ||
		!strings.Contains(trailText, "route: tap on the menu: buy") || !strings.Contains(trailText, "catalog: core sent 2 plans and 0 groups") || !strings.Contains(trailText, "plans: 1 on sale, no groups") ||
		!strings.Contains(trailText, "message ok (message ") {
		t.Errorf("the line: %v", e)
	}
	if strings.Contains(trailText, "REDACTED") {
		t.Errorf("the logger hid the trail: %v", e)
	}
}

// A command that is answered is the same. A callback or a text outside any scene is Debug, not Info.
func TestOnlyTapsAndCommandsAreInfo(t *testing.T) {
	w := newWorld(t)
	setupStore(t, w)
	u := w.customer(3102, "levels")
	buf := w.captureLog("debug")

	u.text("/new")
	u.press("home")
	u.text("some words")

	levels := map[string]string{}
	for _, e := range buf.with("update served") {
		levels[e["action"].(string)] = e["level"].(string)
	}
	want := map[string]string{"cmd:/new": "INFO", "cb:home": "DEBUG", "text": "DEBUG"}
	for action, level := range want {
		if levels[action] != level {
			t.Errorf("%s is logged at %q, want %q (all: %v)", action, levels[action], level, levels)
		}
	}
	// At the usual level only the first is there.
	quiet := w.captureLog("info")
	u.press("buy")
	u.text("more words")
	if n := len(quiet.with("update served")); n != 0 {
		t.Errorf("%d lines at Info for a button and a text: %v", n, quiet.entries())
	}
}

// A tap that ends with nothing sent to the user (here Telegram refuses the plan list) is told in a Warn line with its trail and is answered: the
// customer is told that it did not work and given the update's id, and the owner also reads the trail, which names the step that failed.
func TestTapWithoutAnswerIsToldAndAnswered(t *testing.T) {
	w := newWorld(t)
	owner := setupStore(t, w)
	u := w.customer(3103, "silent")
	rtg := &refusingTG{fakeTG: w.tg, needle: w.h.cat.T("en", "plans.title"), left: 2}
	w.h.tg = tracedTelegram{rtg}
	buf := w.captureLog("info")

	u.text(w.h.cat.T("en", "btn.buy"))

	warned := buf.with("update ended without an answer")
	if len(warned) != 1 {
		t.Fatalf("%d warnings: %v", len(warned), buf.entries())
	}
	e := warned[0]
	trailText, _ := e["trail"].(string)
	if e["level"] != "WARN" || e["action"] != "tap:buy" || e["sent"] != float64(0) ||
		!strings.Contains(trailText, "message FAILED: telegram: 400 Bad Request: BUTTON_DATA_INVALID") || !strings.Contains(trailText, "plans: 1 on sale") {
		t.Errorf("the warning: %v", e)
	}
	answer := u.last()
	update := int64(e["update"].(float64))
	if !strings.Contains(answer.text, "I could not answer that") || !strings.Contains(answer.text, "(ref "+itoa(update)+")") {
		t.Errorf("the customer's answer: %q (update %d)", answer.text, update)
	}
	if strings.Contains(answer.text, "<code>") || strings.Contains(answer.text, "catalog") {
		t.Errorf("a customer reads the trail: %q", answer.text)
	}

	// The owner reads it.
	owner.text(w.h.cat.T("en", "btn.buy"))
	staff := owner.last()
	if !strings.Contains(staff.text, "I could not answer that") || !strings.Contains(staff.text, "<code>") ||
		!strings.Contains(staff.text, "BUTTON_DATA_INVALID") || !strings.Contains(staff.text, "catalog: core sent 2 plans") {
		t.Errorf("the owner's answer: %q", staff.text)
	}

	// A fresh bottom menu that comes ahead of the answer (the user's was an old one) is not the answer: the silence is told all the same.
	stale := w.customer(3110, "stale")
	if err := w.h.state.SaveMenu(context.Background(), 3110, state.SentMenu{Sig: "an old menu", Labels: map[string]string{}}); err != nil {
		t.Fatal(err)
	}
	rtg.mu.Lock()
	rtg.left = 1
	rtg.mu.Unlock()
	before := len(buf.with("update ended without an answer"))
	stale.text(w.h.cat.T("en", "btn.buy"))
	if got := len(buf.with("update ended without an answer")); got != before+1 {
		t.Errorf("a fresh menu was taken for the answer: %d warnings, want %d (%v)", got, before+1, buf.entries())
	}
	stale.lastHas("I could not answer that")
	if n := len(stale.menus()); n < 2 {
		t.Errorf("the fresh menu was not sent: %d menus", n)
	}

	// Telegram takes it again: an ordinary answer, no warning.
	before = len(buf.with("update ended without an answer"))
	u.text(w.h.cat.T("en", "btn.buy"))
	u.lastHas("Choose a plan")
	if got := len(buf.with("update ended without an answer")); got != before {
		t.Errorf("a tap that answered is told as one that did not")
	}
}

func itoa(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// A test that replaces the Telegram client with its own does not get the silence of an update told: nothing could be counted.
func TestSilenceIsNotToldWithoutTheCountingClient(t *testing.T) {
	w := newWorld(t)
	setupStore(t, w)
	u := w.customer(3104, "plain")
	w.h.tg = w.tg // not wrapped
	buf := w.captureLog("info")
	u.text(w.h.cat.T("en", "btn.buy"))
	u.lastHas("Choose a plan")
	if served := buf.with("update served"); len(served) != 1 || served[0]["sent"] != nil {
		t.Errorf("a line with a count that is not one: %v", buf.entries())
	}
}

// slowCore holds ListPlans until it is told to go on.
type slowCore struct {
	corev1.CoreServiceClient
	release chan struct{}
}

func (c slowCore) ListPlans(ctx context.Context, in *corev1.ListPlansRequest, opts ...grpc.CallOption) (*corev1.ListPlansResponse, error) {
	select {
	case <-c.release:
	case <-ctx.Done():
	}
	return c.CoreServiceClient.ListPlans(ctx, in, opts...)
}

// waitFor polls until cond holds.
func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// An update that does not end is told while it runs: a Warn line with the trail so far (it ends at the step the handler is in: the call to core),
// and a message to a staff member. A customer's update is told in the log only. When the update ends it is an ordinary one.
func TestSlowUpdateIsToldWhileItRuns(t *testing.T) {
	w := newWorld(t)
	owner := setupStore(t, w)
	cust := w.customer(3105, "patient")
	w.h.slowAfter = 100 * time.Millisecond
	buf := w.captureLog("info")

	for _, who := range []struct {
		p     *person
		staff bool
	}{{owner, true}, {cust, false}} {
		release := make(chan struct{})
		w.h.core = slowCore{CoreServiceClient: w.stack.Core, release: release}
		before := len(buf.with("update is slow"))
		done := make(chan struct{})
		go func() {
			defer close(done)
			who.p.text("/new")
		}()
		waitFor(t, "the slow-update line", func() bool { return len(buf.with("update is slow")) > before })
		slow := buf.with("update is slow")[before]
		if trailText, _ := slow["trail"].(string); !strings.Contains(trailText, "route: command /new") ||
			!strings.HasSuffix(trailText, "catalog: asking core for the plans") {
			t.Errorf("staff=%v: the trail of the slow update: %q", who.staff, trailText)
		}
		if who.staff {
			waitFor(t, "the staff message", func() bool { return who.p.count("is still running") > 0 })
			who.p.lastHas("catalog: asking core for the plans")
		}
		close(release)
		<-done
		who.p.lastHas("Choose a plan")
		if !who.staff && who.p.count("is still running") != 0 {
			t.Errorf("a customer got the slow-update message")
		}
		if who.staff && who.p.count("is still running") != 1 {
			t.Errorf("the staff member got the slow-update message %d times", who.p.count("is still running"))
		}
	}
	w.h.core = w.stack.Core
	if n := len(buf.with("update ended without an answer")); n != 0 {
		t.Errorf("a slow update that answered is told as one that did not: %v", buf.entries())
	}
}

// A user over the rate limit is told in the log once a minute, and a tap or a command is answered with the limit once every ten seconds; any other
// message stays unanswered, as it always did.
func TestRateLimitIsSaid(t *testing.T) {
	w := newWorld(t)
	owner := setupStore(t, w)
	lim := newMemLimiter("bot:rl:")
	w.h.limiter = lim
	owner.text("/set limits.bot_per_10s 5")
	owner.sees("Saved")
	u := w.customer(3106, "fast")
	lim.reset()
	buf := w.captureLog("info")
	say := func(text string) int {
		before := len(w.tg.all(3106))
		u.text(text)
		return len(w.tg.all(3106)) - before
	}
	wallet := w.h.cat.T("en", "btn.wallet")
	for i := 0; i < 5; i++ {
		if got := say(wallet); got != 1 {
			t.Fatalf("tap %d: %d messages", i+1, got)
		}
	}
	if got := say(wallet); got != 1 { // the sixth: over the limit; the limit is the answer
		t.Fatalf("the first tap over the limit: %d messages", got)
	}
	u.lastHas("Too many requests")
	if got := say(wallet); got != 0 { // and not again within ten seconds
		t.Fatalf("a second tap over the limit within ten seconds: %d messages", got)
	}
	if got := say("hello there"); got != 0 { // a message that is neither stays unanswered
		t.Fatalf("a text over the limit: %d messages", got)
	}
	dropped := buf.with("updates dropped")
	if len(dropped) != 1 {
		t.Fatalf("%d lines for the user over the limit: %v", len(dropped), buf.entries())
	}
	if e := dropped[0]; e["level"] != "WARN" || e["limit"] != float64(5) || !strings.Contains(e["msg"].(string), "limits.bot_per_10s") {
		t.Errorf("the line: %v", e)
	}

	// Ten seconds later the next tap is answered with the limit again.
	w.h.rateMu.Lock()
	at := w.h.rateAt[3106]
	at.said = at.said.Add(-time.Minute)
	w.h.rateAt[3106] = at
	w.h.rateMu.Unlock()
	if got := say(wallet); got != 1 {
		t.Fatalf("a tap over the limit after ten seconds: %d messages", got)
	}
}

// An update that waited long for a worker says so, and one that Telegram delivers again is said to be skipped.
func TestQueueWaitAndRepeatedUpdatesAreSaid(t *testing.T) {
	w := newWorld(t)
	setupStore(t, w)
	u := w.customer(3107, "queued")
	w.h.queueWarn = time.Second
	buf := w.captureLog("info")
	update := func(id int64, received time.Time) tg.Update {
		return tg.Update{UpdateID: id, Received: received, Message: &tg.Message{MessageID: int(id), From: u.from(),
			Chat: tg.Chat{ID: u.id, Type: "private"}, Text: "/menu"}}
	}

	w.h.Handle(context.Background(), update(777001, time.Now().Add(-3*time.Second)))
	waited := buf.with("update waited for a worker")
	if len(waited) != 1 || waited[0]["level"] != "WARN" || waited[0]["wait_ms"].(float64) < 3000 || waited[0]["update"] != float64(777001) {
		t.Fatalf("the wait: %v", buf.entries())
	}
	w.h.Handle(context.Background(), update(777002, time.Now()))  // no wait worth saying
	w.h.Handle(context.Background(), update(777003, time.Time{})) // not stamped (a webhook test, say)
	if n := len(buf.with("update waited for a worker")); n != 1 {
		t.Errorf("%d lines about waiting", n)
	}

	before := len(w.tg.all(3107))
	w.h.Handle(context.Background(), update(777002, time.Now())) // the same update again
	if got := len(w.tg.all(3107)) - before; got != 0 {
		t.Errorf("an update handled already was answered again: %d messages", got)
	}
	if skipped := buf.with("update skipped"); len(skipped) != 1 || skipped[0]["update"] != float64(777002) || skipped[0]["level"] != "INFO" {
		t.Errorf("the skip: %v", buf.entries())
	}
}

// The trail keeps its first steps and counts the rest, and a step in a line is never longer than the limit.
func TestTrailIsBounded(t *testing.T) {
	tr := newTrail(1, 10)
	for i := 0; i < trailMaxSteps+5; i++ {
		tr.note("step %d", i)
	}
	text := tr.text()
	if !strings.Contains(text, "step 0") || !strings.Contains(text, "step 29") || strings.Contains(text, "step 30") || !strings.HasSuffix(text, "… 5 more") {
		t.Errorf("the trail: %q", text)
	}
	long := newTrail(2, 10)
	long.call("message", 10, 1, &tg.APIError{Code: 400, Description: strings.Repeat("x", 500)})
	if n := len([]rune(long.text())); n > trailMaxError+40 {
		t.Errorf("a failed call takes %d characters", n)
	}
	if got := shorten(strings.Repeat("é", 10), 4); got != "ééé…" {
		t.Errorf("shorten: %q", got)
	}
	var none *trail // an update that has no trail (the notifier's calls) notes nothing and fails nothing
	none.note("x")
	none.call("message", 1, 1, nil)
}

// Only what reaches the user's chat is an answer: a message to another chat and a refused send are not, an edit that went through is, and an edit
// that Telegram refuses is a step only.
func TestOnlyWhatReachesTheUserIsAnAnswer(t *testing.T) {
	tr := newTrail(1, 10)
	tr.call("message", 99, 5, nil) // staff, say
	tr.call("message", 10, 0, &tg.APIError{Code: 403, Description: "Forbidden: bot was blocked by the user"})
	if _, sent := tr.finish(); sent != 0 {
		t.Fatalf("%d answers", sent)
	}
	tr = newTrail(2, 10)
	tr.edit("edit", 10, 7, &tg.APIError{Code: 400, Description: "Bad Request: message is not modified"})
	if _, sent := tr.finish(); sent != 0 {
		t.Fatalf("a refused edit is an answer")
	}
	tr = newTrail(3, 10)
	tr.edit("edit", 10, 7, nil)
	tr.call("photo", 10, 8, nil)
	text, sent := tr.finish()
	if sent != 2 || !strings.Contains(text, "edit ok (message 7)") || !strings.Contains(text, "photo ok (message 8)") {
		t.Errorf("%d answers: %q", sent, text)
	}
}

// Every item of the bottom menu, tapped by whoever may see it, and every command a customer has, answers with something: the tap that ends in
// silence is the bug this file exists to find, so none of them may. A label tapped by someone who cannot see it (a stale keyboard) is included.
func TestEveryTapAndCommandAnswers(t *testing.T) {
	w := newWorld(t)
	owner := setupStore(t, w)
	buf := w.captureLog("info")
	people := map[string]*person{"owner": owner, "customer": w.customer(3108, "everyone"), "persian": w.persian(3109, "farsi")}
	for name, p := range people {
		lang := "en"
		if name == "persian" {
			lang = "fa"
		}
		p.text("/menu")
		for _, it := range menuItems {
			label := w.h.cat.T(lang, it.key)
			before := len(w.tg.all(p.id))
			p.text(label)
			if len(w.tg.all(p.id)) == before {
				t.Errorf("%s: the tap on %q (%s) got no answer", name, label, it.data)
			}
			p.text("/menu") // a clean screen again, and out of any scene the tap opened
		}
		for _, cmd := range []string{"/new", "/renew", "/status", "/codes", "/affiliate", "/terms", "/paysupport", "/menu", "/cancel", "/nonsense"} {
			before := len(w.tg.all(p.id))
			p.text(cmd)
			if len(w.tg.all(p.id)) == before {
				t.Errorf("%s: %s got no answer", name, cmd)
			}
		}
	}
	for _, e := range buf.with("update ended without an answer") {
		t.Errorf("told as unanswered: %v", e)
	}
}

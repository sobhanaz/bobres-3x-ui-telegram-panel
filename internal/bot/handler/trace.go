package handler

import (
	"context"
	"fmt"
	"html"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sobhanaz/bobres-3x-ui-telegram-panel/internal/bot/tg"
)

// The trail of an update. A tap that gets no answer used to leave nothing: the handler returned, no one was told, and neither the log nor the
// customer showed why. Handle now keeps a short trail for each update (a few words for each step it took, and what it sent to the user's chat)
// and tells it however the update ends:
//
//   - an update that must be answered (a tap on the bottom menu, a command) and sent nothing to the user gets a Warn line with its trail, and an
//     answer of its own: "I could not answer that", with a reference that is the update's id in the log. A staff member reads the trail in it;
//   - an update still running after slowAfter gets a Warn line while it runs (the trail shows the step it is in), and a staff member a message;
//   - every other update is one line: Info for a tap or a command, Debug for the rest;
//   - an update that waited long for a worker (a handler of the same worker was slow) says so, and so does one the rate limit dropped.
//
// Warn lines are kept by the System page of the dashboard too, so the owner can read them without a shell.

const (
	trailMaxSteps = 30   // steps kept; the rest are only counted
	trailMaxText  = 1500 // characters of a trail in a log line or a message
	trailMaxError = 160  // characters of a Telegram error in a step

	defaultSlowAfter   = 10 * time.Second // an update that has not ended by then is slow
	defaultQueueWarn   = 5 * time.Second  // an update that waited this long for a worker is said to have
	rateNoticeInterval = 10 * time.Second // a user over the rate limit is answered once in this time
	rateLogInterval    = time.Minute      // and the log says so once in this time for each user
)

// trail is what one update did. It is written by the goroutine that serves the update and read by the slow-update timer, so it has a lock.
type trail struct {
	update int64     // the update's id: the reference the user is given and the log line carries
	chat   int64     // the user's chat: only what goes there is an answer to the user
	began  time.Time // when Handle began

	mu     sync.Mutex
	steps  []string
	more   int    // steps past trailMaxSteps
	sent   int    // messages, photos, documents, invoices, copies and menus that reached the user's chat, edits of them too
	failed int    // sends to any chat that Telegram refused
	staff  bool   // the user is staff: a slow update is told to them too
	lang   string // their language
	done   bool   // the update ended: the slow-update timer says nothing more
}

func newTrail(update, chat int64) *trail {
	return &trail{update: update, chat: chat, began: time.Now()}
}

type trailKey struct{}

// trailOf is the trail of the update ctx belongs to (nil: it belongs to none; every method of a nil trail does nothing).
func trailOf(ctx context.Context) *trail {
	t, _ := ctx.Value(trailKey{}).(*trail)
	return t
}

// note adds a step: what the handler did or decided, in a few words.
func (t *trail) note(format string, args ...any) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.addLocked(fmt.Sprintf(format, args...))
}

func (t *trail) addLocked(s string) {
	if len(t.steps) >= trailMaxSteps {
		t.more++
		return
	}
	t.steps = append(t.steps, fmt.Sprintf("+%dms %s", time.Since(t.began).Milliseconds(), s))
}

// call notes a call to Telegram. A send to the user's chat that went through counts as an answer; a failed one is only a step (the error is
// shortened: it is Telegram's description).
func (t *trail) call(kind string, chat int64, messageID int, err error) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	switch {
	case err != nil:
		t.failed++
		t.addLocked(fmt.Sprintf("%s FAILED: %s", kind, shorten(err.Error(), trailMaxError)))
	case chat != t.chat:
		t.addLocked(kind + " ok (another chat)")
	default:
		t.sent++
		if messageID != 0 {
			t.addLocked(fmt.Sprintf("%s ok (message %d)", kind, messageID))
		} else {
			t.addLocked(kind + " ok")
		}
	}
}

// notAnAnswer takes back the last send as an answer: a fresh bottom menu that comes ahead of the answer (refreshMenu) is not one, and an update
// whose handler then sends nothing must still be told.
func (t *trail) notAnAnswer() {
	if t == nil {
		return
	}
	t.mu.Lock()
	if t.sent > 0 {
		t.sent--
	}
	t.mu.Unlock()
}

// setUser records who is served, for the slow-update message.
func (t *trail) setUser(staff bool, lang string) {
	if t == nil {
		return
	}
	t.mu.Lock()
	t.staff, t.lang = staff, lang
	t.mu.Unlock()
}

// text is the trail in one line, cut to trailMaxText.
func (t *trail) text() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.textLocked()
}

func (t *trail) textLocked() string {
	s := strings.Join(t.steps, "; ")
	if t.more > 0 {
		s += fmt.Sprintf("; … %d more", t.more)
	}
	return shorten(s, trailMaxText)
}

// finish marks the update ended and returns its trail and what it sent to the user.
func (t *trail) finish() (text string, sent int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.done = true
	return t.textLocked(), t.sent
}

// shorten cuts s to n characters, ending in an ellipsis when it was longer.
func shorten(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

// note adds a step to the update's trail.
func (r *req) note(format string, args ...any) { r.trail.note(format, args...) }

// tracedTelegram is the Telegram client Handle serves with: what an update sends is noted in its trail (the context carries it), and what reaches
// the user's chat is counted as the answer. Calls made with a context that has no trail (the notifier's, a timer's) are not noted.
type tracedTelegram struct{ Telegram }

func idOf(m *tg.Message) int {
	if m == nil {
		return 0
	}
	return m.MessageID
}

func (t tracedTelegram) SendMessage(ctx context.Context, chatID int64, text string, kb *tg.Keyboard) (*tg.Message, error) {
	m, err := t.Telegram.SendMessage(ctx, chatID, text, kb)
	trailOf(ctx).call("message", chatID, idOf(m), err)
	return m, err
}

func (t tracedTelegram) SendMenu(ctx context.Context, chatID int64, text string, menu *tg.Menu) (*tg.Message, error) {
	m, err := t.Telegram.SendMenu(ctx, chatID, text, menu)
	trailOf(ctx).call("menu", chatID, idOf(m), err)
	return m, err
}

func (t tracedTelegram) SendPhoto(ctx context.Context, chatID int64, p tg.Photo, caption string, kb *tg.Keyboard) (*tg.Message, error) {
	m, err := t.Telegram.SendPhoto(ctx, chatID, p, caption, kb)
	trailOf(ctx).call("photo", chatID, idOf(m), err)
	return m, err
}

func (t tracedTelegram) SendDocument(ctx context.Context, chatID int64, fileID, caption string, kb *tg.Keyboard) (*tg.Message, error) {
	m, err := t.Telegram.SendDocument(ctx, chatID, fileID, caption, kb)
	trailOf(ctx).call("document", chatID, idOf(m), err)
	return m, err
}

func (t tracedTelegram) SendInvoice(ctx context.Context, chatID int64, inv tg.Invoice) (*tg.Message, error) {
	m, err := t.Telegram.SendInvoice(ctx, chatID, inv)
	trailOf(ctx).call("invoice", chatID, idOf(m), err)
	return m, err
}

func (t tracedTelegram) CopyMessage(ctx context.Context, chatID int64, fromChat string, postID int64, kb *tg.Keyboard) error {
	err := t.Telegram.CopyMessage(ctx, chatID, fromChat, postID, kb)
	trailOf(ctx).call("copy", chatID, 0, err)
	return err
}

// An edit that Telegram refuses is an ordinary event (the same text again), and Handle sends a new message then: it is a step, never a failure.

func (t tracedTelegram) EditMessageText(ctx context.Context, chatID int64, messageID int, text string, kb *tg.Keyboard) error {
	err := t.Telegram.EditMessageText(ctx, chatID, messageID, text, kb)
	trailOf(ctx).edit("edit", chatID, messageID, err)
	return err
}

func (t tracedTelegram) EditMessageReplyMarkup(ctx context.Context, chatID int64, messageID int, kb *tg.Keyboard) error {
	err := t.Telegram.EditMessageReplyMarkup(ctx, chatID, messageID, kb)
	trailOf(ctx).edit("edit of buttons", chatID, messageID, err)
	return err
}

func (t tracedTelegram) AnswerCallback(ctx context.Context, callbackID, text string, alert bool) error {
	err := t.Telegram.AnswerCallback(ctx, callbackID, text, alert)
	if err != nil {
		trailOf(ctx).note("callback answer refused: %s", shorten(err.Error(), trailMaxError))
	} else {
		trailOf(ctx).note("callback answered")
	}
	return err
}

// edit notes an edit of a message: one that went through is an answer, one that did not is a step.
func (t *trail) edit(kind string, chat int64, messageID int, err error) {
	if t == nil {
		return
	}
	if err != nil {
		t.note("%s refused: %s", kind, shorten(err.Error(), trailMaxError))
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if chat == t.chat {
		t.sent++
	}
	t.addLocked(fmt.Sprintf("%s ok (message %d)", kind, messageID))
}

// countsSends: Handle serves with the client that counts what an update sends. A test may put another in its place; an update's silence is not
// told then, as it could not be counted.
func (h *Handler) countsSends() bool {
	_, ok := h.tg.(tracedTelegram)
	return ok
}

// endTrace tells how an update ended (see the top of this file).
func (h *Handler) endTrace(r *req, tr *trail) {
	steps, sent := tr.finish()
	ms := time.Since(tr.began).Milliseconds()
	attrs := []any{"action", r.action, "update", tr.update, "user", r.from.ID, "ms", ms, "trail", steps}
	counted := h.countsSends()
	if counted {
		attrs = append(attrs, "sent", sent)
	}
	switch {
	case r.mustAnswer && counted && sent == 0:
		h.log.Warn("update ended without an answer", attrs...)
		h.answerNothing(r, steps)
	case r.mustAnswer:
		h.log.Info("update served", attrs...)
	default:
		h.log.Debug("update served", attrs...)
	}
}

// answerNothing answers a tap or a command that the handlers left without any answer: the user is told it did not work, with the update's id as
// the reference to give the owner; a staff member also reads the trail.
func (h *Handler) answerNothing(r *req, steps string) {
	text := r.t("error.no_answer", "ref", strconv.FormatInt(r.trail.update, 10))
	if r.isTeam() {
		text += "\n\n<code>" + html.EscapeString(shorten(steps, trailMaxText)) + "</code>"
	}
	r.send(text, homeKeyboard(r))
}

// slowUpdate runs when an update has not ended after slowAfter: the log says where it is, and a staff member is told in their chat.
func (h *Handler) slowUpdate(tr *trail) {
	tr.mu.Lock()
	if tr.done {
		tr.mu.Unlock()
		return
	}
	steps, staff, lang := tr.textLocked(), tr.staff, tr.lang
	tr.mu.Unlock()
	h.log.Warn("update is slow", "update", tr.update, "after_ms", time.Since(tr.began).Milliseconds(), "trail", steps)
	if !staff {
		return
	}
	// With a context that has no trail: this message is not the answer to the update.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	text := h.cat.T(lang, "trace.slow", "seconds", strconv.FormatFloat(time.Since(tr.began).Seconds(), 'f', 0, 64), "trail", html.EscapeString(steps))
	if _, err := h.tg.SendMessage(ctx, tr.chat, text, nil); err != nil {
		h.log.Warn("slow-update message not sent", "err", err)
	}
}

// rateDropped is what a user over the rate limit gets: the log says it once a minute (the line names the setting), and a tap on the bottom menu
// or a command is answered with the limit once in rateNoticeInterval. Any other message stays unanswered, as it always did.
func (h *Handler) rateDropped(r *req, perTen int) {
	now := time.Now()
	h.rateMu.Lock()
	if len(h.rateAt) > 2000 { // bounded: forgotten ones are asked again
		clear(h.rateAt)
	}
	at := h.rateAt[r.from.ID]
	h.rateMu.Unlock()
	logIt := now.Sub(at.logged) >= rateLogInterval
	// Only a message that could be answered is looked at (the menu is read from Redis): a flood of them is not.
	sayIt := r.cb == nil && now.Sub(at.said) >= rateNoticeInterval && h.asksForAction(r)
	if logIt {
		at.logged = now
	}
	if sayIt {
		at.said = now
	}
	h.rateMu.Lock()
	h.rateAt[r.from.ID] = at
	h.rateMu.Unlock()
	if logIt {
		h.log.Warn("updates dropped: the user is over the rate limit (limits.bot_per_10s)", "user", r.from.ID, "limit", perTen, "update", r.trail.update)
	}
	if sayIt {
		r.send(r.t("error.rate"), nil)
	}
}

// rateTimes is when a user over the rate limit was last logged and last answered.
type rateTimes struct{ logged, said time.Time }

// asksForAction: the message is a command or a tap on the bottom menu.
func (h *Handler) asksForAction(r *req) bool {
	if r.msg == nil || r.msg.Text == "" {
		return false
	}
	if _, _, ok := command(r.msg.Text); ok {
		return true
	}
	_, tap := h.menuTap(r)
	return tap
}

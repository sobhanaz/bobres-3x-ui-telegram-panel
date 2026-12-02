// Package tg is a small Telegram Bot API client: only the methods the bot
// uses, typed, with the token kept out of every error message.
package tg

import (
	"strings"
	"time"
)

// User is a Telegram user or bot.
type User struct {
	ID           int64  `json:"id"`
	IsBot        bool   `json:"is_bot"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name,omitempty"`
	Username     string `json:"username,omitempty"`
	LanguageCode string `json:"language_code,omitempty"`
}

// BotCommand is one entry of the bot's command menu: the command without
// its slash, and what it does.
type BotCommand struct {
	Command     string `json:"command"`
	Description string `json:"description"`
}

// Chat is where a message lives.
type Chat struct {
	ID       int64  `json:"id"`
	Type     string `json:"type"`               // private | group | supergroup | channel
	Title    string `json:"title,omitempty"`    // groups and channels
	Username string `json:"username,omitempty"` // public chats
	// HasProtectedContent: Restrict saving content is on, so a message of the chat cannot be forwarded or copied (getChat only).
	HasProtectedContent bool `json:"has_protected_content,omitempty"`
}

// ChatMember is a user's membership in a chat (getChatMember).
type ChatMember struct {
	// Status: creator, administrator, member, restricted, left or kicked.
	Status string `json:"status"`
	// IsMember: whether a restricted user is still in the chat.
	IsMember bool `json:"is_member,omitempty"`
	User     User `json:"user"`
	// CanPostMessages: an administrator of a channel who may post in it (Telegram sends it for channel administrators only).
	CanPostMessages bool `json:"can_post_messages,omitempty"`
}

// CanPost reports whether the member may post in the chat: its creator, or an administrator of a channel allowed to post, or any
// administrator of a group (chatType is the chat's type).
func (m *ChatMember) CanPost(chatType string) bool {
	switch {
	case m.Status == "creator":
		return true
	case m.Status != "administrator":
		return false
	case chatType == "channel":
		return m.CanPostMessages
	}
	return true
}

// Joined reports whether the user is in the chat.
func (m *ChatMember) Joined() bool {
	switch m.Status {
	case "creator", "administrator", "member":
		return true
	case "restricted":
		return m.IsMember
	}
	return false
}

// IsAdmin reports whether the user administers the chat.
func (m *ChatMember) IsAdmin() bool { return m.Status == "creator" || m.Status == "administrator" }

// PhotoSize is one resolution of a photo.
type PhotoSize struct {
	FileID       string `json:"file_id"`
	FileUniqueID string `json:"file_unique_id"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	FileSize     int    `json:"file_size,omitempty"`
}

// UserProfilePhotos is a page of a user's profile photos, the current one
// first, each in up to 4 sizes.
type UserProfilePhotos struct {
	TotalCount int           `json:"total_count"`
	Photos     [][]PhotoSize `json:"photos"`
}

// Message is a chat message.
type Message struct {
	MessageID int         `json:"message_id"`
	From      *User       `json:"from,omitempty"`
	Chat      Chat        `json:"chat"`
	Date      int64       `json:"date"`
	Text      string      `json:"text,omitempty"`
	Caption   string      `json:"caption,omitempty"`
	Photo     []PhotoSize `json:"photo,omitempty"`
	// Document: a file, e.g. a screenshot sent "as file" (uncompressed).
	Document *Document `json:"document,omitempty"`
	// Attachments the bot does not take (only their presence matters).
	Voice     *Media `json:"voice,omitempty"`
	Audio     *Media `json:"audio,omitempty"`
	Video     *Media `json:"video,omitempty"`
	VideoNote *Media `json:"video_note,omitempty"`
	Animation *Media `json:"animation,omitempty"`
	Sticker   *Media `json:"sticker,omitempty"`
	// MediaGroupID: the message is one part of an album.
	MediaGroupID string `json:"media_group_id,omitempty"`
	// ReplyToMessage: the message this one answers (Telegram's reply).
	ReplyToMessage *Message `json:"reply_to_message,omitempty"`
	// SuccessfulPayment: a Telegram Stars payment completed.
	SuccessfulPayment *SuccessfulPayment `json:"successful_payment,omitempty"`
}

// Media is an attachment of a kind the bot does not take: a voice message,
// audio, a video, a video note, an animation or a sticker.
type Media struct {
	FileID   string `json:"file_id"`
	MimeType string `json:"mime_type,omitempty"`
	FileSize int64  `json:"file_size,omitempty"`
}

// HasOtherMedia reports an attachment that is neither a photo nor a document
// (a voice message, a video...).
func (m *Message) HasOtherMedia() bool {
	return m.Voice != nil || m.Audio != nil || m.Video != nil || m.VideoNote != nil || m.Animation != nil || m.Sticker != nil
}

// LargestPhotoSize returns the biggest size of the message's photo (nil
// without a photo).
func (m *Message) LargestPhotoSize() *PhotoSize {
	var best *PhotoSize
	for i := range m.Photo {
		if p := &m.Photo[i]; best == nil || p.Width*p.Height > best.Width*best.Height {
			best = p
		}
	}
	return best
}

// Document is a file attached to a message.
type Document struct {
	FileID       string `json:"file_id"`
	FileUniqueID string `json:"file_unique_id"`
	FileName     string `json:"file_name,omitempty"`
	MimeType     string `json:"mime_type,omitempty"`
	FileSize     int64  `json:"file_size,omitempty"`
}

// ImageFile returns the file id of a picture in the message: the largest photo
// size, or an image sent as a file. "" when there is none.
func (m *Message) ImageFile() string {
	if id := m.LargestPhoto(); id != "" {
		return id
	}
	if d := m.Document; d != nil && strings.HasPrefix(strings.ToLower(d.MimeType), "image/") {
		return d.FileID
	}
	return ""
}

// SuccessfulPayment is the service message after a completed payment.
type SuccessfulPayment struct {
	Currency                string `json:"currency"`
	TotalAmount             int64  `json:"total_amount"`
	InvoicePayload          string `json:"invoice_payload"`
	TelegramPaymentChargeID string `json:"telegram_payment_charge_id"`
	ProviderPaymentChargeID string `json:"provider_payment_charge_id,omitempty"`
}

// PreCheckoutQuery asks the bot to confirm a payment before Telegram charges
// it; it must be answered within 10 seconds.
type PreCheckoutQuery struct {
	ID             string `json:"id"`
	From           User   `json:"from"`
	Currency       string `json:"currency"`
	TotalAmount    int64  `json:"total_amount"`
	InvoicePayload string `json:"invoice_payload"`
}

// LabeledPrice is one invoice line (Stars invoices have exactly one).
type LabeledPrice struct {
	Label  string `json:"label"`
	Amount int64  `json:"amount"`
}

// Invoice is a Telegram Stars invoice (currency XTR).
type Invoice struct {
	Title       string // 1-32 characters
	Description string // 1-255 characters
	Payload     string // 1-128 bytes, opaque to the user
	Stars       int64
	// StartParameter non-empty: a forwarded copy cannot be paid by someone else.
	StartParameter string
}

// LargestPhoto returns the file id of the biggest photo size, or "".
func (m *Message) LargestPhoto() string {
	best, id := -1, ""
	for _, p := range m.Photo {
		if p.Width*p.Height > best {
			best, id = p.Width*p.Height, p.FileID
		}
	}
	return id
}

// CallbackQuery is a press on an inline keyboard button.
type CallbackQuery struct {
	ID      string   `json:"id"`
	From    User     `json:"from"`
	Message *Message `json:"message,omitempty"`
	Data    string   `json:"data,omitempty"`
}

// ChatMemberUpdated reports a change of a member's status in a chat. As
// my_chat_member in a private chat it is the bot's own status there:
// "kicked" when the user blocked the bot, "member" when they came back.
type ChatMemberUpdated struct {
	Chat          Chat       `json:"chat"`
	From          User       `json:"from"`
	Date          int64      `json:"date"`
	OldChatMember ChatMember `json:"old_chat_member"`
	NewChatMember ChatMember `json:"new_chat_member"`
}

// Update is one incoming event.
type Update struct {
	UpdateID         int64              `json:"update_id"`
	Message          *Message           `json:"message,omitempty"`
	CallbackQuery    *CallbackQuery     `json:"callback_query,omitempty"`
	PreCheckoutQuery *PreCheckoutQuery  `json:"pre_checkout_query,omitempty"`
	MyChatMember     *ChatMemberUpdated `json:"my_chat_member,omitempty"`

	// Received is when the bot took the update from Telegram (the dispatcher sets it): how long it waited for a worker is told from it.
	Received time.Time `json:"-"`
}

// Sender returns the user who caused the update, or nil.
func (u *Update) Sender() *User {
	switch {
	case u.CallbackQuery != nil:
		return &u.CallbackQuery.From
	case u.PreCheckoutQuery != nil:
		return &u.PreCheckoutQuery.From
	case u.MyChatMember != nil:
		return &u.MyChatMember.From
	case u.Message != nil:
		return u.Message.From
	default:
		return nil
	}
}

// Button styles: the colors Telegram gives a button. They are the only values
// it takes; any other fails the whole message ("Invalid button style
// specified"). No style leaves the app's own look.
const (
	StylePrimary = "primary" // blue
	StyleSuccess = "success" // green
	StyleDanger  = "danger"  // red
)

// Button is one inline keyboard button: either callback data or a URL.
type Button struct {
	Text         string      `json:"text"`
	CallbackData string      `json:"callback_data,omitempty"`
	URL          string      `json:"url,omitempty"`
	WebApp       *WebAppInfo `json:"web_app,omitempty"`
	Style        string      `json:"style,omitempty"` // one of the styles above, or none
}

// Primary returns the button in blue.
func (b Button) Primary() Button {
	b.Style = StylePrimary
	return b
}

// Success returns the button in green.
func (b Button) Success() Button {
	b.Style = StyleSuccess
	return b
}

// Danger returns the button in red.
func (b Button) Danger() Button {
	b.Style = StyleDanger
	return b
}

// Keyboard is an inline keyboard: rows of buttons.
type Keyboard struct {
	InlineKeyboard [][]Button `json:"inline_keyboard"`
}

// Row appends a row of buttons and returns the keyboard (for chaining).
func (k *Keyboard) Row(buttons ...Button) *Keyboard {
	if len(buttons) > 0 {
		k.InlineKeyboard = append(k.InlineKeyboard, buttons)
	}
	return k
}

// CB is a callback button.
func CB(text, data string) Button { return Button{Text: text, CallbackData: data} }

// Link is a URL button.
func Link(text, url string) Button { return Button{Text: text, URL: url} }

// WebApp is an inline button that opens a Mini App (private chats only).
func WebApp(text, url string) Button { return Button{Text: text, WebApp: &WebAppInfo{URL: url}} }

// MenuButton is a button of the reply keyboard: a tap sends its text as a
// message. It never carries a Mini App: Telegram gives one opened from a reply
// keyboard button no sign-in data (WebAppInitData is empty), so the app could
// not know who the customer is. Inline buttons and the menu button do.
type MenuButton struct {
	Text  string `json:"text"`
	Style string `json:"style,omitempty"` // as Button's
}

// WebAppInfo is a Mini App: the HTTPS address Telegram opens.
type WebAppInfo struct {
	URL string `json:"url"`
}

// MenuButtonWebApp is the menu button next to the message box when it opens
// a Mini App (setChatMenuButton).
type MenuButtonWebApp struct {
	Text string
	URL  string
}

// Menu is a reply keyboard (the bottom menu). Only a new message can carry it:
// edits take inline keyboards only. IsPersistent keeps it open; without it the
// user can minimize it and open it again with the keyboard icon.
type Menu struct {
	Keyboard     [][]MenuButton `json:"keyboard"`
	IsPersistent bool           `json:"is_persistent,omitempty"`
	Resize       bool           `json:"resize_keyboard,omitempty"`
	Placeholder  string         `json:"input_field_placeholder,omitempty"` // 1-64 characters
}

// Row appends a row of buttons and returns the menu (for chaining); an empty
// row is skipped, as in Keyboard.
func (m *Menu) Row(buttons ...MenuButton) *Menu {
	if len(buttons) > 0 {
		m.Keyboard = append(m.Keyboard, buttons)
	}
	return m
}

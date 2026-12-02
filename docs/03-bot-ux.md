# 03 - Bot UX flows and menu map

All texts live in i18n files (fa + en), overridable per install from the dashboard. Persian is RTL:
avoid mixing raw English inside RTL lines; use consistent numerals; test long-line wrapping.

## Principles
- One primary action per screen; max 2 taps to the common goals.
- Inline keyboards edit the same message (no chat spam). Always a Back and a Home button.
- A bottom menu (a reply keyboard that is not persistent: on a phone the customer minimizes it to see the whole chat, and the keyboard icon in the message box opens it again) holds the main actions: **Buy** and **Free trial** first, each on a
  row of its own, then Store (while the Mini App is on), the owner's own Digital accounts and BOBRES licenses side
  by side (each while it is on), then, two to a row in this order and each while it is on: Bulk purchase, My
  services, Wallet, Support, Tutorials, Invite friends (only when referrals are on; resellers get the Reseller panel
  instead), Language, Become a reseller (customers only, while the license includes resellers), Top users (while the
  referral program and the Top users board are on) and the Daily wheel; owners and admins also get Admin panel and
  Dashboard, support staff only Dashboard, on a last row. A tap does what the same inline button does. It comes with
  the welcome, after a language change and with `/menu`, and again ahead of the next answer whenever it changed
  (role, language, an edited label, a switch that adds or takes away one of those buttons). A tap is never taken as
  the answer to an open question (a bank reference, a service name), and the gates treat it as any message.
- `/start` (and a newcomer's language choice) answers with the welcome and the bottom menu only: no home screen
  comes under it, so a long welcome stays in view (the bottom menu has the same buttons). The home screen comes with
  `/menu`, the Home buttons and the answers that lead back to it (and after /start only when the bottom menu could not
  be sent).
- On the vendor's own store, `/affiliate` (and **Affiliate program** on the licenses screen, while the program is on) shows the customer's
  affiliate link `t.me/<bot>?start=aff_<code>` and what it earned; a start link `aff_<code>` records who brought a new customer
  ([18-hosted-and-affiliate-plans.md](18-hosted-and-affiliate-plans.md)).
- The commands `/new`, `/renew` and `/status` do what Buy, Renew and My services do, and `/codes` what Wallet > My codes does. They are in the
  bot's command menu with a Persian and an English description (`profile.cmd.new`, `profile.cmd.renew`, `profile.cmd.status`,
  `profile.cmd.codes`, edited like any text), and they pass every gate exactly as the buttons do (see "Commands" below).
- Buttons are colored by what they do, the same on every keyboard: green pays or confirms, blue opens a main
  action, red cancels or refuses (Telegram has these three colors). Link buttons too: the payment link is
  green, sharing an invite link and joining the channel are blue. Navigation, lists and links to read (terms,
  a transaction, the dashboard) keep the app's look.
- Every error tells what happened and what to do next. No raw exceptions.
- Language chosen on first /start, changeable in Settings.
- Rate limit per user; ignore duplicate taps (callback idempotency).

## Main menu (user)
Buy service and Free trial come first, each on a row of its own (the home screen and the bottom menu alike); the
rest follow in their order.
1. Buy service
2. Free trial (once per user, abuse-checked)
3. My services
4. Wallet (the account lines, balance, top up, history, apply a gift code, My codes)
5. Invite friends (referral link, earnings, a card to forward)
6. Support (tickets, FAQ)
7. Settings (language, notifications)
8. Top users (only while the referral program is on and the owner has not switched the board off)
9. Become a reseller (customers who are not resellers or staff, only while the license includes resellers)
10. Bulk purchase (a green button after Buy, Free trial and Store, for everyone, while the owner has not switched it
    off: setting `bulk.enabled`; the bottom menu has it too, since the welcome comes without the home screen)
(+ Reseller panel button when role = reseller; + Admin button when role = admin)

## Channel buttons

The owner's channels can be buttons of the menu: each on a row of its own right under Buy service and Free trial, on the home screen and in the
bottom menu alike, blue like the other main buttons (setting `bot.channel_cards`, dashboard **Settings > Channel buttons**, at most 6). A button has
its text by language (the customer's own, else English, else Persian, else any the owner wrote), the link of a **post** of the channel
(`https://t.me/<channel>/<number>`, or `https://t.me/c/<number>/<n>` for a private channel; in Telegram: open the post, Copy Link) and, for a
private channel, the channel's invite link (`https://t.me/+...`); a public channel's own link is taken from its post. The list is code in
`internal/channelcards`, which core checks when it is saved and the bot reads at every settings refresh; the links are read by `internal/tglink`.

A tap shows a **copy of that post**, the way the owner wrote it (the bot calls `copyMessage`, so the picture, the text and its formatting arrive, with
no "forwarded from" line), and one button under it, **📢 View channel**, that opens the channel. The copy comes as a new message: the screen the tap
came from stays. The post is read from the channel at the tap, so an edit in the channel shows at once. Telegram lets a bot copy only a post it can
read: **add the bot to every channel used here as an administrator** (a private channel's post can be copied no other way; for a public channel
Telegram may refuse a bot that is not in it). A channel with **Restrict saving content** switched on cannot have its posts copied at all: switch it off
for the channels used here. When the post cannot be copied (the bot cannot read the channel, the post was deleted) the customer still
gets the button's name in bold with View channel under it, never nothing, and staff also get a line telling them to add the bot and look at the post link
(`channels.copy_failed`, which points at the check below). A customer who blocked the bot is told nothing.

**Check the bot's access** (dashboard, a button on every row of Settings > Channel buttons): the bot asks Telegram, for the channel of the row's post,
whether the bot is one of its administrators and whether Restrict saving content is on, and the dashboard says what to fix in plain words (a post can
be copied only while the bot administers the channel and the restriction is off). It cannot tell whether the post number exists: only a tap can. It
is the settings page's channel check (`POST /api/v1/settings/channel-check`, the bot's `GET /internal/channel-check`) with one more answer,
`protected_content`, set only when the channel has the restriction on.

Callback data is `chc:<id>`, the id being eight hex digits made from the post's link, so it stays when the list is reordered; a menu sent before the
owner removed or changed a button answers "this menu is old" for it and shows the home screen. The bottom menu is rebuilt from the list, so every
customer gets the new menu at the next thing they do. The bot's admin menu leaves the list to the dashboard.

## What a delivered service brings

**One message.** A new service is delivered in one message (`delivery.one_message`, on by default; the bot's notifier, `internal/bot/notify`,
`sendCard`): the **QR code as a photo**, and under it, as its caption, the service's details (its short id, as My services shows it; the plan's name
when the event carries it, `plan_names` in `SubscriptionProvisionedEvent`; traffic; the expiry, or the days that run from the first connection; the
config name the buyer chose; a reseller's label), then the **direct config** (below) and the **subscription link**, each in a code span to tap and
copy, with the buttons My services and Open page (`sub.card`, `sub.card_plan`, `sub.card_config`). Telegram takes 1024 characters under a photo, so
a config that does not fit there follows as a message of its own (`sub.config_direct`). When even the details and the link do not fit, the QR code
is missing, or Telegram refuses the photo, the **classic layout** takes over, and it is what `delivery.one_message` switched off always gives: the
ready text with the link and the buttons, then the QR code, then the direct config, each a message of its own. The config is in the one message
only for a service that brings it (the rules below): a free test the owner left out, or a store with `delivery.bundle` off, gets the one message
without it. A **reseller** who buys a service gets the config too (earlier releases gave a reseller's service only the link).

What follows the one message, or the ready text and the QR code of the classic layout, helps a customer connect, in this order:
1. **A direct config**: one of the service's configs, in a code span to tap and copy, for apps that want a config and not a subscription link;
   in the one message it is under the details, and in the classic layout (or when it does not fit under the photo) it is a message of its own
   (`sub.config_direct`), the subscription link being in the message above it. It is the first config (as the panel lists them), or the one
   the owner picks with `delivery.config_match`: words (comma separated, any case, such as `turkey, 🇹🇷`) looked for in each config's name (the text after
   the `#` of its link; a vmess link's `ps`), and the first config whose name has one of them is sent; with none, or when none matches, the first.
   The names are what the panel shows: the inbound's remark and the client's name, so a word such as `turkey` finds the customer's **own** client on
   the `turkey-tcp-tls` inbound. A word that is a colon and digits (`:8101`) names a **port** instead: the first config whose link connects to that
   port (the host's port of a vless, trojan, ss or hysteria link, the `port` of a vmess payload) is the one. A share link has the inbound's port and
   no id, so an inbound the owner knows as "id 37, port 8101" is `:8101`. Left out when the service has no config, or when it is too long for one message.
2. **The tutorial video**: the owner's post (`delivery.video_post`, a `https://t.me/<channel>/<n>` link) copied into the chat, so the video plays there.
3. **A tutorial** (`delivery.tutorial`): the tutorial of the Tutorials section that the owner picked, sent as that section shows it: its text, and a
   button for each https link it has. One that is gone or switched off is left out.

It is for a service a customer **bought** and, while `delivery.bundle_trial` is on, for the **free test**; never for a renewal, a traffic package or a
service of a bulk purchase (its links come in the bulk's one message). A **reseller's** purchase gets the direct config, and not the video and the
tutorial, which teach a customer to connect (a reseller has customers of their own to teach). `delivery.bundle` (on by default) switches all of it
off; the video and the tutorial are sent only once the owner sets them (Settings > After a purchase). Every part is best effort: one that cannot be
sent is logged and left out, and the delivery is never retried because of it (it would send the link again). The event tells the bot whether the
service is a free test or a reseller's (`trial`, `reseller` in `SubscriptionProvisionedEvent`).

## An update that gets no answer

A tap that shows nothing used to leave nothing behind: the handler returned, the log was silent and the customer was left
looking at the chat. `Handle` (`internal/bot/handler/trace.go`) now keeps a **trail** for every update in a private chat: a
few words for each step (the role, the route, the action, what was asked of core and what core sent) and a note for each call
to Telegram that the update makes, with the message number or Telegram's error. The Telegram client the handler serves with
counts what reaches the user's chat (`tracedTelegram`; the context of the update carries the trail, so the notifier's and
the timers' calls are not counted). Then:

- A **tap on the bottom menu or a command** that ends with nothing sent to the user is a Warn line
  (`update ended without an answer`, with `action`, `update`, `user`, `ms`, `sent` and the `trail`) and gets an answer: *"I
  could not answer that. Please try again, or open the main menu. (ref N)"* (`error.no_answer`), N being the update's id; a
  staff member (owner, admin, support) also reads the trail in it. Every item of the menu and every command is tested to
  answer, so a line like this is a bug to be found, not a normal thing.
- An update that has not ended after **10 seconds** (`slowAfter`) is a Warn line, `update is slow`, with the trail so far,
  which ends at the step it is in; a staff member gets it in their chat (`trace.slow`). An update that waited more than
  5 seconds for a worker is `update waited for a worker`: the dispatcher stamps `Update.Received`, and the updates of one
  user go to one worker, in order, so one stuck update holds the others of that worker.
- A user over the **rate limit** (`limits.bot_per_10s`) is dropped as before, and now said: a Warn line once a minute for each
  user, and a tap or a command is answered with `error.rate` once every 10 seconds (any other message is still not
  answered). An update Telegram delivers again is `update skipped` at Info.
- Every other update is one line: **Info** for a tap or a command, **Debug** for a button, a text or a photo (`update served`
  with `action`, `ms`, `sent` and the trail).

The Warn lines are kept by the System page's log tab, so the owner can read them in the dashboard. The runbook
[A button gets no answer](runbooks/bot-button-no-answer.md) shows how to read a trail. A test that puts its own Telegram
client in place of the handler's (`h.tg = spy`) gets no told silence, as nothing could be counted.

## Key flows
**Buy:** plan list -> plan detail (price, GB, days) -> discount code (optional) -> payment method
(wallet / card / Zarinpal / Stars / crypto) -> confirm -> pay -> delivery message (subscription link, QR, connect guide per platform).
**Find a service by its link** (My services, **🔎 Find by link**: `fl`, `fr:<nonce>`; not for resellers, whose list is their customers' services with its own search):
for a customer who does not see a service in their list (it was made for them, or under another account). They send the subscription link (or
the address of its page, or the end of one); core looks it up by the subscription id or page token (`FindServiceByLink`: 8 to 64 of letters,
digits, `.` `_` `-`; a deleted service is not found). A service of their own opens the usual screen. Another person's shows **only what the link already
shows**: status, expiry, traffic and usage (no owner, e-mail, name or note) with **Renew** (and the page button); Renew lists the regular plans,
and the order is the **holder's own** (their wallet or gateway, their discount codes) for that service: core accepts a renewal (never a traffic
top-up) of a service that is not the buyer's only with the link's secret (`CreateOrder.link_secret`, kept in the saved checkout, never in a
button), compared in constant time, and checks it again at the quote and at the order. Back from the plans returns to the search.
**Reward codes:** the owner marks a plan in the dashboard (the plan's **Reward code after a purchase**: a percent from 1 to 90, or a fixed amount
in the plan's currency, the days it lasts (default 10, up to 365) and a text in Persian and English for the buyer). A paid purchase or renewal of it
by a customer (not a reseller, not a free order, not a traffic package, not one service of a bulk purchase) makes a discount code for the buyer's
next purchase of **any plan**: `THX-` and eight characters, bound to the buyer (for anyone else it is "not valid"), one use, the days the plan says.
An amount code takes that amount off, never more than the price (the rest is lost) and only on a plan in its currency. The bot sends it in its own
message (`reward.code`: the code, the percent or the amount, the days and the date, the owner's text, "only for you, once") with a Buy button; the
buyer enters it at the payment menu's **Discount code** as any code. Each purchase brings a new code. A code staff made is unchanged (the
dashboard's Discounts list shows reward codes too). A free plan (the trial) takes no code. The message has a **My codes** button beside Buy, so the
code can be found again (below).
**My codes** (built 2026-10-28; `cds`, `cds:<page>`): the **🎟 My codes** button on the Wallet screen (beside Apply gift code, whether or not gift
codes are on) and the `/codes` command list the customer's own codes, **newest first, five to a page** with Previous and Next (a page past the end
shows the last one). Which codes are the customer's is core's decision (`ListMyCodes`, which answers for the customer the bot names and nobody
else); the bot holds no rule and never logs a code. Two kinds are listed, because only they can be attributed to a customer:
- **A reward code** (the discount code a purchase gave them, bound to them by `discount_codes.user_id`): the whole code in a code span that a
  tap copies, what it takes off (a percent, or an amount, "off any plan"; a code made before reward codes were for any plan says "off <plan> only"),
  its **state** (not used yet, used, expired, switched off), when it ends ("valid until"), was used or ended, and where it came from ("Reward
  for buying <plan>" with the day, or "Reward code" when the purchase is gone). The mark before the code says the state: green (not used
  yet), a tick (used), an hourglass (expired), a stop sign (switched off). Used wins over expired (a code spent in time stays used), expired
  over switched off. Staff switch a reward code off in the Discounts list.
- **A gift code the customer applied** (a row of `gift_code_redemptions` of theirs): listed as **used by you**, with the last characters of the code,
  what it added to the wallet and the day. A gift code has no owner (staff make it and hand it out) and core never keeps one whole (a keyed hash and
  its last four characters), so an unapplied gift code is in no one's list, and the code itself can not be shown again: it is only its tail.
Nobody else's code appears, and neither does a code staff made for everyone (a discount code with no user) or any code whose owner can not be
told. A customer with no codes is told how they come. A **Buy** button and a hint (enter the code on the payment screen) show only while a
listed reward code is still unused. A reseller sees the same list (they can apply gift codes; a reward code is not made for a reseller, and a
reseller pays tier prices and uses no discount code, so one earned before they became a reseller waits). On a core older than the bot the button
says it is not available yet.
**Cashback (2026-10-28).** The owner can give a share of what an order cost back to the buyer's wallet (Settings, Cashback; off until switched on):
`cashback.enabled`, `cashback.percent` (0.01 to 20, up to two decimals, for example 2.5), `cashback.max_per_order` (Toman, empty or 0: no maximum),
`cashback.min_order` (Toman, empty or 0: any order that costs something) and `cashback.renewals` (on by default: renewals and traffic packages earn
too). When an order that earns it has been **paid and delivered**, core credits `floor(price x percent / 100)` (the price after any discount, in whole
Toman, cut to the maximum) to the wallet in the same transaction that marks the order delivered: a ledger entry of kind `cashback`, key
`cashback:<order id>`, once however often the delivery is retried, and a row in `core.cashback_credits` that records how it was worked out. The
customer gets a message right after the service's own (`wallet.credited_cashback`: "You earned X cashback on your purchase", with the balance); the
services of a **bulk purchase** are not told one by one: the bulk's one message ends with the sum (`bulk.cashback`). **Earns:** a purchase, renewal or
traffic package of a customer, in Toman, that cost more than nothing and at least the minimum. **Earns nothing:** a reseller (they buy at tier prices and
have monthly targets instead), a free trial, an order a code made free, an order priced in USDT, a banned customer, the licenses and digital accounts the
owner's own store sells. An order paid from money that came as cashback earns again (a wallet does not remember where its money came from). **A refund
takes the cashback back** in the same transaction as the refund (`cashback_reversal`, key `cashback_reversal:<order id>`), from the wallet the refund has
just filled, never below zero: if the wallet cannot cover it (the customer owes), what could not be taken is written to the audit log
(`order.cashback_reversal`, with `credited`, `taken` and `shortfall`). The refund message then says the cashback was taken back, with the balance after
both (`wallet.credited_refund_cashback`). The wallet history names the movements ("Cashback", "Cashback taken back"). The Mini App shows the terms and
the total earned on the Wallet tab and "You earned X cashback" on the result of a purchase; the dashboard shows it on the order's page and in the
reports ([14-reports.md](14-reports.md)).
<a id="daily-wheel"></a>
**Daily wheel (2026-10-28).** One free spin a day for customers who have made paid orders, for a chance at wallet credit. It is **off** until the owner switches
it on and gives it prizes and a daily budget (Settings, Daily wheel): `wheel.enabled`, `wheel.prizes` (up to 12 rows of `{amount, weight}`; Toman and a
weight, the share of the chances; no amount twice), `wheel.no_prize_weight` (the weight of the segment that pays nothing: the chance of no prize is this
out of the sum of every weight; 0 means every spin wins), `wheel.daily_budget` (Toman a store-local day; empty or 0 closes the wheel) and `wheel.min_orders`
(paid orders needed, at least 1; default 1). The home screen and the bottom menu have a **Daily wheel** button (`wh`) only while it is on, and only for
customers: not for staff, resellers or banned customers (core refuses them anyway). The screen shows the prizes with their chances and a **Spin the wheel**
button (`wh:spin`); a customer short of paid orders is told how many it takes. The rules, all in core:
- **One spin per customer per store-local day** (the zone of the reports). The row `(user, day)` of `core.wheel_spins` is unique and a prize is the ledger
  entry `wheel_prize` with the key `wheel:<user id>:<yyyy-mm-dd>`, written in the same transaction as the spin. A second request the same day (a double tap,
  a retry, the bot and the Mini App at once) is answered with the first spin and draws nothing.
- **The draw is core's**: `crypto/rand` over the weights, never the client's. The Mini App's animation only plays the result it was given.
- **The daily budget** is what the day's spins already paid, read under a lock on the day, so spins are decided one at a time and the budget cannot be
  overspent by two at once. When what is left cannot cover the smallest prize, or the prize that came up, nothing is paid, **the spin is not used** and the
  customer is told to come back tomorrow.
- **Who may spin:** active customers with at least `wheel.min_orders` paid orders (an order that cost something after any discount, was paid and not
  refunded). A banned customer cannot, even when banned between the tap and the draw; a prize already won stays.
- A customer sees one short message: "You won X! ... Balance: Y" or "No prize this time"; no second notification is sent (`wallet.credited` with reason
  `wheel_prize` is silent). The wallet history names it ("Wheel of fortune prize"). The dashboard has a small report under the card
  (`GET /api/v1/wheel/report`, `reports.read`): today against the budget and each day of the last month that had a spin.
**Plan groups:** staff may put plans in named groups with a text for each (dashboard, Plans). In a store that has at least one
group with a plan on sale, Buy first shows the groups (`pg:<group id>`, one button each, `plans.group_button`) and an **Other plans**
button (`pg:-`) for the plans with no group; a group's screen shows its name and its text (in the customer's language, else any the
group has; the text is escaped, never HTML) and then its plans in the store's layout. Picking a plan opens the usual payment menu,
whose Back returns to that group. A group with nothing on sale is not listed, a stale button shows the group list again, and a
store with no group lists its plans exactly as before. Only Buy is grouped: Renew, Add traffic, a reseller's Buy for a customer
and the Bulk purchase list the plans flat. A free trial and a traffic package are never in a group.
**The plan list (built 2026-10-20):** Buy, a reseller's Buy for a customer, the Renew and Add traffic pickers and the
Bulk purchase's plan step all draw their plans with one helper, in the layout the owner chose (setting `bot.plan_layout`:
Settings, "Plans and bulk purchase" in the dashboard and in the bot's admin menu; `table` until it is set):
- **table**: a header row (`plans.head_name`, `plans.head_price`: "Plan | Price", two buttons that do nothing when
  tapped), then each plan as ONE ROW OF TWO BUTTONS, its name and its price, that both open that plan (the same callback
  data as ever), in the plan order, with the price this customer pays (a reseller's tier price), then Back and Home. In
  a right-to-left chat Telegram puts the first button of a row on the right, so in Persian the name is on the right and
  the price on the left. The buttons have no color (as the plan buttons never had). A name longer than 24 characters is cut
  with an ellipsis (never inside a vowel sign, a half-space or a joined emoji, and never ending in a space); the price is
  never cut.
- **list**: one button per plan, "name · price" (`plan.button`), as before the table existed.
Telegram's limits are kept (at most 100 buttons in a keyboard, 8 in a row, 64 bytes of callback data): a table of more
than 46 plans (2 + 2 x 46 = 94 buttons, which leaves room for Back, Home and a pager) is drawn as a list, and a list shows
at most the first 94 plans. Both the header texts and the order of the plans are the same for every customer.
**Bulk purchase (built 2026-10-20):** a customer, a reseller or staff member buys N services of one plan at once and
pays for all of them from the wallet. Plan (in the store's layout; only plans that cost something: a free plan is not
sold in bulk) -> how many (quick buttons 2, 3, 5 and 10, only those the limit allows, or **Another number**: a number
typed in any digits, from 2 to `bulk.max_quantity`; one that will not do is explained and asked for again, and Cancel
closes the question) -> the total: the services, the price of each, the total, the wallet beside it, and optionally **Name
the services** (one name, at most 62 characters for a bulk of up to 9 services, 61 up to 99 and 60 for 100: the services are
named "<name> 1" to "<name> N", as a reseller's names are; **No name** takes it off) -> **Pay** (green) -> "Paid X for N
services. They are being prepared: you will get all the links in one message." with My services and Home.
- **Price.** The price of each service is what a single purchase of the plan costs this customer (the store price; a
  reseller's tier price, fixed or by the tier's discount), times N. The total shown is core's (`QuoteBulkOrder`), and Pay
  carries it: when the price changed between the screen and the tap, nothing is charged, the customer is told "The price
  changed" and sees the new total. **A discount code is not used in a bulk purchase**: a code can be used once per customer,
  so it could only cut the price of one service out of N; to use one, buy that service on its own. Discounts a
  reseller's tier gives are in the price of every service.
- **Only the wallet pays** (decided 2026-10-20). A gateway or a manual payment is made for one order of a fixed amount: the
  payments service, its intents, its review and its refunds are built around that, and paying N orders with one payment
  would need a second order model. So a bulk is paid from the wallet, and a wallet that falls short is told what is missing
  and offered a top-up of exactly that amount (any method the store offers, then buy), as the single purchase does. A
  reseller buys on credit down to their limit: past it there is no Pay and no top-up, only "Not enough credit" and the way
  out (settle with the store).
- **All or nothing, once.** Core makes the N orders and takes the N payments in ONE database transaction: all of it, or
  nothing is written (no partial debit, no order without its payment, no payment without its order, no announcement
  without the purchase). The N orders are ordinary ones (each with its own ledger entry `purchase:<order id>`, refunded,
  retried, counted in the reports and paying a commission as any order does), tied together by a row that holds the
  request key: the nonce of the screen's Pay button, so a double tap, four taps at once or a retry after an answer that
  never came is ONE purchase and one debit. A key reused for another purchase is refused.
- **Limits.** `bulk.max_quantity` (default 20, 2 to 100) is the most in one purchase and `bulk.enabled` the switch; core
  enforces both (a stale button or a crafted call is refused), not only the bot. The bot has no limit of purchases per
  customer per day (only the taps and messages per 10 seconds, `limits.bot_per_10s`), so none is applied to a bulk.
  Maintenance mode, the required channel and a ban stop a bulk purchase as they stop any other (the buttons and the typed
  number are held by the gates; core refuses a banned buyer).
- **The license.** The places among the active services (`max_active_services`) are counted for ALL N at once under the
  lock that makes purchases take turns: three at twenty-three of twenty-five are refused whole, two are not. The customer
  is told what any new purchase refused for the limit says ("New purchases are temporarily unavailable. Please contact
  support.", never a word about licensing); the quote refuses early, before the customer is shown a total they cannot pay,
  and the staff alert "A new purchase was refused" counts it. A reseller's purchase also needs the resellers feature.
- **Delivery.** The provisioning worker picks the N orders up like any others. When every service is delivered, or has
  failed three times and is retried in the background, core announces the bulk once (`order.bulk_ready.v1`) and the bot sends
  ONE message with every link (each service named, its link in a code span to copy) and a My services button; the
  services are not announced one by one. A message that would be longer than Telegram allows (about 35 services) is a few
  messages, the first with the header and the others starting "…continued", and a **text file of all the links** (name,
  a tab, the link, one a line) follows. A service that is not delivered by then is listed as "Being prepared" under its number, the
  message says how many are, and each of those is sent on its own, as any service, when it is ready. The staff get the usual
  "Provisioning failed" alert for each failed service (the order id names it) and the customer no "taking longer" note per
  service; if none is ready the message says so ("Your N services are not ready yet"). Nothing paid for is lost: a
  service the panel cannot make stays a paid order the worker retries with growing waits, and staff can retry or refund it
  from the dashboard as any order, or from the bot's **Undelivered orders**.
- **Staff and records.** The staff alert for a sale (`notify.sales`) is one message per bulk, for the whole quantity ("New
  bulk sale: @name bought 3 × Plan for 450,000 Toman"). The audit log has one `order.bulk` entry per bulk (the buyer as the
  actor, source bot, with the plan, the quantity, the price of each and the total); the orders, the ledger and every report
  count N orders and N payments. The referral reward of an invited customer is paid on the first paid purchase, which is the
  bulk's first order (as it is for any customer's first order); a reseller's commission on a customer who joined through
  their link is paid on every order, so N times.
- **Not in the Mini App** (the app buys one service at a time).
**Automatic USDT (Phase 6a):** the payment screen shows the exact amount to send (copyable, Latin digits), the store's
TRON address, the deadline (45 minutes) and a Check button. The payment settles by itself once the transfer is seen on
the chain. A different amount is an unmatched deposit: staff are told and credit it by hand.
**Renew / add traffic:** My services -> service -> Renew | Add traffic -> pay -> updated expiry shown.

**How a renewal works (2026-10-23).** A renewal bought with a plan **adds the plan's traffic to the service's current quota and starts the plan's days again from now**: the days that were left are dropped, so a service never lasts longer than one plan period after its last renewal (a 30-day plan: 30 days from the day of the renewal, whatever was left). The customer is told this **before** choosing the plan (the Renew picker, also when the service was found by its link) and again at the checkout (`renew.pick`, `find.renew_pick` and `renew.detail` in the bot, `renew.note` in the Mini App). A traffic package adds traffic only and leaves the time alone. A staff member's "add N days" in the dashboard is another thing and still adds the days to the time left. A service with no expiry or no traffic limit keeps it that way.

**One wallet, in Toman (2026-10-23).** A customer has one wallet, in Toman. It is shown with its equivalent in USDT at the live price and the live
USDT rate (`wallet.usdt_line`; also in the Mini App's Wallet tab). **Top up** takes Toman by any method, or **💲 Top up in USDT** (a whole number of
USDT, paid by automatic TRC20 or by hand): the money is credited as Toman at the live price (without the owner's margin, rounded down) as two
`wallet_convert` ledger entries, and the customer is told how much and at which rate (`wallet.credited_converted`). What is priced in USDT (the
licenses) is charged in Toman at the store's rate (with the margin, rounded up). Money that still sits in a USDT wallet (an old balance, a USDT gift
code, a top-up made while no rate was known) is converted by core's sweeper every 15 seconds as soon as a rate is known, once however many run.

**Plans priced in USDT (2026-10-28).** A plan priced in USDT is paid from the same Toman wallet, or directly by crypto (automatic TRC20, or by hand), which is unchanged. The payment menu says about what the wallet would be charged (`plan.usdt_hint`, from the rate the bot knows); the **wallet button** makes the order and asks core for a **quote** (`QuoteWalletPayment`): the plan's price in USDT, the rate (`1 USDT = N Toman`: the live price plus the owner's margin, or the owner's own rate, the very rate and rounding a license is charged by, rounded up to a whole Toman), the Toman that will be taken, the wallet and how long the price holds (`quote.screen`). **Confirm** (`pq:<nonce>`; the nonce keeps the order and the quote's token in the saved checkout) pays: core charges **exactly the quote** whatever the rate did meanwhile, if it is at most **2 minutes** old (`domain.WalletQuoteTTL`); a later tap is refused ("the price quote expired"), nothing moves, and the customer is shown a new quote with "The price was updated" and confirms again. The quote is a token signed with core's master key (order, customer, USDT price, rate, Toman, expiry), so core keeps nothing between the two calls and a quote cannot be made up or used for another order or customer. A wallet that is short (a reseller's credit counts) is told how much is missing, with a top-up and the other ways; with **no USDT rate** (live off or stale, none typed) nothing is quoted ("The USDT price is not available right now") and crypto remains. A double tap, or two devices, charge once: the order's row is locked, the second finds it paid, and the ledger key is `purchase:<order id>`. In one transaction the order becomes the Toman charge and keeps the USDT price and the rate (`orders.list_amount`, `list_currency`, `rate`, migration core 00041); a refund goes back to the wallet in Toman as charged; the reports count the Toman, and `orders.csv` keeps the list price and the rate. Not for a bulk purchase (it still takes the wallet of the plan's own currency).

**Top up wallet:** amount presets + custom -> method -> pay -> balance updated message.
**Gift code:** Wallet -> Apply gift code (the button is absent while the owner has the setting `gift_codes.enabled` off) -> the
customer sends the code (any way it is written: small or capital letters, Persian digits, spaces or dashes; Cancel is under
the question) -> the amount credited and the new balance, with Wallet and Home buttons. A wrong code (unknown, switched off,
expired or not a code: one message for all) leaves the question open; five wrong ones in an hour close entering codes for an
hour ("try again in N minutes"). A code used up, or one the customer already used as often as allowed, says so. Core holds
every rule and counts; the bot keeps no copy of a code and never logs it. The join-channel, maintenance and ban gates apply as
everywhere; resellers may redeem. The message is the request's idempotency key, so a repeated update credits once.
**Manual payment:** show card / Zarinpal link / address + amount + unique reference -> user sends a screenshot of the payment (photo or image file; card transfers also need the bank reference number unless the owner turned that off, **Settings > Payments > Ask for the bank tracking number** (`payments.manual_card.ask_reference`, on by default): off, the screenshot alone is the proof in the bot and in the Mini App, a number written in the caption is still kept, the payment screen stops asking for it and the review card says "Screenshot attached" (the Zarinpal link keeps asking; crypto may send the TXID instead) -> every owner gets an alert whose Review button opens that payment (a staff member's card: the receipt and approve/reject) -> result to user.
**A receipt sent late** (`internal/bot/handler/latereceipt.go`): the step that waits for the receipt lasts 30 minutes (a pending step's life), and a bank transfer often takes longer, or the customer taps something else meanwhile. A picture that comes when no step waits for it is not dropped: the bot lists the customer's own manual payments that still wait for their proof (core `ListMyPendingPayments`, the Mini App's list: newest first, at most 5, only methods the store still takes and orders still unpaid), one button each, "👛 Top-up · 100,000 Toman · 1A2B3C4D" or "🛒 Purchase · ..." with the reference the payment screen showed (`rcp:<payment id>`). A tap sends the picture as that payment's receipt, exactly as the step would have (the caption is the bank reference; without one it is asked for; a crypto screenshot needs none). Another picture, or a typed reference, before the tap replaces the kept one. With no payment waiting, the answer says how to pay by card, with ➕ Top up and Support buttons. A button for a payment that no longer waits says so and sends nothing. Maintenance and the required channel let it through as the proof of a payment under way; with nothing waiting they answer as they do for anything else.
**Trial:** one tap -> service created (small quota/time) -> delivery message.
**Service detail:** status, expiry, used/total (progress bar), online?, subscription link, QR, reset link, renew. An "Open page" button (a URL button, `?l=<language>`) opens the branded page `/sub/<token>` while core has a public URL and the page is on ([15-subscription-page.md](15-subscription-page.md)).
**Mini App store:** the same purchase, renewal, top-up and services list in a web app inside Telegram, on by default (setting `miniapp.enabled`) and opened from a Store button on the home screen, a Store item in the bottom menu (after Buy and Free trial) (it answers with the button that opens the app) and Telegram's menu button; they appear only when the store has a public HTTPS address. It pays by the wallet, Zarinpal, IDPay, NextPay, Telegram Stars or automatic USDT, takes card-to-card, manual USDT and Zarinpal-link payments with a receipt image (sent to the customer's chat with the bot, then reviewed as in the bot), and has the free trial, invites and support ([17-mini-app.md](17-mini-app.md)).
**Support:** new ticket (category, text, optional photo) -> status list -> reply thread -> close.
Built (2026-10-10): one open conversation per customer, numbered; text, photos and PDFs; staff replies arrive in the
chat with [Reply] and [Close]; a Telegram reply to them continues the ticket; past tickets can be read.
A ticket has a category: the customer picks Payment, Service or Other, and a reseller application (below) is filed under
its own, **Reseller**; the topics a customer picks from never include it.
**Help content (FAQ and Tutorials):** the owner writes both in the dashboard (Branding, "Help content" tab; [04-dashboard.md](04-dashboard.md)) in Persian and English; core stores them (`core.help_entries`) and the bot reads the enabled ones with `ListHelpEntries` / `GetHelpEntry`. A customer reads an entry in their own language, and in the other one where that translation is missing (an entry needs a title and a text together in a language to count as written in it).
- **FAQ** is the first button of the Support screen ("❓ FAQ"), and stays next to "ticket history" while a ticket is open. While the whole FAQ has at most 12 enabled questions and their questions and answers take at most 3000 characters (`helpcontent.FitsOneMessage`) it opens as ONE numbered message with every answer; past either limit it is a numbered list of the questions (10 to a page, the numbers are buttons, "Page 2 of 3" and previous/next), each opening its answer with a way back to that page. Every FAQ screen ends with the "Send a message to support" button, so the ticket flow is one tap away.
- **Tutorials** ("💡 Tutorials"): a home-screen button and a bottom-menu item; a list of buttons (8 to a page), each opening the tutorial's text with its https URL buttons (an app's download link) and a way back.
- Both buttons exist only while there is something enabled to show (core says so in `Settings.help_faq` / `help_tutorials`, which the bot refreshes with the other settings). Both go through every gate (join channel, maintenance, ban, language); the bottom menu item and the home button are kept in step by a test. A tap on an entry that was switched off or deleted meanwhile answers "this menu is old". Texts are the owner's, checked like the bot's own texts (Telegram's HTML subset, https links only, length limits) and the bot clips a pathologically long row written by hand.
- A new install is offered a generic FAQ (IP, renewals, devices, usage, what to do when it does not connect, refunds, with no guarantees promised) and tutorials (the subscription link; downloads for v2rayNG, Hiddify, Streisand, V2Box and HAPP, matching the subscription page) once, in Persian and English, for the owner to edit or delete. Deleting them does not bring them back.
**Referral:** personal link, count, reward rules, balance credited on first paid order of the referred.
Built (2026-10-20): besides its screen, **Invite friends** sends the customer a **card to forward**: a message of its own,
with no buttons, holding the store's promo text (`ref.promo`: "get safe, fast services without interruption through the
`{brand}` bot", edited like any text) that ends in the customer's own invite link as a text link (the label is
`ref.promo_link`), and then a line that says to forward the message above to their friends (`ref.promo_hint`). A friend
who joins through the link is the customer's invite. The Share button stays. Each time the screen is opened the card
comes again. A reseller's **My link** screen sends the same card with their link, whatever the store's referral reward.

**Top users** (built 2026-10-20): the board of the customers who invited the most people, from the **Top users**
button (home screen and bottom menu), shown only while `referral.reward_percent` is above 0 and the owner's switch
`growth.leaderboard.enabled` (Settings, Growth; on by default) is on. Five places to a page: the rank, 👤, the name
and the Telegram id **masked by core** (the first and last three characters of the username with `***` between,
`***` for no username or a short one; the id the same way: `7102607089` is `710***089`), and how many users joined
through that customer's link; a name or an id is never sent whole. A name shorter than nine characters shows fewer
characters at each end, so that at least three always stay hidden (four or fewer: none). Under the places: the
viewer's own count on a button (`Your invites: 3`, which opens their Invite friends screen) and **Others**, which pages
on (ranks 6 to 10, 11 to 15, up to rank 50); the viewer's own place is marked when it is on the page. Who is ranked:
active customers only, never staff, resellers (their invites are their commission link) or banned users, however many
they invited; the count is the one of the Invite friends screen (every user who joined through the link); a tie goes
to whoever joined the bot first; a customer who invited nobody is not ranked. The board is one query for all
customers, kept for 30 seconds in core, and took 50 to 125 ms over 100,000 users, a third of them invited by one of
about 2,000 inviters, on a busy laptop (`BOBRES_SCALE_TEST=1 go test ./internal/core/store -run TopInvitersAtScale -v`
seeds them and prints the timings and the plan); the viewer's own count is always read fresh. With the switch off (or the program off) the button is gone from both menus, and a tap on an old
button answers "not available" and shows the home screen. Not built: a board in the Mini App.

**Account lines** (built 2026-10-20): the **Wallet** screen starts with the customer's account, above the balance and
the buttons: their numeric Telegram id (Latin digits, tap to copy), how many services they have (the deleted ones do
not count) and the day they joined the bot (Jalali for Persian, Gregorian for English, in the store's time zone). A
figure core cannot give shows a dash and costs the customer nothing else.

**Commands** (built 2026-10-20): `/new` opens the buy flow (the Buy button), `/renew` the services that can be renewed,
each a button that opens its plans to renew with (a reseller: their services list, where a service has Renew), `/status`
My services, `/codes` My codes. A command goes through `dispatch` as the button does, so it has the same role checks, and `Handle` runs
the gates in front of it as for any update: maintenance and the required channel answer it (staff pass), and so does
a language not chosen yet (the picker first). A command is never the answer to an open question: it closes it, as a
tap on the bottom menu does (a ticket message, a discount code, a bank reference, an application), and a command a gate
holds back leaves a payment under way untouched, so its receipt can still be sent. They also work as `/new@BotName`.

**Reseller application** (built 2026-10-20): the **Become a reseller** button (customers who are not resellers or staff,
and not banned, only while the license in effect includes resellers; core tells the bot with every settings refresh,
and a customer is never told about licensing) asks for **one text message**: the request and what is worth knowing
about the applicant, then to wait for an admin. The message is filed as a support ticket in the **reseller** category
through the usual ticket call, and the customer is told its number. Staff get the usual new-ticket alert (the
`notify.new_ticket` switch, the same recipients) in the words of an application ("New reseller application #12 from
@name") with the applicant (@username, else the Telegram id) and an **Open in dashboard** button that opens the
ticket; they answer in the dashboard and the answer reaches the customer in the bot, who can write back. One open
application per customer, and one open conversation with support at a time: a customer who has another open ticket is
told to close it or wait, and one whose application is open is told it is waiting (with a Support button that shows
it). A closed application can be made again. Turning the applicant into a reseller stays the dashboard's Resellers
page. The dashboard's inbox lists the category ("Reseller application") and filters by it, the ticket page and the
Mini App name it too. Core refuses an application from a reseller, staff, a banned customer or while resellers are not
in the license (the bot says only that it is not available), and counts it as a support message for
`limits.tickets_per_day`.

**Config names** (built 2026-11-02; `cn:c:<nonce>`, `cn:a:<nonce>`, `cn:r:<service id>`): instead of the automatic name of a new
service's config (`u<telegram id>-<random>`, a reseller's `<prefix>-u<id>-<random>`), the buyer may choose it, and rename a service they
have. Two settings, **off by default**: `config_names.customers` and `config_names.resellers` (dashboard **Settings > Config names**, and
`/set` in the bot). While the one of their role is on:
- **Buying a new service** (Buy, and a reseller's **Buy for a customer** after the customer's label): the payment menu says *🔤 Config name:
  automatic* and has **✏️ Choose a config name**. The bot asks for the name with the rules (4 to 20 characters, English letters `a`–`z` and
  digits `0`–`9` only, at least one letter and one digit, e.g. `sobhan1234`) and an **Automatic name** button; core checks it
  (`CheckConfigName`): the rules (trimmed and lowercased; Persian and Arabic digits count as 0–9; no name starting with `u` and a digit, the
  shape of the automatic ones), and that it is free in BOBRES and on every enabled panel. A refusal is explained in the buyer's language
  (`cfg.bad.<reason>`: length, chars, mix, automatic, taken, unchecked "could not check, try again") and the question stays open: they type
  again or tap Automatic name. A name core takes goes back on the menu (*Config name: `sob-ali1234`*, the reseller's prefix in front) with
  **Another name** and **Automatic name**; the saved checkout carries it (`cn`, and the full name `cnf`) and the order sends it
  (`CreateOrder.client_name`). An order refused for the name (taken since the check) says why and shows the menu again with the automatic
  name. Renewals, traffic packages and bulk purchases never ask. The delivery message adds *🔤 Config name: …*; when a panel had a client of
  that name by the time the service was made, the service gets the automatic name and the message says so (`cfg.delivered_taken`), never a
  failed delivery.
- **My services** (a customer's, and a reseller's customers' services, which are the same screen): the service shows its config name, and
  **🔤 Change config name** while core says it can be renamed (`Subscription.renamable`: delivered, and on a server that keeps the link: 3x-ui
  or Hiddify, not Marzban or S-UI). The bot shows the current name, says the link stays the same, and asks for the new one with the same rules;
  core renames it on the panel (`RenameService`, audited `subscription.rename`) and the bot confirms (`cfg.renamed`) and shows the service. A
  name refused is explained and asked again; a service that cannot be renamed any more (names switched off, or not renamable) says so and
  returns to the service.
With the setting off nothing shows: no line, no button, and an old menu's button falls back to the automatic name.

**Days from the first connection** (built 2026-11-09): a bought service's days (a 30-day plan's 30) can start when its config
first connects instead of when it is made, so a customer who buys today and sets the app up next week loses nothing, and a
reseller can hand a config out later. Two settings, **off by default**: `first_use.customers` (a customer's purchases) and
`first_use.resellers` (a reseller's, one at a time or in bulk), in the dashboard's **Settings > Days from the first
connection** and with `/set` in the bot. While the one of the buyer's role is on:
- The service is made on the panel with a delayed start (`CreateClient.start_on_first_use`): 3x-ui gets a negative expiry, Marzban
  an on-hold user, S-UI a delayed start and Hiddify a package without a start date. The panel sets the end at the first
  connection. Until then the service is **active with no end date** and waits as long as it takes: it cannot expire and gets no
  reminder about its end (traffic reminders still apply). Core holds the days (`subscriptions.first_use_days`), and the usage sync
  takes the end the panel set once the config connected (a waiting service is read every 2 minutes, a running one every 10); from then on the service runs like any other.
- The bot, the Mini App, the dashboard and the service's page show *30 days, from the first connection* where the end date goes,
  and the delivery message says the days start at the first connection.
- **Renewing** a service still waiting adds the plan's days to the wait (30 + 30 = 60 days from the first connection); a traffic
  package keeps the wait, and so do days staff add from the dashboard (they are added to it). A config made again after it was
  deleted on the panel (*Make the client again*) is made waiting again.
- The **free trial starts at once**, as before, and so does anything that is not a purchase of a new service. Services made
  before the switch was turned on keep their dates; turning it off again changes no service.
- An operator who gives a running service a delayed start in a panel by hand does not change it in BOBRES: core keeps its own date
  for a service that is not waiting.

## Admin in bot (every task is a button; the dashboard stays the full tool)
`/admin` is the front door for owners and admins (it says when maintenance mode is on). Nobody has to remember a
command: the old ones still work, and each usage text ends with "open /admin and use the buttons".

**Menu:** payments to review (count) | today and find a user | plans and discounts | notifications and broadcast |
settings and servers | undelivered orders (N) and not on the panel (N), each while there are any | owner only: payment
methods and staff | dashboard link | home.
- **Payments to review:** a list, oldest first, eight to a page: each payment is a button (who paid, how much, when; a
  warning sign when the bank reference was seen before) that opens its card with the receipt or TXID and Approve / Reject.
  The card of a **wallet top-up** paid by card or the Zarinpal link has a third button, **Approve another amount** (`adm:oa:<payment id>`),
  for a customer who paid a different sum than the one chosen: the reviewer types the amount received (Toman, digits), the bot shows
  "Add X to the wallet of Y? They chose Z" with a confirm button (`adm:oc:`, nothing moves before it), and the wallet gets exactly that amount;
  a reseller's debt goes down by it. Core checks the payment is a top-up (no order, so a plan keeps its price) still waiting for review, and the
  audit log keeps both amounts (`amount_chosen`, `amount_credited`). `ReviewManualPaymentRequest.amount` carries it (core and payments).
  Every owner and admin sees the same list and the same alerts; a payment one of them decides leaves everyone's list, and
  an alert tapped later says who decided it and when ("Already approved by @name"). A payment is settled once, whoever
  taps first (core's review is atomic). The dashboard's receipt queue is the same queue.
- **Today:** orders, revenue and refunds per currency for today and the last 7 days, new users, the servers' health.
- **Plans:** list, one plan's card (price, volume, days, devices, on or off, edit each field, archive), add, the trial
  (set or switch off) and the top-up packs (add, switch off).
- **Discounts:** list, add, switch off.
- **Settings:** groups, then every setting the role may change, shown with what it does and its current value.
  The editor depends on the kind: on and off and the choices are buttons, a number or text is typed, `-` clears it.
  Core still validates every value and its reason is shown (`Not accepted: ...`). Payment details, staff and the
  licence are the owner's, like the dashboard permissions (gateways, staff, licence, system).
- **Servers** (owner and admin, as on the dashboard): health, switch on or off, weight. The address and token are never
  shown or asked here.
- **Staff** (owner only): list, add by Telegram id (the person must have started the bot) with a role, remove.
- **Broadcast:** segment, text in Persian and in English, a preview with the audience size, then send.
- **Not on the panel** (owner and admin, `services.write` on the dashboard; built 2026-10-29): the services whose client
  an operator deleted in the 3x-ui or Marzban panel (core's `panel_missing_since`, live services only). Reached from the
  daily alert `alert.panel_missing` and its repeats, which carry **Manage these services** (`adm:pm`, for every owner and
  admin who gets it; never support, who get no staff alerts), and from the admin menu as **Not on the panel (N)** while
  N > 0 (`AdminStats.services_panel_missing`). The list is five to a page, the longest missing first: the client email,
  the customer (@username, else the Telegram id), the plan, the end date and since when the panel lacks it, each with
  🔁 **Make again** and 🗑 **Delete from the bot**, and **Make all again** / **Delete all** under the list. Every action
  asks first with one tap (**Yes** / **No**; No goes back to the list as it was): making again says the same link works
  and the used traffic starts from zero, deleting says the service ends for good and nothing is refunded. The outcome is
  written above the list, which is shown again in place: done, skipped (back on the panel, or deleted meanwhile: nothing
  is done, "nothing was done"), or failed with the reason (the panel not answering in the staff member's words, else
  core's). **All** names the count in its question and processes the list oldest first, at most 50 a tap (the question
  says so when there are more), then counts done, skipped and failed and names up to 10 failures; a list whose count
  changed between the question and the Yes is asked about again with the new count, and nothing is done. The reason in
  the audit log is fixed text in the staff member's language: "not on the panel: made again from the bot by @name" or
  "...deleted from the bot by @name" (the Telegram id without a username), under `subscription.recreate_client` and
  `subscription.delete` like the dashboard's. gRPC `AdminListPanelMissing` (a page and the total) and
  `AdminResolvePanelMissing` (one service, `recreate` or `delete`; the outcome `done`, `back` or `deleted`), both
  checking the role again; the domain is `ResolvePanelMissing`, which wraps `RecreateSubscriptionClient` and
  `DeleteSubscription` and skips a service that is no longer one the panel lacks.
  Callbacks (all within 64 bytes, every id checked as a UUID before core is asked): `adm:pm` (the first page, as a new
  message so the alert stays), `adm:pm:<page>` (a page in place), `adm:pmr:<page>:<id>` / `adm:pmd:<page>:<id>` (ask),
  `adm:pmy:<r|d>:<page>:<id>` (Yes), `adm:pma:<r|d>` (ask for all), `adm:pmz:<r|d>:<n>` (Yes for the n named). A stale
  or forged one does nothing but show the list ("That button is out of date", or "no longer on the list"); a customer,
  a reseller or support tapping one gets "This is for admins only" and nothing changes. The maintenance tables include
  these verbs (a customer's tap during maintenance gets the maintenance popup).
- **Undelivered orders** (owner and admin, `payments.review` on the dashboard; built 2026-11-05): paid orders whose
  service could not be made or applied yet because a server did not answer (status `provision_failed`). Core tries each
  again on its own with growing waits, at least every 30 minutes; the admin menu shows **📦 Undelivered orders (N)** while
  N > 0 (`AdminStats.provision_failed_orders`, the count on the admin screen's "Failed provisioning" line). The list is
  five to a page, the longest waiting first: the plan in the staff member's language (and "renewal" or "extra traffic"
  when it is not a new service), the amount, the buyer (@username, else the Telegram id), the reseller behind it ("👤
  reseller @x" when a reseller bought it for a customer, with the name they gave the service; "@buyer · via reseller @x"
  when a reseller brought the buyer and is paid a commission), how long it has waited, the attempts, and core's last
  error cut to 120 characters. Each order has 🔁 **Retry** and 💸 **Refund**; under the list **Retry all**, paging and
  Back. Retry makes the order due now and the worker tries it at once: the popup says "Tried again now", or "This order is
  not waiting any more" (delivered, refunded or being tried right now), and the list is shown again in place. Retry all
  says how many it tried. Refund asks first with the order's summary and what it does (the money goes back to the buyer's
  wallet, the order is cancelled, a reseller's commission on it is taken back, the buyer is told); ✅ **Refund** (green)
  or Back. The outcome is written above the list: the amount refunded and the commission taken back, or "not waiting any
  more: nothing was done". The audit log keeps `order.retry`, `order.retry_all` and `order.refund` as the dashboard's,
  with the fixed reason "Refunded from the bot (undelivered order)" in the staff member's language and no note to the
  buyer. gRPC `AdminListUndelivered`, `AdminRetryUndelivered` (one order, or `""` for all; the count) and
  `AdminRefundUndelivered` (the outcome `done` or `gone`, the amount and the commission taken), each checking the role
  again. Callbacks (within 64 bytes, every order id checked as a UUID before core is asked): `adm:ud:<page>` (a page in
  place; `adm:ud` is the first), `adm:udr:<page>:<id>` (retry one), `adm:uda:<page>` (retry all),
  `adm:udf:<page>:<id>` (ask to refund), `adm:udy:<page>:<id>` (Refund). A stale or forged one does nothing but show the
  list ("That button is out of date"); a customer, a reseller or support gets "This is for admins only". The maintenance
  tables include these verbs.
  What the others are told: the buyer gets the usual refund message ("An order was refunded: X was added to your wallet")
  and, when staff wrote one on the dashboard, a line "📝 Note from the store: …" under it. A customer who had been told
  "Preparing your service is taking longer than usual" (`sub.delayed`, sent at the third failed attempt) gets the usual
  delivery, renewal or traffic message when it finally works, with "🙏 Sorry this took longer than usual: one of our
  servers was not answering." at the end (core's `Late`; never for a service of a bulk purchase, whose one message says
  how its services are). The reseller whose commission on a refunded undelivered order was taken back is told the amount
  and the balance after (`wallet.commission_reversed`, never naming the customer), and the statement names the entry
  "Commission taken back (refund)" (ledger kind `commission_reversal`). Nothing is taken below zero: what the wallet
  could not cover stays in the audit log.

**Input steps** (plan, top-up, trial, discount, setting, server weight, staff, broadcast) share one engine: each step
says "Step n of m", what is wanted, the allowed range and an example; a refused answer is explained above the same
prompt; Back and Cancel are on every step; a last screen shows everything to check before it is saved. Cancel leaves
nothing behind. Callbacks are `adm:<verb>:<arg>`, at most 64 bytes (tested).

**Undo.** The last change made in the admin menu (a setting, a plan switched on or off or repriced, a discount code switched on
or off) can be taken back: the screen that shows the change has an **Undo** button, and so does the confirmation after `/set`.
The old value is kept for one hour per admin (in the same short-lived store as the confirm screens, nonce `undo`), only the
**last** change is kept, and Undo goes through the same core call as the change itself, so the audit log records it like any other
change. After the hour, or after another change, the button answers that there is nothing to undo. If the value was changed again by someone else after yours, Undo refuses ("changed again") and changes nothing, so it never undoes another person's work.

**Roles:** the bot hides what a role may not do and answers politely when a button is tapped by hand; core enforces
the role on every call, so a crafted callback cannot do more than the dashboard allows.

`/set` with no arguments opens the settings screen. `/dashboard` and a menu button send any staff member, support
included, a one-time dashboard login link.

## Store rules the bot applies (dashboard Settings, 2026-10-10)
- **Maintenance mode** (`maintenance.enabled`): customers get the maintenance text and nothing else. One gate decides
  every update before any command, button, scene or conversation sees it (`internal/bot/handler/gates.go`), so there
  is no screen that forgets to ask. What a customer gets for what they do:
  - **A button:** a popup with the maintenance text (an alert, not a toast), whatever the button and however old the
    message it sits on: the home menu, the language buttons, the ticket buttons, the buttons under a notification.
  - **Anything typed or sent:** a message with the maintenance text, every time (an album, which Telegram delivers a
    part at a time, gets one): a command (`/start`, `/menu`, `/buy`, `/support`, the admin commands...), a tap on the
    bottom menu (Support too, with a ticket open or not), text, a photo, a file, a voice message, a sticker, a
    Telegram reply to a staff answer, and whatever answers a question left open from before (an amount, a discount
    code, a message to support, a reseller's name or search). The question stays open, nothing is saved.
  - **The text** is the built-in one, in Persian and English, unless the owner edited the text "maintenance" (Branding
    and texts), which is then used for the popup and the message alike. The customer's language is theirs, or the one
    Telegram reports for someone with no account.
  - **What still works is this list and nothing else:** staff (owner, admin, support) and the owners the server names,
    also before they have an account; `/paysupport`, which Telegram requires of a bot that sells with Stars; a payment
    already under way, that is its receipt, bank reference or TXID while the bot waits for one, or a picture sent after
    that step closed and the button that names its payment (a tap on the bottom
    menu, a command or a button in the middle of it is held), its Check button, and a Stars invoice already sent (its
    pre-checkout and its payment are always answered); and a newcomer's `/start` and language choice, which make
    the account and keep an invite code (they are then shown the welcome and the maintenance text, without the bottom
    menu). What is let through this way gets no bottom menu and no home screen with it.
  - **Not held, because it is not the bot answering:** notifications to customers (a payment confirmed, a service
    delivered, a reminder, a staff answer to a ticket) keep arriving; the buttons under them are held like any other.
    A customer cannot write to support while maintenance is on; the staff answers to their tickets still arrive.
  - **Order:** maintenance comes before the required channel: while it is on, nobody is asked to join and nobody's
    membership is looked up.
  - **Switching it on or off needs no restart.** The bot reads the setting as it last reloaded the settings: the
    dashboard makes core ask the bot to reload at once, `/set` and the admin panel's buttons reload on the spot, and
    the bot reloads by itself every minute.
  - The Mini App holds the same rule call by call, and its sign-in says so ([17-mini-app.md](17-mini-app.md)). The
    dashboard is for staff and stays open (the owner switches maintenance off there), and a service's own page
    (`/sub/<token>`) stays up: active services keep working.
- **Required channel:** customers join it before using the bot (a join button and an "I've joined" check). Members
  are remembered for 10 minutes; if Telegram cannot answer, users are let in. Staff and a newcomer's `/start` and
  language choice are never blocked, nor is a payment under way, and a customer may go on with a support ticket they
  already have (starting one asks them to join first). The Mini App holds the same rule, with the same exemptions and
  the same choice when Telegram cannot answer ([17-mini-app.md](17-mini-app.md), "The required channel"). The owner
  can require **more than one channel or group** (below).
- **Required chats** (several channels and groups; built 2026-10-20). The store can require any number of channels and
  groups, up to what the license allows: **1 on the free tier and Standard, any number on Pro and during the 30-day
  trial** (`max_join_chats`, [05-license.md](05-license.md); a technical bound of 50 holds whatever the license says,
  since every customer's update costs a lookup for each chat they have not joined and a Telegram keyboard holds 100
  buttons). Each has the chat (a public chat's `@name`, or a private chat's `-100…` id; a channel or a group), an
  invite link (`https://t.me/…`, required for a private chat; a public chat's link is its `t.me` page), and an optional
  short name (at most 32 characters) shown to customers.
  - **Where they live.** The **first** one is what it has always been, the settings `join.channel`, `join.link` and the
    new `join.label` (its name): the bot's `/set` editor, the Mini App and every older bot read it there, and emptying
    `join.channel` turns the whole requirement off, the extras too (they stay saved and do nothing). The **others** are
    rows of `core.join_chats` (migration 00029), in the order customers are asked. They are edited in the dashboard
    (Settings, Required channels and groups: the owner changes the list, an admin sees it) and saved all at once; they
    are in every backup (they are an ordinary table of the core database), and each change is in the audit log
    (`setting.set` for the first one, `join_chat.add`, `.update`, `.move`, `.remove` for the others).
  - **The prompt.** A customer who has not joined one of them gets one message with a **Join** button for **each chat
    they have not joined** (the chat's name, else its `@name`, else "channel N"; never a private chat's id) and one
    **I've joined**. With one chat required it is the message and the button it always was. **I've joined** asks about
    every chat again at once and says which are still missing in its popup ("You haven't joined yet: VIP, @team"),
    and the prompt under it keeps only their buttons; the chats the customer is already in are not named again.
    Maintenance still comes first (nobody is asked, nothing is looked up), and the exemptions are the same for every
    chat: staff, the owners the server names, a newcomer's `/start` and language choice, a payment under way, and a
    ticket already open.
  - **A chat the bot cannot check** (the bot is not its administrator, the chat does not exist, a timeout) is skipped,
    as the single required channel always was: the customer is let in **for that chat**, the bot logs it once a minute
    ("cannot check members of a required channel", naming the chat), and the other chats still hold. The "member of
    every chat" cache below is not written then, so that chat is asked about again at the next update.
  - **Few lookups.** A confirmed member of a chat is remembered for 10 minutes (per customer and chat, so a chat added
    later is the only one asked about); a customer who is a member of the whole list costs **one** cache read per
    update. A chat not joined is not asked about again by an ordinary update for 2 seconds (**I've joined** always
    asks). One update's lookups run **4 at a time** and the bot runs **8 at a time** in all, each with a 3-second
    timeout and 8 seconds for the update; a chat unanswered by then counts as one Telegram could not tell about.
  - **When the license drops** (a license that ends, the trial over): nothing is deleted. Only the first N chats of the
    list, the first one always, are enforced; the dashboard marks the others "Inactive: needs Pro" and the License
    tab counts them against the limit. The owner can still remove, edit and reorder them, but not add more than
    exist; they count again when the limit allows. The bot learns the enforced list with its settings (at most a
    minute, or at once when the dashboard saves).
- **Limits:** taps and messages per 10 seconds (checked before the gates; a message over it is not answered, a tap gets
  "Too many requests"), support messages per day.
- **Plans and bulk purchase** (Settings, the "Plans and bulk purchase" card; the bot's admin menu has the same group):
  `bot.plan_layout` (`table`, the default, or `list`), `bulk.enabled` (on by default) and `bulk.max_quantity` (2 to 100, 20
  by default). The bot reads them as it last reloaded its settings (core asks it to at once after a change); core itself
  refuses a bulk purchase while it is off or past the limit.
- **Staff alerts:** new payments to review, new tickets, failed deliveries and (optionally) every sale, to every owner the
  server names (`BOBRES_ADMIN_TELEGRAM_ID` lists one or several), or to every owner and admin. "Payment taken but not recorded" is always sent. The **daily sales summary** (off until the
  store turns it on, `reports.daily_summary`) goes once a day to every owner and admin, whatever `notify.recipients` says,
  because it holds revenue (14-reports.md).
- `/terms`, and terms and privacy link buttons on the support screen, when the links are set.
- Dates use the store's time zone; prices use the store's name for the Toman.
- **A refused purchase (the license's limit):** when the install is at its limit of active services (the free tier's 25,
  a license's, 05-license.md), a customer's new order, free trial or reseller purchase is refused with a popup:
  "New purchases are temporarily unavailable. Please contact support." (`error.purchases_paused`). A customer never
  sees a word about licensing (the same text is shown when a reseller's purchase is refused because resellers are no
  longer included). Renewals, traffic top-ups and payments of orders already made go
  through. The staff get one alert a day, "A new purchase was refused: this install is at its limit of ... active
  services. Buy or renew a license to sell more." (`alert.license_limit`).
- **Product news** (`announce.enabled`, **off by default**; `internal/bot/handler/announce.go`). While it is on, the bot asks
  every customer **once** "Do you want news of new products?" with *✅ Yes, tell me* and *No, thanks* (`an:y`, `an:n`): a
  newcomer right after their first /start (the language, the welcome with the bottom menu, then the question), a customer
  who was there before at their next interaction, after that update is served. Never as a message to everyone, never
  while a gate holds them (maintenance, a required chat) or while they are in the middle of something (a payment's proof,
  a ticket, a number they are typing: they are asked at a later update). Core records the question
  (`AskAnnounce`, true once per customer), so two updates at once do not ask twice. **No answer is no.** The answer
  changes later on the language screen (🌐 Language), which shows a *🔔 Product news: on / 🔕 off* switch (`an:t:y`,
  `an:t:n`) while announcements are on, and in the Mini App (More, *Product news*). Staff announce a product by hand from
  the dashboard ([04-dashboard.md](04-dashboard.md), "Announcing a product"); only the customers who said yes get the
  private message (a broadcast, so banned customers and customers who blocked the bot never do), in their own language,
  with a **🛒 Buy** button (`an:b:p:<plan id without dashes>`, `an:b:s:<supplier product>`, `an:b:l:<tier>:<months>`)
  that opens that product as a **new message**: the card stays as it is. The channel post's Buy button is a link,
  `t.me/<bot>?start=p_…|s_…|l_<tier>_<months>`, which /start opens the same way (a newcomer picks a language first, then
  gets the product). The product is checked when the button is tapped: a plan switched off or deleted, a digital
  account no longer on sale, license sales switched off, say *This product is not available any more*; a digital account
  sold out since shows its page with "sold out". Old cards are never edited.

## Reseller panel
Built (milestone 5, 2026-10-11; managing their customers' services and the customers who joined through their link,
2026-10-20). Resellers work in the bot and in the Mini App's reseller section ([17-mini-app.md](17-mini-app.md)),
never in the dashboard; the owner and admins make them, set their tier, credit limits and commission, and record their
payments in the dashboard. Customers see none of this.
- **Messages from the store** (built 2026-10-29): the owner's messages to resellers and the weekly settlement reminder (dashboard,
  Resellers, Messages: [04-dashboard.md](04-dashboard.md)) arrive as ordinary bot messages, sent by the broadcast worker at its pace. Each
  reseller's text was written by core with their own figures (`BroadcastRecipient.text`: their name, debt, balance, credit limit, tier,
  customers, money as the bot writes it), so the bot sends it as it is. Under it may be the broadcast's link button and a **💳 Settle / Top up**
  button (`btn.rs_settle`, green; `BroadcastBatch.settle_button`): it opens their wallet (`wallet:m`) in a new message, so the reminder with
  its debt stays above it, and the wallet's Top up is the way to pay. There is no new payment flow: a top-up raises the balance, which lowers
  the debt, and money paid outside the bot is still recorded by the owner (Record a payment).
- **Home:** a "Reseller panel" button instead of "Invite friends" (their link is in the panel).
- **Panel:** tier, discount and commission %; per currency the balance (a negative balance is shown as "debt X",
  never with a minus), credit limit and what they can spend (balance + limit); customers who joined through their
  link and commission earned. Buttons: Buy for a customer, Customer services, Customers, Statement, My link,
  **💳 Top up wallet** (the wallet's top-up: card to card with a receipt the owner approves, or a gateway; a top-up
  raises the balance, which lowers the debt), Home.
- **Buy for a customer:** the plans at their prices, then "type a name for this service, like Ali's phone, or tap
  Skip" (one line, at most 64 characters), then the regular checkout. Their regular Buy, renewals and traffic
  packages show their prices too.
- **Monthly target** (built 2026-10-28; off until the owner switches it on in Settings, Reseller targets: `targets.enabled`, `targets.tiers`, a list of
  up to 10 `{threshold, bonus}` rows, and `targets.calendar`, `gregorian` by default or `jalali`). Each tier is a number of **new services** the reseller
  sells in a calendar month and a bonus in Toman. A sale is a new service an active reseller bought that has been **delivered** (a renewal, a traffic
  package, a free trial and an order that cost nothing are not sales); it belongs to the month it was delivered in, read in the store's time zone (the
  zone of the reports and the daily summary) and in the owner's calendar, and counts only while targets are on, so switching them on in the middle of a
  month counts from that moment. A bulk purchase counts each of its services. When a delivery makes the count reach a tier, the bonus goes to the
  wallet in **the same transaction that marks the service delivered**: a ledger entry of kind `target_bonus`, key `target:<reseller user id>:<yyyy-mm>:<threshold>`,
  and a row in `core.reseller_target_bonuses` whose primary key (reseller, month, threshold) is the guard: a tier pays once per month however often
  the delivery is retried and however the owner edits the list (a tier is told by its threshold, not by its place in the list; a tier added in the
  middle of a month pays at the reseller's next sale if their count is already past it). The reseller gets a message ("You reached N services this
  month: bonus X was added to your wallet", `wallet.credited_target_bonus`). The panel shows the month (its dates), the count, each tier with its bonus
  and whether it is reached and paid, and how many more sales the next one needs; the Mini App's reseller panel and the dashboard's reseller page show
  the same (`targets`). **A refund takes the sale out of the count but never takes a paid bonus back**: a bonus is not clawed back, so a reseller who
  was paid and then had orders refunded keeps it, and a tier that was paid is not paid again when the count climbs back. Staff can see every bonus in the
  reseller's statement (kind "Monthly target bonus"). Targets need the resellers feature of the license, like the rest of this panel.
- **Bulk purchase** (the home menu's button, Key flows above) works for resellers: the plans and every service at their
  prices, paid from the wallet down to their credit limit (the screen says what they can spend; past it, "Not enough
  credit" and no Pay or top-up), the services named "<name> 1" to "<name> N" like a name they give a single one, and the
  one message with every link. Their credit limit is respected in the same transaction as every debit.
- **Checkout for resellers:** no discount-code button; the wallet button shows only when the balance plus the credit
  limit covers the price, with the amount they can spend; other payment methods stay. Past the limit they see what
  they can still spend, the other methods and a Panel button.
- **Customer services** (also their "My services"): 8 a page with Previous/Next, each the name or #short id, status
  and expiry; a search by part of the name, the #number, the subscription link or page address, or a client config pasted whole (a link or config is found by what it says, so its paging buttons carry no search: it names one service), paged with the search. Under the list the services are
  grouped, each group a button with its count: All, Active, Ending soon, Ended (the time or the traffic ran out) and
  Paused. The group shown is ticked; a search started inside a group stays inside it and its pages keep both. Every
  service is in exactly one group, so the counts add up, and the counts do not follow the group or the search. A
  service opens the usual page, with a Rename button (a new name, or Remove the name).
- **A customer service's page** (the reseller's own services only): beside Renew, Add traffic, QR code and Rename:
  - **Pause / Resume:** turns the service off or on in the panel (the customer's link stops working while it is
    paused; a service paused shows "Paused"). Doing it twice changes nothing. A service that **support** paused cannot
    be resumed by the reseller: the popup says to contact support. A service being delivered cannot be paused.
  - **Note:** a private note, one line of at most 200 characters, shown on the page under the service; only the
    reseller sees it (not the customer, not the public page). Send a new text to replace it, or Remove the note.
  - **Delete:** a confirmation screen first ("removed from the server for good, the customer's link stops working at
    once, this cannot be undone, nothing is refunded"), then Yes, delete it or No, keep it. A service being delivered,
    or with a renewal still being applied, cannot be deleted yet. Money never moves.
  A reseller cannot reset a service's traffic or give free days or free traffic: those stay with staff. Pausing and
  deleting are in the audit log under the reseller's name, source `bot`.
- **Customers** (the panel's Customers button): the people who joined through the reseller's invite link, newest
  first, 10 a page. Each line: their @username (or their Telegram id when they have none), the day they joined, how
  many paid orders they made (refunded and free ones do not count), what they spent per currency, and the commission
  those purchases paid the reseller. Nobody who did not join through this reseller's link is shown, and nothing else
  about them.
- **When resellers are no longer in the license** the reseller keeps their account and their services: the plain list
  of services still opens (without the groups) and each service shows its link, and renewals still work. Pause,
  Resume, Delete, Note and Customers answer "This is not available right now. Please contact support." (never a word
  about licensing) and change nothing ([05-license.md](05-license.md)).
- **Names in messages:** the service page, the delivery message, renewals and top-ups, and reminders start with the
  service's name when it has one.
- **Statement** (also their wallet History): 10 transactions a page, commissions and payments to the store included.
- **My link:** their invite link and commission %, even when the store's referral reward is 0.
- **Config prefix** (`rs:pfx`, `rs:pfy:<prefix>`): the prefix of the names of their configs in the 3x-ui panel (`sob` makes
  `sob-u<id>-...`). Chosen once: the question takes a message (2 to 10 of a-z and 0-9, case ignored; a bad shape is asked again at once), asks
  "Use <prefix> for all your configs? You cannot change it yourself afterwards" and saves on the confirm; core refuses a prefix another
  reseller has or one that looks like `u123` (asked again), and an old confirm button after the prefix is set shows the one they have. After
  that only the owner changes it (dashboard). The panel's text shows "Config prefix: <b>..</b>" once set. Their group in the 3x-ui panel
  (`BOBRES-<NAME>`) is the owner's to give and is not shown to them.
- **Notifications:** a commission ("from a customer's purchase", never naming the customer) and a payment the staff
  recorded, each with the balance after.
- Resellers are gated like customers (maintenance, required channel); a banned reseller loses the panel.

## Languages
Persian and English, and in **beta** (machine-translated, awaiting a native speaker's review) Arabic, Russian and
Turkish. The store chooses the languages customers may pick: `languages.enabled` (dashboard Settings, General,
Customer languages; not in the bot's admin settings), codes with the store's default first, default `fa,en`.
- The language picker (a new user's first screen, and 🌐 Language) shows the enabled languages in that order, two to
  a row, each in its own words. A tap on an old picker's button for a language switched off since chooses the default.
- Before a customer has chosen, the bot speaks their Telegram language when it is enabled, else the store's default.
  A customer whose language the store switched off reads the default (their choice is kept); staff alerts and every
  notification follow the same rule (`i18n.Normalize`).
- The bot's Telegram profile (menu commands, description, short description) is set per language for Persian,
  English and each enabled beta language; one switched off is taken back, so its users see the default profile.
- Arabic is right to left: left-to-right values (names, ids, plan names) keep the isolates Persian uses. Arabic writes
  Arabic-Indic digits wherever Persian writes Persian ones; the three beta languages take Gregorian dates
  (`٢ نوفمبر ٢٠٢٦`, `2 ноября 2026`, `2 Kasım 2026`); Russian groups thousands with a no-break space and Turkish with a
  dot, both with a decimal comma; the percent sign is `١٢٪`, `12 %`, `%12`.
- **Plural forms.** A text that counts uses a selector, `{n|# день|# дня|# дней}`: the forms of the language's plural
  categories (Russian one | few | many, Arabic zero | one | two | few | many | other), `#` being the number as shown.
  Turkish keeps the noun singular after a number and needs none; the Persian and English texts have none. The Toman
  takes its Russian forms (1 томан, 2 томана, 5 томанов). Overrides are checked for the right number of forms.
- Store-written content (plan names, broadcasts, help pages, terms, reseller messages, announcement cards) is written
  in Persian and English: a reader of a beta language reads the English text, then the Persian one. The store's own
  name for the Toman is its English one in the beta languages.
- The dashboard's text editor edits the Persian and English texts; the beta ones change by a pull request to
  `internal/bot/i18n/locales/<lang>.json` (the tests check every key, placeholder, tag and plural form).

## Notifications
Expiry (3d/1d/expired), traffic (80%/100%), payment result, ticket reply, wallet change (resellers: commission, a
commission taken back with the refund of an undelivered order, and recorded payments), a late delivery's apology,
panel/server alerts (admin only).
All user-configurable except billing-critical ones.

## Copy and states to write (see 08-brand)
Welcome, help, each menu, each flow confirmation, each error (payment failed, expired, no stock, banned, rate limited,
panel down), empty states, delivery message, connect guides (Android/iOS/Windows/macOS), FAQ.

## Open points
- DECIDED: forced channel join is an optional setting (the required channel, above).
- Anti-abuse for trial: one per Telegram ID is built. Telegram account age heuristics and an optional phone check
  are not.
- DECIDED: long polling by default (no domain needed for the bot alone). Webhook mode is optional:
  `BOBRES_TELEGRAM_WEBHOOK_URL` with `BOBRES_TELEGRAM_WEBHOOK_SECRET`, delivered to `/tg/webhook`.

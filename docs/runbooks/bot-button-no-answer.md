# Runbook: a button or command gets no answer

A customer (or you) taps a button of the bottom menu, or sends a command such as `/new`, and the bot shows nothing, while
other buttons answer. Commands run on the server as root; `dc` is defined in the [runbooks README](README.md#before-you-start). How the bot handles an update: [03-bot-ux.md](../03-bot-ux.md),
"An update that gets no answer".

## What the bot does about it

The bot keeps a short **trail** for every update it serves: the route it took (the menu item or command, the action), what it
asked core for, and what it sent to the chat, with Telegram's message number or its error. It tells the trail in the log
however the update ends:

| Log line (the message of the entry) | Level | Meaning |
|---|---|---|
| `update ended without an answer` | Warn | A tap on the bottom menu or a command sent nothing to the user. The user got "I could not answer that" with a **ref**, which is this line's `update` field; a staff member also reads the trail in that message |
| `update is slow` | Warn | An update has not ended after 10 seconds: the trail ends at the step it is in. A staff member is told in their chat too |
| `update waited for a worker` | Warn | An update waited more than 5 seconds in the queue: a slow update of the same worker (one worker serves each user's updates in order) kept it back |
| `updates dropped: the user is over the rate limit` | Warn | The user sent more than `limits.bot_per_10s` updates in 10 seconds (**Settings → Limits**, "Messages per user in 10 seconds", default 20, at least 5). A tap or a command is answered with the limit, once every 10 seconds; any other message is not answered |
| `update skipped: it was handled already` | Info | Telegram delivered an update again (after a restart): it is not served twice |
| `update served` | Info for a tap or a command, Debug for the rest | One line for each update, with `action`, `ms`, `sent` (how many messages reached the user) and the trail |

The **System page → Logs** of the dashboard shows the Warn lines of the bot (owner only), so the first look needs no shell.

## Checks

1. Ask the customer (or tap it yourself) once, and note the **ref** in the answer, if there is one.

2. Find the line:

   ```sh
   bobres logs --tail 300 bot | grep -E 'update (ended|is slow|waited|served|skipped)|updates dropped'
   bobres logs --tail 2000 bot | grep '"update":<ref>'      # the line of the ref the customer was given
   ```

3. Read the trail, step by step (`+12ms` is the time since the update began):

   | Step | Means |
   |---|---|
   | `role: owner` / `customer` | Who was served (`no account yet`: a newcomer) |
   | `route: tap on the menu: buy` / `route: command /new` | What the update asked for |
   | `dispatch: buy` | The action that ran |
   | `catalog: asking core for the plans` then `catalog: core sent 21 plans and 6 groups` | The call to core and its answer; a trail that **ends at the asking** is a call to core that does not return: `bobres status`, `bobres logs core` |
   | `plans: 21 on sale, 5 groups with plans, 0 without one: the groups` | What the bot decided to show |
   | `message ok (message 123)` | Telegram took the message (123 is its number in the chat) |
   | `message FAILED: telegram: 400 Bad Request: …` | Telegram refused it: the description says why (an invalid button, a text it cannot parse, a blocked bot) |
   | `rate limit: over 5 in 10 s` | The update was dropped for the limit |
   | `gate: maintenance, or the required channel, answered` | Maintenance mode or the required channel answered instead |

## Causes

- **`message FAILED` with a description**: Telegram refused what the bot sent. A `BUTTON_…` error points at a button text
  or data (a plan or group name, an edited text of **Bot texts**); `can't parse entities` at markup in an edited text;
  `bot was blocked by the user` or `chat not found` at the customer (nothing to fix on the server).
- **The trail ends at `catalog: asking core…` and `update is slow` follows**: core is slow or stuck on that call.
  `bobres status`; `bobres logs --tail 200 core`; `dc restart core` only if it is unhealthy.
- **`update waited for a worker`**: look for an `update is slow` line just before it, from the same user: one stuck update
  holds the others of that worker.
- **The user is over the rate limit**: raise `limits.bot_per_10s` (Settings → Limits, "Messages per user in 10 seconds"). A value of 5 is the lowest the
  setting takes and cuts off a customer who taps a few buttons in a row.
- **`message ok` and the customer sees nothing**: Telegram took the message. Ask for the chat on another device; the
  message number in the trail is the one in the chat (a gap in the numbers is a message deleted).
- **No line at all for the tap**: the update never reached the bot. `bobres check` (the **Bot updates** row), the lines
  `getUpdates failed; retrying` in `bobres logs bot`, and [Bot token revoked](bot-token-revoked.md) (a `Conflict:
  terminated by other getUpdates request` means another program polls with the same token, an old install for one).

## More detail

The routine lines are Debug for updates that are not taps or commands. To see all of them, set the level and restart the
bot, and set it back after:

```sh
sudo bobres config set BOBRES_LOG_LEVEL debug    # recreates the services that read it
sudo bobres config set BOBRES_LOG_LEVEL info
```

## Escalate

Keep the Warn lines of the update (and `bobres support-bundle`, which scrubs secrets) and send them with the ref.

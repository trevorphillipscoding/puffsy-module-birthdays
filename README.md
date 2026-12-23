# puffsy-module-birthdays

A puffsy Module that remembers your members' birthdays and announces them. Every morning at 09:00 in your Server Timezone, it posts the day's birthdays in the channel you pick, such as:

> 🎂 Happy birthday @ada and @bob!

Only the month and day are stored, never the birth year. When a member leaves the Server, their birthday is deleted.

## Install

A Server Admin runs:

```
/puffsy install github.com/trevorphillipscoding/puffsy-module-birthdays
```

puffsy asks you to consent to two Capabilities:

- **See members join and leave**, so it can forget a member's birthday when they leave;
- **Send messages**, so it can post the announcements.

The consent prompt also shows its Schedule, every day at 09:00 server time, and its Page, Upcoming birthdays. Set your Server Timezone with `/puffsy timezone` (it's UTC until you do).

## Commands

| Command | What it does |
|---|---|
| `/birthdays set month:<1-12> day:<1-31>` | Sets your own birthday, or changes it. Only you see the reply. A date no year has, such as 30 February, is refused. |
| `/birthdays remove` | Removes your own birthday. |
| `/birthdays upcoming` | Lists the next 10 birthdays, in the order they'll be announced. Mentions in the list don't ping anyone. |

## Page

On puffsy's Dashboard, Server Admins find the **Upcoming birthdays** Page on the Server's Pages tab and on the Install's page. It lists the next 100 birthdays in the order they'll be announced, starting where `/birthdays upcoming` does, with each member's name and birthday. Only the Server's Server Admins can open it. While the Channel is unset, it says nothing is being announced.

## Settings

Set them with `/puffsy settings birthdays`.

| Setting | What it does | Default |
|---|---|---|
| **Channel** | Where to announce birthdays. Until you pick one, nothing is announced, and `/puffsy list` shows it needs this Setting. | unset |

Clearing the Channel stops the announcements.

## How announcements work

- **The day is your Server's.** The 09:00 announcement is for the date on your Server Timezone's clock, so a Server in Auckland celebrates before one in London.
- **29 February.** In a year without one, those birthdays are announced on 28 February.
- **Once a day.** puffsy may deliver the same 09:00 Firing twice after a problem on its side; birthdays remembers the last date it handled and doesn't announce a date twice.
- **Up next.** `/birthdays upcoming` and the Upcoming birthdays Page start at the next date to be announced: today's birthdays are listed until 09:00, then move to the end of the list. Before the first announcement, or if puffsy missed some days, they start at today's date in UTC.
- **Long lists.** A day with many birthdays is split over as many messages as Discord needs. One day's announcement reads at most 100 birthdays, the most one Collection query returns; on a day with more, the rest aren't announced. (All of a day's birthdays share one date, so there's nothing to page through them by.)

## Develop

You need Go 1.26 and TinyGo 0.45. The Module uses puffsy-sdk v0.5.0 (Contract v0.5.0, which added Pages).

```sh
go test ./...   # the tests drive the Module through sdktest, the SDK's fake puffsy
make release    # test, build module.wasm with TinyGo, and check its manifest
```

Pushing a `v*` tag runs the release workflow, which does the same, attests the build and publishes a GitHub Release with `module.wasm` attached.

| File | Purpose |
|---|---|
| `birthdays.go` | The manifest, the Command, the Page, the daily Schedule and the member leave handler. |
| `birthdays_test.go` | Tests through `sdktest`. |
| `Makefile` | `make release` runs the same steps as the release workflow. |
| `.github/workflows/release.yml` | Builds, attests and publishes a Release when you push a tag. |

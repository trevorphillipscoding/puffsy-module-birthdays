package main

import (
	"strings"
	"testing"
	"time"

	"github.com/trevorphillipscoding/puffsy-sdk/puffsy"
	"github.com/trevorphillipscoding/puffsy-sdk/sdktest"
)

const party puffsy.ID = 55

// announcer is the Module with its channel set to party.
func announcer(t *testing.T) *sdktest.Host {
	t.Helper()
	h := sdktest.New(t, Module)
	h.AddChannel(party)
	if err := h.SetChannel("channel", party); err != nil {
		t.Fatal(err)
	}
	return h
}

// set runs /birthdays set for member and fails the test if it fails.
func set(t *testing.T, h *sdktest.Host, member puffsy.ID, month, day int64) sdktest.Result {
	t.Helper()
	r := h.Run("set", sdktest.AsMember(member, "someone"), sdktest.Integer("month", month), sdktest.Integer("day", day))
	if r.Err != nil {
		t.Fatalf("setting %v's birthday to %d/%d: %v", member, month, day, r.Err)
	}
	return r
}

// morning is 09:00 UTC on the given date.
func morning(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 9, 0, 0, 0, time.UTC)
}

// messages is the content of each message in r.
func messages(r sdktest.Result) []string {
	var out []string
	for _, m := range r.Messages {
		out = append(out, m.Content)
	}
	return out
}

func TestTheDailyFiringAnnouncesThatDaysBirthdays(t *testing.T) {
	h := announcer(t)
	set(t, h, 42, 3, 4)

	r := h.Fire("daily", morning(2027, time.March, 4))

	want := sdktest.Message{ChannelID: party, Content: "🎂 Happy birthday <@42>!"}
	if r.Err != nil || len(r.Messages) != 1 || r.Messages[0] != want {
		t.Fatalf("got %+v, want the announcement %+v", r, want)
	}
}

func TestSetConfirmsTheBirthdayToTheMemberOnly(t *testing.T) {
	h := announcer(t)

	r := set(t, h, 42, 3, 4)

	if r.Reply != (sdktest.Reply{Content: "Your birthday is set to 4 March.", Ephemeral: true}) {
		t.Fatalf("reply = %+v", r.Reply)
	}
}

func TestSetRefusesADateThatDoesNotExist(t *testing.T) {
	for _, c := range []struct{ month, day int64 }{{0, 1}, {13, 1}, {1, 0}, {1, 32}, {4, 31}, {2, 30}, {-1, 5}} {
		h := announcer(t)

		r := set(t, h, 42, c.month, c.day)

		if r.Reply != (sdktest.Reply{Content: "That isn't a date. Give the month as 1 to 12 and a day that month has.", Ephemeral: true}) {
			t.Errorf("%d/%d: reply = %+v", c.month, c.day, r.Reply)
		}
		if ids := h.Collection("birthdays").IDs(); len(ids) != 0 {
			t.Errorf("%d/%d: stored %v", c.month, c.day, ids)
		}
	}
}

func TestSetAcceptsTheTwentyNinthOfFebruary(t *testing.T) {
	h := announcer(t)

	if r := set(t, h, 42, 2, 29); r.Reply.Content != "Your birthday is set to 29 February." {
		t.Fatalf("reply = %+v", r.Reply)
	}
}

func TestSetAgainChangesTheBirthday(t *testing.T) {
	h := announcer(t)
	set(t, h, 42, 3, 4)
	set(t, h, 42, 7, 1)

	if r := h.Fire("daily", morning(2027, time.March, 4)); len(r.Messages) != 0 {
		t.Fatalf("the old date announced %v", messages(r))
	}
	if r := h.Fire("daily", morning(2027, time.July, 1)); len(r.Messages) != 1 {
		t.Fatalf("the new date announced %v (err %v)", messages(r), r.Err)
	}
}

func TestEveryBirthdayOfTheDayIsInOneAnnouncement(t *testing.T) {
	h := announcer(t)
	set(t, h, 42, 3, 4)
	set(t, h, 7, 3, 4)
	set(t, h, 9, 3, 4)
	set(t, h, 8, 3, 5)

	r := h.Fire("daily", morning(2027, time.March, 4))

	if got := messages(r); len(got) != 1 || got[0] != "🎂 Happy birthday <@42>, <@7> and <@9>!" {
		t.Fatalf("announced %q (err %v)", got, r.Err)
	}
}

func TestTwoBirthdaysAreJoinedWithAnd(t *testing.T) {
	h := announcer(t)
	set(t, h, 42, 3, 4)
	set(t, h, 7, 3, 4)

	r := h.Fire("daily", morning(2027, time.March, 4))

	if got := messages(r); len(got) != 1 || got[0] != "🎂 Happy birthday <@42> and <@7>!" {
		t.Fatalf("announced %q (err %v)", got, r.Err)
	}
}

func TestNothingIsAnnouncedOnADayWithoutBirthdays(t *testing.T) {
	h := announcer(t)
	set(t, h, 42, 3, 4)

	if r := h.Fire("daily", morning(2027, time.March, 5)); r.Err != nil || len(r.Messages) != 0 {
		t.Fatalf("got %+v, want nothing", r)
	}
}

func TestTheDayIsTheDateInTheServerTimezone(t *testing.T) {
	h := announcer(t)
	h.SetServerTimezone("Pacific/Auckland")
	set(t, h, 42, 3, 4)
	set(t, h, 7, 3, 3)

	// 09:00 on 4 March in Auckland is still 3 March in UTC.
	r := h.Fire("daily", time.Date(2027, time.March, 3, 20, 0, 0, 0, time.UTC))

	if got := messages(r); len(got) != 1 || got[0] != "🎂 Happy birthday <@42>!" {
		t.Fatalf("announced %q (err %v)", got, r.Err)
	}
}

func TestTheTwentyNinthOfFebruaryIsAnnouncedOnTheTwentyEighthInANonLeapYear(t *testing.T) {
	h := announcer(t)
	set(t, h, 42, 2, 29)
	set(t, h, 7, 2, 28)

	r := h.Fire("daily", morning(2027, time.February, 28))

	if got := messages(r); len(got) != 1 || got[0] != "🎂 Happy birthday <@7> and <@42>!" {
		t.Fatalf("28 February 2027 announced %q (err %v)", got, r.Err)
	}
	if r := h.Fire("daily", morning(2027, time.March, 1)); len(r.Messages) != 0 {
		t.Fatalf("1 March 2027 announced %q", messages(r))
	}
}

func TestTheTwentyNinthOfFebruaryIsAnnouncedOnItsDayInALeapYear(t *testing.T) {
	h := announcer(t)
	set(t, h, 42, 2, 29)
	set(t, h, 7, 2, 28)

	if got := messages(h.Fire("daily", morning(2028, time.February, 28))); len(got) != 1 || got[0] != "🎂 Happy birthday <@7>!" {
		t.Fatalf("28 February 2028 announced %q", got)
	}
	if got := messages(h.Fire("daily", morning(2028, time.February, 29))); len(got) != 1 || got[0] != "🎂 Happy birthday <@42>!" {
		t.Fatalf("29 February 2028 announced %q", got)
	}
}

func TestAManyBirthdayDayIsSplitIntoMessagesDiscordAccepts(t *testing.T) {
	h := announcer(t)
	const first = puffsy.ID(100000000000000000) // 18 digits, like a real member ID
	for n := range 100 {
		set(t, h, first+puffsy.ID(n), 3, 4)
	}

	r := h.Fire("daily", morning(2027, time.March, 4))

	if r.Err != nil || len(r.Messages) < 2 {
		t.Fatalf("got %d messages (err %v), want the announcement split", len(r.Messages), r.Err)
	}
	mentioned := 0
	for _, m := range r.Messages {
		if n := len([]rune(m.Content)); n > 2000 {
			t.Errorf("a message has %d characters", n)
		}
		mentioned += strings.Count(m.Content, "<@")
	}
	if mentioned != 100 {
		t.Errorf("mentioned %d members, want 100", mentioned)
	}
}

func TestNothingIsAnnouncedWhileTheChannelIsUnset(t *testing.T) {
	h := sdktest.New(t, Module)
	h.AddChannel(party)
	set(t, h, 42, 3, 4)

	if r := h.Fire("daily", morning(2027, time.March, 4)); r.Err != nil || len(r.Messages) != 0 {
		t.Fatalf("got %+v, want nothing", r)
	}
}

func TestRemoveForgetsTheMembersBirthday(t *testing.T) {
	h := announcer(t)
	set(t, h, 42, 3, 4)
	set(t, h, 7, 3, 4)

	r := h.Run("remove", sdktest.AsMember(42, "ada"))

	if r.Err != nil || r.Reply != (sdktest.Reply{Content: "Your birthday is removed.", Ephemeral: true}) {
		t.Fatalf("got %+v", r)
	}
	if got := messages(h.Fire("daily", morning(2027, time.March, 4))); len(got) != 1 || got[0] != "🎂 Happy birthday <@7>!" {
		t.Fatalf("announced %q", got)
	}
	if ids := h.Collection("birthdays").IDs(); len(ids) != 1 || ids[0] != "7" {
		t.Fatalf("stored birthdays %v, want only 7's", ids)
	}
}

func TestRemoveWithoutABirthdaySaysSo(t *testing.T) {
	h := announcer(t)

	r := h.Run("remove", sdktest.AsMember(42, "ada"))

	if r.Err != nil || r.Reply != (sdktest.Reply{Content: "You haven't set a birthday.", Ephemeral: true}) {
		t.Fatalf("got %+v", r)
	}
}

func TestAMemberWhoLeavesIsForgotten(t *testing.T) {
	h := announcer(t)
	set(t, h, 42, 3, 4)
	set(t, h, 7, 3, 4)

	r := h.DeliverMemberLeave(puffsy.MemberLeave{MemberID: 42, Username: "ada"})

	if r.Err != nil || len(r.Messages) != 0 {
		t.Fatalf("got %+v", r)
	}
	if ids := h.Collection("birthdays").IDs(); len(ids) != 1 || ids[0] != "7" {
		t.Fatalf("stored birthdays %v, want only 7's", ids)
	}
	if got := messages(h.Fire("daily", morning(2027, time.March, 4))); len(got) != 1 || got[0] != "🎂 Happy birthday <@7>!" {
		t.Fatalf("announced %q", got)
	}
}

func TestAMemberWithoutABirthdayLeavingChangesNothing(t *testing.T) {
	h := announcer(t)
	set(t, h, 7, 3, 4)

	if r := h.DeliverMemberLeave(puffsy.MemberLeave{MemberID: 42, Username: "ada"}); r.Err != nil {
		t.Fatal(r.Err)
	}
	if ids := h.Collection("birthdays").IDs(); len(ids) != 1 || ids[0] != "7" {
		t.Fatalf("stored birthdays %v, want only 7's", ids)
	}
}

func TestBirthdaysAreKeptPerServer(t *testing.T) {
	h := announcer(t)
	h.Run("set", sdktest.AsMember(42, "ada"), sdktest.InServer(1), sdktest.Integer("month", 3), sdktest.Integer("day", 4))

	if r := h.Fire("daily", morning(2027, time.March, 4)); len(r.Messages) != 0 {
		t.Fatalf("another Server's birthday was announced: %q", messages(r))
	}
}

func TestADuplicateFiringAnnouncesNothingAndKeepsTheBirthdays(t *testing.T) {
	h := announcer(t)
	set(t, h, 42, 3, 4)
	set(t, h, 7, 3, 5)
	h.Fire("daily", morning(2027, time.March, 4))

	r := h.Fire("daily", morning(2027, time.March, 4))

	if r.Err != nil || len(r.Messages) != 0 {
		t.Fatalf("the duplicate gave %+v, want nothing", r)
	}
	if ids := h.Collection("birthdays").IDs(); len(ids) != 2 {
		t.Fatalf("stored birthdays %v, want 42's and 7's", ids)
	}
	if got := messages(h.Fire("daily", morning(2027, time.March, 5))); len(got) != 1 || got[0] != "🎂 Happy birthday <@7>!" {
		t.Fatalf("the next day announced %q", got)
	}
	if got := messages(h.Fire("daily", morning(2028, time.March, 4))); len(got) != 1 || got[0] != "🎂 Happy birthday <@42>!" {
		t.Fatalf("a year later announced %q", got)
	}
}

func TestADuplicateFiringInAnotherServerIsItsOwn(t *testing.T) {
	h := announcer(t)
	set(t, h, 42, 3, 4)
	h.Fire("daily", morning(2027, time.March, 4))

	// Server 1 has no channel set, so it announces nothing, but its
	// Firing isn't mistaken for a duplicate of the default Server's.
	if r := h.FireIn(1, "daily", morning(2027, time.March, 4)); r.Err != nil {
		t.Fatal(r.Err)
	}
	if got := messages(h.Fire("daily", morning(2027, time.March, 4))); len(got) != 0 {
		t.Fatalf("the duplicate announced %q", got)
	}
}

func upcoming(t *testing.T, h *sdktest.Host) sdktest.Reply {
	t.Helper()
	r := h.Run("upcoming", sdktest.AsMember(3, "cy"))
	if r.Err != nil {
		t.Fatal(r.Err)
	}
	return r.Reply
}

func TestUpcomingListsTheBirthdaysNotYetAnnouncedInOrder(t *testing.T) {
	h := announcer(t)
	set(t, h, 42, 3, 4)
	set(t, h, 7, 3, 5)
	set(t, h, 9, 1, 2)
	set(t, h, 8, 12, 31)
	set(t, h, 6, 3, 5)
	h.Fire("daily", morning(2099, time.March, 4))

	want := "Upcoming birthdays:\n" +
		"5 March: <@6> and <@7>\n" +
		"31 December: <@8>\n" +
		"2 January: <@9>\n" +
		"4 March: <@42>"
	if got := upcoming(t, h); got != (sdktest.Reply{Content: want}) {
		t.Fatalf("reply = %+v\nwant %q", got, want)
	}
}

func TestUpcomingIncludesTodayBeforeItsAnnouncement(t *testing.T) {
	h := announcer(t)
	set(t, h, 42, 3, 4)
	set(t, h, 7, 3, 3)
	h.Fire("daily", morning(2099, time.March, 3))

	want := "Upcoming birthdays:\n4 March: <@42>\n3 March: <@7>"
	if got := upcoming(t, h).Content; got != want {
		t.Fatalf("reply = %q\nwant %q", got, want)
	}
}

func TestUpcomingAfterTheTwentyEighthOfFebruaryInANonLeapYear(t *testing.T) {
	h := announcer(t)
	set(t, h, 42, 2, 29)
	set(t, h, 7, 3, 1)
	h.Fire("daily", morning(2099, time.February, 28))

	// 29 February was announced with the 28th.
	want := "Upcoming birthdays:\n1 March: <@7>\n29 February: <@42>"
	if got := upcoming(t, h).Content; got != want {
		t.Fatalf("reply = %q\nwant %q", got, want)
	}
}

func TestUpcomingListsAtMostTen(t *testing.T) {
	h := announcer(t)
	for n := range 12 {
		set(t, h, puffsy.ID(10+n), 5, int64(1+n))
	}
	h.Fire("daily", morning(2099, time.March, 4))

	got := upcoming(t, h).Content
	if !strings.HasSuffix(got, "\n10 May: <@19>") || strings.Count(got, "\n") != 10 {
		t.Fatalf("reply = %q, want 1 to 10 May", got)
	}
}

func TestUpcomingBeforeAnyAnnouncementStartsToday(t *testing.T) {
	h := announcer(t)
	today := h.Now().UTC()
	yesterday := today.AddDate(0, 0, -1)
	set(t, h, 7, int64(yesterday.Month()), int64(yesterday.Day()))
	set(t, h, 42, int64(today.Month()), int64(today.Day()))

	got := upcoming(t, h).Content
	if i, j := strings.Index(got, "<@42>"), strings.Index(got, "<@7>"); i < 0 || j < i {
		t.Fatalf("reply = %q, want today's <@42> before yesterday's <@7>", got)
	}
}

func TestUpcomingAfterALongGapStartsToday(t *testing.T) {
	h := announcer(t)
	h.Fire("daily", morning(2020, time.January, 1)) // the last Firing, long ago
	today := h.Now().UTC()
	yesterday := today.AddDate(0, 0, -1)
	set(t, h, 7, int64(yesterday.Month()), int64(yesterday.Day()))
	set(t, h, 42, int64(today.Month()), int64(today.Day()))

	got := upcoming(t, h).Content
	if i, j := strings.Index(got, "<@42>"), strings.Index(got, "<@7>"); i < 0 || j < i {
		t.Fatalf("reply = %q, want today's <@42> before yesterday's <@7>", got)
	}
}

func TestUpcomingWithNoBirthdays(t *testing.T) {
	h := announcer(t)

	if got := upcoming(t, h).Content; got != "Nobody has set a birthday yet. Set yours with /birthdays set." {
		t.Fatalf("reply = %q", got)
	}
}

// upcomingPage opens the Upcoming birthdays Page as a Server Admin and fails
// the test if it can't be shown.
func upcomingPage(t *testing.T, h *sdktest.Host, args ...sdktest.Arg) []puffsy.Block {
	t.Helper()
	p := h.OpenPage("upcoming", args...)
	if p.Err != nil {
		t.Fatal(p.Err)
	}
	return p.Blocks
}

// birthdayRows are the rows of the Page's table, each as "4 March <@42>",
// or nil if it has no table.
func birthdayRows(t *testing.T, blocks []puffsy.Block) []string {
	t.Helper()
	var rows []string
	for _, b := range blocks {
		if b.Table == nil {
			continue
		}
		if len(b.Table.Columns) != 2 {
			t.Fatalf("columns %q, want a birthday and a member", b.Table.Columns)
		}
		for _, r := range b.Table.Rows {
			day, member := r.Cells[0], r.Cells[1]
			if day.Kind != puffsy.CellText || member.Kind != puffsy.CellMember {
				t.Fatalf("row %+v, want a text cell and a member cell", r)
			}
			rows = append(rows, day.Text+" "+puffsy.Mention(puffsy.ID(member.ID)))
		}
	}
	return rows
}

// paragraphs is the text of each heading and paragraph of blocks.
func paragraphs(blocks []puffsy.Block) []string {
	var out []string
	for _, b := range blocks {
		if b.Text == nil {
			continue
		}
		var s string
		for _, span := range b.Text.Spans {
			s += span.Text
		}
		out = append(out, s)
	}
	return out
}

func TestTheUpcomingPageListsTheBirthdaysNotYetAnnouncedInOrder(t *testing.T) {
	h := announcer(t)
	set(t, h, 42, 3, 4)
	set(t, h, 7, 3, 5)
	set(t, h, 9, 1, 2)
	set(t, h, 8, 12, 31)
	set(t, h, 6, 3, 5)
	h.Fire("daily", morning(2099, time.March, 4))

	got := birthdayRows(t, upcomingPage(t, h, sdktest.AsViewer(3)))

	want := []string{"5 March <@6>", "5 March <@7>", "31 December <@8>", "2 January <@9>", "4 March <@42>"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("rows %q\nwant %q", got, want)
	}
}

func TestTheUpcomingPageBeforeAnyAnnouncementStartsTodayByPuffsysClock(t *testing.T) {
	h := announcer(t)
	h.TimePasses(40 * 24 * time.Hour)
	today := h.Now().UTC()
	yesterday := today.AddDate(0, 0, -1)
	set(t, h, 7, int64(yesterday.Month()), int64(yesterday.Day()))
	set(t, h, 42, int64(today.Month()), int64(today.Day()))

	got := birthdayRows(t, upcomingPage(t, h))

	if len(got) != 2 || !strings.HasSuffix(got[0], "<@42>") || !strings.HasSuffix(got[1], "<@7>") {
		t.Fatalf("rows %q, want today's <@42> before yesterday's <@7>", got)
	}
}

func TestTheUpcomingPageWithNoBirthdaysSaysHowToSetOne(t *testing.T) {
	h := announcer(t)

	blocks := upcomingPage(t, h)

	if rows := birthdayRows(t, blocks); rows != nil {
		t.Fatalf("rows %q, want none", rows)
	}
	want := "Nobody has set a birthday yet. Members set theirs with /birthdays set."
	if got := paragraphs(blocks); len(got) != 1 || got[0] != want {
		t.Fatalf("text %q, want %q", got, want)
	}
}

func TestTheUpcomingPageListsTheNextHundred(t *testing.T) {
	h := announcer(t)
	for n := range 120 {
		day := time.Date(2001, time.May, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, n)
		set(t, h, puffsy.ID(1000+n), int64(day.Month()), int64(day.Day()))
	}
	h.Fire("daily", morning(2099, time.March, 4))

	blocks := upcomingPage(t, h)

	rows := birthdayRows(t, blocks)
	if len(rows) != 100 || rows[0] != "1 May <@1000>" || rows[99] != "8 August <@1099>" {
		t.Fatalf("%d rows, from %q to %q; want 1 May to 8 August", len(rows), rows[0], rows[len(rows)-1])
	}
	if got := paragraphs(blocks); len(got) != 1 || got[0] != "Showing the next 100 birthdays." {
		t.Fatalf("text %q", got)
	}
}

func TestTheUpcomingPageSaysNothingIsAnnouncedWhileTheChannelIsUnset(t *testing.T) {
	h := sdktest.New(t, Module)
	set(t, h, 42, 3, 4)

	blocks := upcomingPage(t, h)

	want := "Nothing is announced until you pick a Channel in this Module's Settings."
	if got := paragraphs(blocks); len(got) != 1 || got[0] != want {
		t.Fatalf("text %q, want %q", got, want)
	}
	if rows := birthdayRows(t, blocks); len(rows) != 1 {
		t.Fatalf("rows %q, want 42's", rows)
	}
}

func TestTheUpcomingPageShowsOnlyItsServersBirthdays(t *testing.T) {
	h := announcer(t)
	set(t, h, 42, 3, 4)
	h.Run("set", sdktest.AsMember(7, "bo"), sdktest.InServer(1), sdktest.Integer("month", 3), sdktest.Integer("day", 5))

	if rows := birthdayRows(t, upcomingPage(t, h, sdktest.InServer(1))); len(rows) != 1 || rows[0] != "5 March <@7>" {
		t.Fatalf("rows %q, want only 7's", rows)
	}
}

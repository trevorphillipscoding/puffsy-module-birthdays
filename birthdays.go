// Command birthdays is a puffsy Module that remembers members' birthdays and
// announces them each morning at 09:00 in the Server Timezone, in the
// channel a Server Admin picks. Its Page lists the upcoming birthdays for
// Server Admins on the Dashboard.
package main

import (
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/trevorphillipscoding/puffsy-sdk/puffsy"
)

// Module is this Module's manifest and handlers. puffsy reads the manifest
// from the built .wasm; the tests load the same value through sdktest.
var Module = &puffsy.Module{
	Command: puffsy.Command{
		Name:        "birthdays",
		Description: "Birthdays in this Server",
		Subcommands: []puffsy.Subcommand{{
			Name:        "set",
			Description: "Set your birthday",
			Options: []puffsy.Option{
				{Name: "month", Description: "The month, 1 to 12", Type: puffsy.Integer, Required: true},
				{Name: "day", Description: "The day of the month", Type: puffsy.Integer, Required: true},
			},
			Handler: setBirthday,
		}, {
			Name:        "remove",
			Description: "Remove your birthday",
			Handler:     removeBirthday,
		}, {
			Name:        "upcoming",
			Description: "List the next birthdays",
			Handler:     listUpcoming,
		}},
	},
	Capabilities: []puffsy.Capability{puffsy.SeeMembers, puffsy.SendMessages},
	Events:       puffsy.Events{MemberLeave: forget},
	Collections: []puffsy.Collection{{
		// birthdays holds one document per member, keyed by their ID, with
		// their birthday as date, month*100+day (304 for 4 March). No
		// birth year is stored.
		Name:         "birthdays",
		Indexes:      []puffsy.Index{{Field: "date", Type: puffsy.IntField}},
		MemberFields: []string{"member"},
	}, {
		// announced holds one document, "last", whose day is the latest
		// date the daily Schedule handled, on the Server's clock, as a
		// date (year*10000+month*100+day).
		Name: "announced",
	}},
	Settings: []puffsy.Setting{{
		Name:        "channel",
		Label:       "Channel",
		Description: "Where to announce birthdays",
		Type:        puffsy.ChannelSetting,
	}},
	Pages: []puffsy.Page{
		{Name: "upcoming", Title: "Upcoming birthdays", Handler: drawUpcoming},
	},
	Schedules: []puffsy.Schedule{
		{Name: "daily", When: puffsy.Daily(puffsy.At(9, 0)), Handler: announce},
	},
}

func setBirthday(i *puffsy.Interaction) error {
	month, _ := i.Integer("month")
	day, _ := i.Integer("day")
	b, ok := birthdayOn(month, day)
	if !ok {
		return i.ReplyEphemeral("That isn't a date. Give the month as 1 to 12 and a day that month has.")
	}
	doc := puffsy.NewDocument(i.Member.ID.String())
	doc.SetMember("member", i.Member.ID)
	doc.SetInt("date", b.key())
	if err := i.Collection("birthdays").Put(doc); err != nil {
		return err
	}
	return i.ReplyEphemeral("Your birthday is set to " + b.String() + ".")
}

func removeBirthday(i *puffsy.Interaction) error {
	birthdays := i.Collection("birthdays")
	doc, err := birthdays.Get(i.Member.ID.String())
	if err != nil {
		return err
	}
	if doc.Revision == 0 {
		return i.ReplyEphemeral("You haven't set a birthday.")
	}
	if err := birthdays.Delete(doc.ID); err != nil {
		return err
	}
	return i.ReplyEphemeral("Your birthday is removed.")
}

// forget deletes the birthday of a member who left the Server.
func forget(e *puffsy.Event, l *puffsy.MemberLeave) error {
	return e.Collection("birthdays").Delete(l.MemberID.String())
}

// announce posts the birthdays of the Firing's date, on the Server's clock,
// and records the date as handled. A duplicate Firing for a date already
// handled posts nothing.
func announce(f *puffsy.Firing) error {
	today := dateOf(f.Local)
	last, err := lastAnnounced(f.Collection("announced"))
	if err != nil || last >= today {
		return err
	}
	s, err := f.Settings()
	if err != nil {
		return err
	}
	if channel, ok := s.Channel("channel"); ok {
		docs, err := f.Collection("birthdays").Query(announcedOn(f.Local))
		if err != nil {
			return err
		}
		for _, text := range announcements(mentions(docs)) {
			if _, err := f.SendMessage(channel, text); err != nil {
				return err
			}
		}
	}
	_, err = f.Collection("announced").Update("last", func(d *puffsy.Document) error {
		if day, _ := d.Int("day"); today > date(day) {
			d.SetInt("day", int64(today))
		}
		return nil
	})
	return err
}

// date is a day of the calendar as year*10000+month*100+day, as announced
// stores it, so dates compare in calendar order.
type date int64

// dateOf is t's date on t's clock.
func dateOf(t time.Time) date {
	y, m, d := t.Date()
	return date(int64(y)*10000 + int64(m)*100 + int64(d))
}

// midnight is the start of d in UTC.
func (d date) midnight() time.Time {
	return time.Date(int(d/10000), time.Month(d/100%100), int(d%100), 0, 0, 0, 0, time.UTC)
}

// lastAnnounced is the latest date the daily Schedule handled, or 0 if it
// has handled none.
func lastAnnounced(announced *puffsy.Documents) (date, error) {
	doc, err := announced.Get("last")
	if err != nil {
		return 0, err
	}
	day, _ := doc.Int("day")
	return date(day), nil
}

// mentions are mentions of the members whose birthdays docs are.
func mentions(docs []*puffsy.Document) []string {
	out := make([]string, len(docs))
	for i, doc := range docs {
		member, _ := doc.Member("member")
		out[i] = puffsy.Mention(member)
	}
	return out
}

// maxUpcoming is the most birthdays /birthdays upcoming lists.
const maxUpcoming = 10

// nextBirthdays is the next birthdays to be announced, at most limit of
// them, in the order they will be: from the day after the last date
// announced, or from today (now, in UTC) if that's later (before the first
// announcement, or after puffsy missed some days).
func nextBirthdays(now time.Time, birthdays, announced *puffsy.Documents, limit int) ([]*puffsy.Document, error) {
	start := now.UTC()
	last, err := lastAnnounced(announced)
	if err != nil {
		return nil, err
	}
	if next := last.midnight().AddDate(0, 0, 1); last != 0 && next.After(start) {
		start = next
	}
	from := birthday{start.Month(), start.Day()}.key()
	docs, err := birthdays.Query(puffsy.ByInt("date").AtLeast(from).Limit(limit))
	if err != nil {
		return nil, err
	}
	if len(docs) < limit {
		more, err := birthdays.Query(puffsy.ByInt("date").LessThan(from).Limit(limit - len(docs)))
		if err != nil {
			return nil, err
		}
		docs = append(docs, more...)
	}
	return docs, nil
}

// listUpcoming lists the next birthdays to be announced.
func listUpcoming(i *puffsy.Interaction) error {
	docs, err := nextBirthdays(i.Now(), i.Collection("birthdays"), i.Collection("announced"), maxUpcoming)
	if err != nil {
		return err
	}
	if len(docs) == 0 {
		return i.Reply("Nobody has set a birthday yet. Set yours with /birthdays set.")
	}
	text := "Upcoming birthdays:"
	for n := 0; n < len(docs); {
		key, _ := docs[n].Int("date")
		end := n + 1
		for ; end < len(docs); end++ {
			if k, _ := docs[end].Int("date"); k != key {
				break
			}
		}
		text += "\n" + birthdayFromKey(key).String() + ": " + list(mentions(docs[n:end]))
		n = end
	}
	return i.Reply(text)
}

// maxPageRows is the most birthdays the Upcoming birthdays Page lists: the
// most rows a Page's tables hold, and the most one query returns.
const maxPageRows = 100

// drawUpcoming draws the Upcoming birthdays Page: the next birthdays to be
// announced, a row each.
func drawUpcoming(v *puffsy.PageView) ([]puffsy.Block, error) {
	s, err := v.Settings()
	if err != nil {
		return nil, err
	}
	var blocks []puffsy.Block
	if _, ok := s.Channel("channel"); !ok {
		blocks = append(blocks, puffsy.Paragraph(puffsy.Text("Nothing is announced until you pick a Channel in this Module's Settings.")))
	}
	docs, err := nextBirthdays(v.Now(), v.Collection("birthdays"), v.Collection("announced"), maxPageRows)
	if err != nil {
		return nil, err
	}
	if len(docs) == 0 {
		return append(blocks, puffsy.Paragraph(puffsy.Text("Nobody has set a birthday yet. Members set theirs with /birthdays set."))), nil
	}
	rows := make([]puffsy.TableRow, len(docs))
	for n, doc := range docs {
		key, _ := doc.Int("date")
		member, _ := doc.Member("member")
		rows[n] = puffsy.Row(puffsy.TextCell(birthdayFromKey(key).String()), puffsy.MemberCell(member))
	}
	blocks = append(blocks, puffsy.Table([]string{"Birthday", "Member"}, rows...))
	if len(docs) == maxPageRows {
		blocks = append(blocks, puffsy.Paragraph(puffsy.Text("Showing the next "+strconv.Itoa(maxPageRows)+" birthdays.")))
	}
	return blocks, nil
}

// maxMessage is the most characters Discord accepts in a message.
const maxMessage = 2000

// announcements wishes members a happy birthday in as few messages as fit
// in Discord's limit.
func announcements(members []string) []string {
	var out []string
	for len(members) > 0 {
		n := 1
		for n < len(members) && utf8.RuneCountInString(announcement(members[:n+1])) <= maxMessage {
			n++
		}
		out = append(out, announcement(members[:n]))
		members = members[n:]
	}
	return out
}

func announcement(members []string) string { return "🎂 Happy birthday " + list(members) + "!" }

// announcedOn finds the birthdays announced on day's date: that date's, and
// on 28 February in a year without a 29th, 29 February's too.
func announcedOn(day time.Time) puffsy.Query {
	_, month, d := day.Date()
	b := birthday{month, d}
	q := puffsy.ByInt("date").Equals(b.key())
	if b == (birthday{time.February, 28}) && !leap(day.Year()) {
		q = puffsy.ByInt("date").Between(b.key(), birthday{time.February, 29}.key())
	}
	return q
}

func leap(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

// list joins items as "a", "a and b" or "a, b and c".
func list(items []string) string {
	if len(items) == 1 {
		return items[0]
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

// birthday is a day of the year, with no year: 29 February is one.
type birthday struct {
	month time.Month
	day   int
}

// birthdayOn is the birthday on day of month, if some year has that date.
func birthdayOn(month, day int64) (birthday, bool) {
	if month < 1 || month > 12 || day < 1 || day > 31 {
		return birthday{}, false
	}
	b := birthday{time.Month(month), int(day)}
	// 2000 was a leap year, so it has every date a birthday can be.
	d := time.Date(2000, b.month, b.day, 0, 0, 0, 0, time.UTC)
	return b, d.Month() == b.month
}

// birthdayFromKey is the birthday stored as key.
func birthdayFromKey(key int64) birthday {
	return birthday{time.Month(key / 100), int(key % 100)}
}

// key is how the birthday is stored and indexed: month*100+day, so 304 is
// 4 March, and keys sort in calendar order.
func (b birthday) key() int64 { return int64(b.month)*100 + int64(b.day) }

// String is the birthday in words, such as "4 March".
func (b birthday) String() string { return strconv.Itoa(b.day) + " " + b.month.String() }

func init() { puffsy.Register(Module) }

// main is never called: puffsy runs the Module through its exports.
func main() {}

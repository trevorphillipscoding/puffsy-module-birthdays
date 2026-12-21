// Command birthdays is a puffsy Module that remembers members' birthdays and
// announces them each morning at 09:00 in the Server Timezone, in the
// channel a Server Admin picks.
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
		// date the daily Schedule handled, on the Server's clock, as
		// year*10000+month*100+day.
		Name: "announced",
	}},
	Settings: []puffsy.Setting{{
		Name:        "channel",
		Label:       "Channel",
		Description: "Where to announce birthdays",
		Type:        puffsy.ChannelSetting,
	}},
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
	today := dayOf(f.Local)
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
		var members []string
		for _, doc := range docs {
			member, _ := doc.Member("member")
			members = append(members, puffsy.Mention(member))
		}
		for _, text := range announcements(members) {
			if _, err := f.SendMessage(channel, text); err != nil {
				return err
			}
		}
	}
	_, err = f.Collection("announced").Update("last", func(d *puffsy.Document) error {
		if day, _ := d.Int("day"); today > day {
			d.SetInt("day", today)
		}
		return nil
	})
	return err
}

// dayOf is t's date as year*10000+month*100+day.
func dayOf(t time.Time) int64 {
	y, m, d := t.Date()
	return int64(y)*10000 + int64(m)*100 + int64(d)
}

// lastAnnounced is the latest date the daily Schedule handled, as dayOf
// gives it, or 0 if it has handled none.
func lastAnnounced(announced *puffsy.Documents) (int64, error) {
	doc, err := announced.Get("last")
	if err != nil {
		return 0, err
	}
	day, _ := doc.Int("day")
	return day, nil
}

// maxUpcoming is the most birthdays upcoming lists.
const maxUpcoming = 10

// listUpcoming lists the next birthdays to be announced, in the order they will
// be: from the day after the last date announced, or before the first
// announcement, from today in UTC.
func listUpcoming(i *puffsy.Interaction) error {
	start := time.Now().UTC()
	last, err := lastAnnounced(i.Collection("announced"))
	if err != nil {
		return err
	}
	if last != 0 {
		start = time.Date(int(last/10000), time.Month(last/100%100), int(last%100)+1, 0, 0, 0, 0, time.UTC)
	}
	from := birthday{start.Month(), start.Day()}.key()
	birthdays := i.Collection("birthdays")
	docs, err := birthdays.Query(puffsy.ByInt("date").AtLeast(from).Limit(maxUpcoming))
	if err != nil {
		return err
	}
	if len(docs) < maxUpcoming {
		more, err := birthdays.Query(puffsy.ByInt("date").LessThan(from).Limit(maxUpcoming - len(docs)))
		if err != nil {
			return err
		}
		docs = append(docs, more...)
	}
	if len(docs) == 0 {
		return i.Reply("Nobody has set a birthday yet. Set yours with /birthdays set.")
	}
	text := "Upcoming birthdays:"
	for n := 0; n < len(docs); {
		date, _ := docs[n].Int("date")
		var members []string
		for ; n < len(docs); n++ {
			if d, _ := docs[n].Int("date"); d != date {
				break
			}
			member, _ := docs[n].Member("member")
			members = append(members, puffsy.Mention(member))
		}
		text += "\n" + birthdayFromKey(date).String() + ": " + list(members)
	}
	return i.Reply(text)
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

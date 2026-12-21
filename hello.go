// Command hello is the puffsy Module template: a Module with one Command,
// /hello, whose wave subcommand waves at the channel or at someone and
// counts each member's waves in a Collection, and whose top subcommand
// lists the members with the most waves, through the Collection's index.
//
// Copy this folder to start a new Module. See the SDK's docs/getting-started.md.
package main

import (
	"strconv"

	"github.com/trevorphillipscoding/puffsy-sdk/puffsy"
)

// Module is this Module's manifest and handlers. puffsy reads the manifest
// from the built .wasm; the tests load the same value through sdktest.
var Module = &puffsy.Module{
	Command: puffsy.Command{
		Name:        "hello",
		Description: "Say hello",
		Subcommands: []puffsy.Subcommand{{
			Name:        "wave",
			Description: "Wave at the channel, or at someone",
			Options: []puffsy.Option{
				{Name: "at", Description: "Who to wave at", Type: puffsy.User},
			},
			Handler: wave,
		}, {
			Name:        "top",
			Description: "List the members who waved the most",
			Handler:     top,
		}},
	},
	Collections: []puffsy.Collection{{
		// waves holds one document per member, keyed by their ID, with
		// their wave count. The index on count lets top query by it.
		Name:    "waves",
		Indexes: []puffsy.Index{{Field: "count", Type: puffsy.IntField}},
		// member holds whose waves they are, so puffsy can forget them.
		MemberFields: []string{"member"},
	}},
}

func wave(i *puffsy.Interaction) error {
	n, err := i.Collection("waves").Increment(i.Member.ID.String(), "count", 1,
		puffsy.WithMember("member", i.Member.ID))
	if err != nil {
		return err
	}
	greeting := i.Member.Mention() + " waves hello! 👋"
	if who, ok := i.User("at"); ok {
		greeting = i.Member.Mention() + " waves at " + puffsy.Mention(who) + "! 👋"
	}
	return i.Reply(greeting + " You've waved " + times(n) + ".")
}

// top lists the five members with the most waves, most first.
func top(i *puffsy.Interaction) error {
	docs, err := i.Collection("waves").Query(puffsy.ByInt("count").Descending().Limit(5))
	if err != nil {
		return err
	}
	if len(docs) == 0 {
		return i.Reply("Nobody has waved yet. Try /hello wave!")
	}
	list := "Top wavers:"
	for n, doc := range docs {
		member, _ := doc.Member("member")
		count, _ := doc.Int("count")
		list += "\n" + strconv.Itoa(n+1) + ". " + puffsy.Mention(member) + ": " + waves(count)
	}
	return i.Reply(list)
}

func waves(n int64) string {
	if n == 1 {
		return "1 wave"
	}
	return strconv.FormatInt(n, 10) + " waves"
}

func times(n int64) string {
	if n == 1 {
		return "1 time"
	}
	return strconv.FormatInt(n, 10) + " times"
}

func init() { puffsy.Register(Module) }

// main is never called: puffsy runs the Module through its exports.
func main() {}

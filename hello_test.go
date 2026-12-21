package main

import (
	"testing"

	"github.com/trevorphillipscoding/puffsy-sdk/puffsy"
	"github.com/trevorphillipscoding/puffsy-sdk/sdktest"
)

func TestWaveWavesAtTheChannel(t *testing.T) {
	h := sdktest.New(t, Module)

	r := h.Run("wave", sdktest.AsMember(42, "ada"))

	if r.Err != nil {
		t.Fatal(r.Err)
	}
	if r.Reply != (sdktest.Reply{Content: "<@42> waves hello! 👋 You've waved 1 time."}) {
		t.Fatalf("reply = %+v", r.Reply)
	}
}

func TestWaveAtSomeone(t *testing.T) {
	h := sdktest.New(t, Module)

	r := h.Run("wave", sdktest.AsMember(42, "ada"), sdktest.User("at", 7))

	if r.Err != nil {
		t.Fatal(r.Err)
	}
	if r.Reply != (sdktest.Reply{Content: "<@42> waves at <@7>! 👋 You've waved 1 time."}) {
		t.Fatalf("reply = %+v", r.Reply)
	}
}

func TestEachMembersWavesAreCounted(t *testing.T) {
	h := sdktest.New(t, Module)

	h.Run("wave", sdktest.AsMember(42, "ada"))
	h.Run("wave", sdktest.AsMember(7, "bob"))
	h.Run("wave", sdktest.AsMember(42, "ada"), sdktest.User("at", 7))
	r := h.Run("wave", sdktest.AsMember(42, "ada"))

	if r.Reply.Content != "<@42> waves hello! 👋 You've waved 3 times." {
		t.Fatalf("ada's third wave: reply = %q (err %v)", r.Reply.Content, r.Err)
	}
	if r := h.Run("wave", sdktest.AsMember(7, "bob")); r.Reply.Content != "<@7> waves hello! 👋 You've waved 2 times." {
		t.Fatalf("bob's second wave: reply = %q (err %v)", r.Reply.Content, r.Err)
	}
}

func TestWavesAreCountedPerServer(t *testing.T) {
	h := sdktest.New(t, Module)

	h.Run("wave", sdktest.AsMember(42, "ada"), sdktest.InServer(1))
	r := h.Run("wave", sdktest.AsMember(42, "ada"), sdktest.InServer(2))

	if r.Reply.Content != "<@42> waves hello! 👋 You've waved 1 time." {
		t.Fatalf("first wave in another Server: reply = %q (err %v)", r.Reply.Content, r.Err)
	}
}

func TestWavesCarryOnFromStoredData(t *testing.T) {
	h := sdktest.New(t, Module)
	waves := puffsy.NewDocument("42")
	waves.SetMember("member", 42)
	waves.SetInt("count", 99)
	if err := h.Collection("waves").Put(waves); err != nil {
		t.Fatal(err)
	}

	r := h.Run("wave", sdktest.AsMember(42, "ada"))

	if r.Reply.Content != "<@42> waves hello! 👋 You've waved 100 times." {
		t.Fatalf("reply = %q (err %v)", r.Reply.Content, r.Err)
	}
	doc, _ := h.Collection("waves").Get("42")
	if member, ok := doc.Member("member"); !ok || member != 42 {
		t.Fatalf("the waves document's member field = %v, %v; want 42", member, ok)
	}
}

func TestTopListsTheFiveMembersWithTheMostWaves(t *testing.T) {
	h := sdktest.New(t, Module)
	for member, waves := range map[puffsy.ID]int{42: 3, 7: 1, 8: 5, 9: 2, 10: 4, 11: 6} {
		for range waves {
			h.Run("wave", sdktest.AsMember(member, "someone"))
		}
	}

	r := h.Run("top", sdktest.AsMember(7, "bob"))

	want := "Top wavers:\n" +
		"1. <@11>: 6 waves\n" +
		"2. <@8>: 5 waves\n" +
		"3. <@10>: 4 waves\n" +
		"4. <@42>: 3 waves\n" +
		"5. <@9>: 2 waves"
	if r.Err != nil || r.Reply != (sdktest.Reply{Content: want}) {
		t.Fatalf("reply = %+v (err %v)\nwant %q", r.Reply, r.Err, want)
	}
}

func TestTopCountsOneWaveAsOne(t *testing.T) {
	h := sdktest.New(t, Module)
	h.Run("wave", sdktest.AsMember(42, "ada"))

	if r := h.Run("top", sdktest.AsMember(42, "ada")); r.Reply.Content != "Top wavers:\n1. <@42>: 1 wave" {
		t.Fatalf("reply = %q (err %v)", r.Reply.Content, r.Err)
	}
}

func TestTopBeforeAnyoneWaves(t *testing.T) {
	h := sdktest.New(t, Module)

	if r := h.Run("top", sdktest.AsMember(42, "ada")); r.Reply.Content != "Nobody has waved yet. Try /hello wave!" {
		t.Fatalf("reply = %q (err %v)", r.Reply.Content, r.Err)
	}
}

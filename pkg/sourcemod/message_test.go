package sourcemod

import "testing"

func TestMessage_MatchesTheClientTheDestinationAndPartOfTheText(t *testing.T) {
	m := newMessage(1, MessageConsole, "[SM] You do not have access to this command.")

	if !m.Matches(1, MessageConsole, "do not have access") {
		t.Error("Matches(1, console, part of the text) = false, want true")
	}
	if m.Matches(2, MessageConsole, "do not have access") {
		t.Error("Matches(another client) = true, want false")
	}
	if m.Matches(1, MessageChat, "do not have access") {
		t.Error("Matches(another destination) = true, want false")
	}
	if m.Matches(1, MessageConsole, "reloaded") {
		t.Error("Matches(other text) = true, want false")
	}
}

func TestMessage_RendersTheDestinationClientAndText(t *testing.T) {
	if got, want := newMessage(3, MessageHint, "hi").String(), "hint #3: hi"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

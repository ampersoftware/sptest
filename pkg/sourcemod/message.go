package sourcemod

import (
	"strconv"
	"strings"
)

func newMessage(client int, dest MessageDest, text string) Message {
	return Message{Client: client, Dest: dest, Text: text}
}

// Message is text the plugin sent a client: PrintToChat, PrintToConsole,
// PrintCenterText, PrintHintText, ShowHudText or a command's reply.
type Message struct {
	Client int
	Dest   MessageDest
	Text   string
}

// Matches reports whether the message went to client on dest and contains text.
func (m Message) Matches(client int, dest MessageDest, text string) bool {
	return m.Client == client && m.Dest == dest && strings.Contains(m.Text, text)
}

// String renders the message for failure output, as "chat #1: text".
func (m Message) String() string {
	names := map[MessageDest]string{
		MessageChat: "chat", MessageConsole: "console", MessageCenter: "center", MessageHint: "hint", MessageHud: "hud",
	}
	return names[m.Dest] + " #" + strconv.Itoa(m.Client) + ": " + m.Text
}

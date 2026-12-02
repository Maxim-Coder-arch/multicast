package chat

import "testing"

func TestEncodeDecode(t *testing.T) {
	tests := []struct {
		name    string
		message Message
	}{
		{
			name:    "join",
			message: New(KindJoin, "Anna#4821", ""),
		},
		{
			name:    "leave",
			message: New(KindLeave, "Bob#1000", ""),
		},
		{
			name:    "message",
			message: New(KindMessage, "Anna#4821", "привет, мир"),
		},
		{
			name:    "text with pipes",
			message: New(KindMessage, "Anna#4821", "a|b|c"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			decoded, err := Decode(test.message.Encode())
			if err != nil {
				t.Fatalf("Decode() error = %v", err)
			}

			if decoded != test.message {
				t.Fatalf("Decode() = %+v, want %+v", decoded, test.message)
			}
		})
	}
}

func TestDecodeRejectsMalformed(t *testing.T) {
	inputs := []string{
		"",
		"JOIN",
		"JOIN|Anna#4821",
		"|Anna#4821|text",
		"JOIN||text",
	}

	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			if _, err := Decode([]byte(input)); err == nil {
				t.Fatalf("Decode(%q) error = nil, want error", input)
			}
		})
	}
}

func TestNick(t *testing.T) {
	tests := []struct {
		senderID string
		want     string
	}{
		{senderID: "Anna#4821", want: "Anna"},
		{senderID: "Bob", want: "Bob"},
		{senderID: "Nick#Name#1234", want: "Nick"},
	}

	for _, test := range tests {
		message := New(KindMessage, test.senderID, "")

		if got := message.Nick(); got != test.want {
			t.Fatalf("Nick() = %q, want %q", got, test.want)
		}
	}
}

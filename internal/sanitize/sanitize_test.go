package sanitize

import "testing"

func TestTextStripsEscapesAndControls(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"plain", "PROJ-42 Fix login", "PROJ-42 Fix login"},
		{"csi color", "\x1b[31mBlocked\x1b[0m issue", "Blocked issue"},
		{"osc title", "\x1b]0;evil title\x07safe text", "safe text"},
		{"osc st", "\x1b]8;;https://evil.test\x1b\\link\x1b]8;;\x1b\\", "link"},
		{"controls", "a\x00b\x07c\x7fd\nline2\tok", "abcd\nline2\tok"},
		{"empty", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Text(tc.in); got != tc.want {
				t.Fatalf("Text(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestSingleLine(t *testing.T) {
	got := SingleLine("  \x1b[1mTitle\x1b[0m\nLine2\tTail  ")
	want := "Title Line2 Tail"
	if got != want {
		t.Fatalf("SingleLine = %q, want %q", got, want)
	}
}

package main

import (
	"strings"
	"testing"
)

func TestListVariables(t *testing.T) {
	for _, tt := range []struct{ format, want string }{
		{"$HOST:${PORT}/$HOST", "HOST\nPORT\nHOST\n"},
		{"${_A1}$b$$next", "_A1\nb\nnext\n"},
		{"$1 ${2} $! ${unfinished ${bad-name} $", ""},
		{"${A:-$B}", "B\n"},
		{"plain text", ""},
	} {
		var out strings.Builder
		if err := listVariables(&out, tt.format); err != nil {
			t.Fatal(err)
		}
		if out.String() != tt.want {
			t.Errorf("listVariables(%q) = %q, want %q", tt.format, out.String(), tt.want)
		}
	}
}

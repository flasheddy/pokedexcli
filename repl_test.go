package main

import (
	"slices"
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "surrounding whitespaces",
			input: " foo bar ",
			want:  []string{"foo", "bar"},
		},
		{
			name:  "uppercases",
			input: "Foo baR",
			want:  []string{"foo", "bar"},
		},
		{
			name:  "empty",
			input: "",
			want:  []string{},
		},
		{
			name:  "only whitespaces",
			input: "    ",
			want:  []string{},
		},
		{
			name:  "no whitespace",
			input: "foobar",
			want:  []string{"foobar"},
		},
		{
			name:  "irregular whitespaces",
			input: "foo  \t\nbar",
			want:  []string{"foo", "bar"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := cleanInput(tc.input)
			if !slices.Equal(tc.want, got) {
				t.Fatalf("cleanInput(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

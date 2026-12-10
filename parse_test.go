package main

import (
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		input  string
		output []string
	}{
		{"ls", []string{"ls"}},
		{"ls -l", []string{"ls", "-l"}},
		{"ls -l | grep foo", []string{"ls", "-l", "|", "grep", "foo"}},
		{"ls $(echo \"-la\")", []string{"ls", "$(echo \"-la\")"}},
	}
	for _, test := range tests {
		output, err := parse(test.input)
		if err != nil {
			t.Errorf("parse(\"%s\") threw the following: %s", test.input, err.Error())
			return
		}
		for i := range output {
			if output[i] != test.output[i] {
				t.Errorf("parse(\"%s\")[%d] = \"%s\"; wanted \"%s\"", test.input, i, output[i], test.output[i])
				return
			}
		}
	}
}

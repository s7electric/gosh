package main

import "testing"

func TestEval(t *testing.T) {
	tests := []struct {
		input  string
		output string
	}{
		{"", ""},
		{"echo e", "e\n"},
		{"echo $(echo \"e\")", "e\n"},
	}
	for _, test := range tests {
		output, err := eval(test.input)
		if err != nil {
			t.Errorf("eval(\"%s\") threw the following: %s", test.input, err.Error())
			return
		}
		if output != test.output {
			t.Errorf("eval(\"%s\") = \"%s\"; wanted \"%s\"", test.input, output, test.output)
			return
		}
	}
}

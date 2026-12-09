package main

import (
	"errors"
	"strings"
)

func parse(input string) ([]string, error) {
	var output []string = make([]string, 0, 32)
	for i := 0; i < len(input); {
		for input[i] == ' ' {
			i++
			if i >= len(input) {
				return output, nil
			}
		}
		assert(input[i] != ' ', "input[i] == ' '")
		if input[i] == '$' {
			if c_bracket := find_matching_c_bracket(input[i+2:]); c_bracket == -1 || input[i+1] != '(' {
				return nil, errors.New("syntax error - incorrect usage of '$()'")
			} else {
				output = append(output, input[i:c_bracket+1])
				i = c_bracket + 1
			}
		} else {
			next := strings.IndexByte(input[i:], ' ')
			if next != -1 {
				output = append(output, input[i:next])
				i = next
			} else {
				output = append(output, input[i:])
				break
			}
		}
	}
	return output, nil
}

func find_matching_c_bracket(str string) int {
	var balance int = 1
	for i := 0; i < len(str); i++ {
		switch str[i] {
		case '(':
			balance++
		case ')':
			balance--
		}
		if balance == 0 {
			return i
		}
	}
	return -1
}

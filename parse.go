package main

import (
	"errors"
	"log"
	"strings"
)

const EVAL_CHR = '$'

/*
Tokenize the string into logical segments without evaluating;

	"echo $(echo e)"	=>		["echo", "$(echo e)"]
	"echo e" 			=>		["echo", "e"]
	"ls -la"			=>		["ls", "-la"]
*/
func parse(input string) ([]string, error) {
	var output []string = make([]string, 0, 16)
	for i := 0; i < len(input); {
		// consume all whitespace
		if input[i] == ' ' {
			i++
			continue
		}
		if input[i] == EVAL_CHR {
			if i+2 >= len(input) {
				return nil, errors.New("Invalid usage of $(): no ()")
			}
			if input[i+1] != '(' {
				return nil, errors.New("Invalid usage of $(): no (")
			}
			c_bracket := find_matching_c_bracket(input[i:])
			if c_bracket == -1 {
				return nil, errors.New("Invalid usage of $(): no )")
			}
			output = append(output, input[i:i+c_bracket+1])
			i += c_bracket + 1
			continue
		} else {
			next_space := strings.IndexByte(input[i:], ' ')
			if next_space == -1 {
				// we've reached the end
				output = append(output, strings.Trim(input[i:], "\n "))
				break
			} else {
				output = append(output, strings.Trim(input[i:i+next_space], "\n "))
			}
			i += next_space + 1
			continue
		}

	}
	if DEBUG {
		log.Println("#### PARSED: ", input, " => ", output)
	}
	return output, nil
}

// Given a parenthesized string, find the close bracket related to the first open bracket.
func find_matching_c_bracket(str string) int {
	i := strings.IndexByte(str, '(')
	if i == -1 {
		return -1
	}
	i++
	var balance int = 1
	for ; i < len(str); i++ {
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

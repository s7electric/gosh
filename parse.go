package main

import (
	"fmt"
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
				return nil, fmt.Errorf("Invalid usage of %c(): no ()", EVAL_CHR)
			}
			if input[i+1] != '(' {
				return nil, fmt.Errorf("Invalid usage of %c(): no (", EVAL_CHR)
			}
			c_bracket := find_matching_c_bracket(input[i:])
			if c_bracket == -1 {
				return nil, fmt.Errorf("Invalid usage of %c(): no )", EVAL_CHR)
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

func parse_recursive(input string) ([]string, error) {
	// consume all whitespace
	for len(input) > 0 {
		if input[0] == ' ' {
			input = input[1:]
		} else {
			break
		}
	}
	if len(input) == 0 {
		return nil, nil
	}
	var tok string
	var tok_end int
	if input[0] == EVAL_CHR {
		if len(input) <= 2 {
			return nil, fmt.Errorf("Invalid usage of %c(): no ()", EVAL_CHR)
		}
		if input[1] != '(' {
			return nil, fmt.Errorf("Invalid usage of %c(): no (", EVAL_CHR)
		}
		if c_bracket := find_matching_c_bracket(input); c_bracket == -1 {
			return nil, fmt.Errorf("Invalid usage of %c(): no )", EVAL_CHR)
		} else {
			tok_end = c_bracket
			tok = input[0 : tok_end+1]
		}
	} else {
		next_space := strings.IndexByte(input, ' ')
		if next_space == -1 {
			// we've consumed the entire input
			tok = strings.Trim(input, "\n ")
		} else {
			tok = strings.Trim(input[0:next_space+1], "\n ")
		}
		tok_end = next_space
	}

	var output []string
	var err_return error
	// base case: one token left
	if tok_end == -1 {
		output = []string{tok}
		err_return = nil
	} else {
		// recursive case:
		remaining_toks, err := parse_recursive(input[tok_end+1:])
		if err != nil {
			output = nil
			err_return = err
		}
		if remaining_toks == nil {
			output = []string{tok}
			err_return = nil
		} else {
			output = append([]string{tok}, remaining_toks...)
			err_return = nil
		}
	}

	if DEBUG {
		log.Println("#### RECURSIVE PARSED: ", input, " => ", output)
	}
	return output, err_return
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

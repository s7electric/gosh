package main

import (
	"bytes"
	"io"
	"log"
	"os/exec"
)

func eval(input string) (string, error) {
	tokens, err := parse(input)
	if err != nil {
		return "", err
	}
	// pass over for sub-evaluations
	for i := 0; i < len(tokens); i++ {
		if tokens[i][0] == '$' {
			eval_result, err := eval(tokens[i][2:(len(tokens[i]) - 1)])
			if err != nil {
				return "", err
			}
			parsed_result, err := parse(eval_result)
			if err != nil {
				return "", err
			}
			tokens = append(append(tokens[0:i], parsed_result...), tokens[i+1:]...)
		}
	}
	log.Println("#### EVALUATING: ")
	for _, tok := range tokens {
		log.Println(tok)
	}

	// create job queue
	job_queue := make([]*exec.Cmd, 0, 4)
	argv_buffer := make([]string, 0, 4)
	for i := 0; i < len(tokens); i++ {
		// FIX THIS
		switch tokens[i] {
		case "|":
			job_queue = append(job_queue, exec.Command(argv_buffer[0], argv_buffer[1:]...))
			argv_buffer = argv_buffer[:0]
		// case "<":

		// case ">":

		default:
			argv_buffer = append(argv_buffer, tokens[i])
		}
	}
	job_queue = append(job_queue, exec.Command(argv_buffer[0], argv_buffer[1:]...))
	for _, job := range job_queue {
		log.Println(job.Path, " with args ", job.Args[1:])
	}

	// assemble pipes
	for i := 1; i < len(job_queue); i++ {
		p0, p1 := io.Pipe()
		job_queue[i-1].Stdout = p1
		job_queue[i].Stdin = p0
	}
	buf := bytes.NewBuffer(make([]byte, 0, 256))
	job_queue[len(job_queue)-1].Stdout = buf
	// execute job queue
	for i := 0; i < len(job_queue); i++ {
		err := job_queue[i].Start()
		if err != nil {
			return "", err
		}
	}
	for i := 0; i < len(job_queue); i++ {
		err = job_queue[i].Wait()
		if err != nil {
			return "", err
		}
	}
	return buf.String(), nil
}

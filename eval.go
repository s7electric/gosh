package main

import (
	"io"
	"log"
	"os"
	"os/exec"
)

func eval(input string) (string, error) {
	tokens, err := parse(input)
	if err != nil {
		return "", err
	}
	if len(tokens) == 0 {
		return "", nil
	}
	// pass over for sub-evaluations
	for i := 0; i < len(tokens); i++ {
		if tokens[i][0] == EVAL_CHR {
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
	if DEBUG {
		log.Println("#### EVALUATING: ")
		for _, job := range job_queue {
			log.Println(job.Path, " with args ", job.Args[1:])
		}
	}

	// assemble pipes
	for i := 0; i < len(job_queue)-1; i++ {
		job_queue[i].Stderr = os.Stderr
		out, err := job_queue[i].StdoutPipe()
		if err != nil {
			return "", err
		}
		job_queue[i+1].Stdin = out
	}
	final_pipe, err := job_queue[len(job_queue)-1].StdoutPipe()
	if err != nil {
		return "", err
	}
	job_queue[len(job_queue)-1].Stderr = os.Stderr
	// execute job queue
	for i := 0; i < len(job_queue); i++ {
		err := job_queue[i].Start()
		if err != nil {
			return "", err
		}
	}
	for i := 0; i < len(job_queue)-1; i++ {
		err = job_queue[i].Wait()
		if err != nil {
			return "", err
		}
	}
	buf, err := io.ReadAll(final_pipe)
	if err != nil {
		return "", err
	}
	err = job_queue[len(job_queue)-1].Wait()
	if err != nil {
		return "", err
	}
	if DEBUG {
		log.Println("#### LAST JOB EXITED; bytes read: ", len(buf))
	}
	return string(buf), nil
}

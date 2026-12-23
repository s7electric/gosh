package main

import (
	"os"
	"os/exec"
)

// Operator enum
const (
	IN = iota
	OUT
	PIPE
)

// ls -la | grep c 		==>	PIPE(COMMAND(ls, -la), COMMAND(grep, c))
// ls -la > list.txt	==>	FOUT(COMMAND(ls, -la), FILE(list.txt))
// cmd1 < file1 | cmd2 > file2	==>	PIPE(FIN(COMMAND(cmd1), FILE(file1)), FOUT(COMMAND(cmd2), FILE(file2)))
// cmd1 | cmd2 | cmd3	==>	PIPE(PIPE(COMMAND(cmd1), COMMAND(cmd2)), COMMAND(cmd3))
/*
PIPE(COMMAND,COMMAND)
FOUT(COMMAND, FILE)
FIN(COMMAND, FILE)
*/

type Command interface {
	val() []byte
}
type File interface {
	fd() int
}
type StdinAvailable interface {
	Command
}
type StdoutAvailable interface {
	Command
}
type StdinoutAvailable interface {
	StdinAvailable
	StdoutAvailable
}

type _command exec.Cmd
type _file os.File
type OutOpt struct {
	StdinAvailable

	cmd     Command
	outFile File
}
type InOpt struct {
	StdoutAvailable

	cmd    Command
	inFile File
}
type PipeOptInAvailable struct {
	StdinAvailable

	left  StdinoutAvailable
	right StdinAvailable
}
type PipeOptOutAvailable struct {
	StdoutAvailable

	left  StdoutAvailable
	right StdinoutAvailable
}

func (c _command) val() []byte {
	// not exec() yet
	return nil
}

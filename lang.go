package main

import "os/exec"

// Operators
const (
	RAB = iota
	LAB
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

// type ast interface {
// 	left() *ast
// 	right() *ast
// }

type Command interface {
	val() []byte
}

type File struct {
	Command
	name string
}

type _command exec.Cmd

func (c _command) val() []byte {
	// exec()
	return nil
}

type StdinAvailable interface {
}
type StdoutAvailable interface {
}
type OutOpt struct {
	Command
	StdinAvailable

	cmd     Command
	outFile File
}
type InOpt struct {
	Command
	StdoutAvailable

	cmd    Command
	inFile File
}

type PipeOpt struct {
	Command

	left  StdoutAvailable
	right StdinAvailable
}

// type PipeOpt struct {
// 	expr
// 	left  Command
// 	right Command
// }

// type OutOpt struct {
// 	expr
// 	cmd     Command
// 	outFile File
// }

// type InOpt struct {
// 	expr
// 	cmd    Command
// 	inFile File
// }

// func (c Command) val() []byte {
// 	// exec()
// 	return nil
// }

// func (p PipeOpt) val() []byte {
// 	//?
// 	return nil
// }

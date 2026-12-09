package main

import (
	"fmt"
	"log"
	"os"
	"os/user"
	"strconv"
)

func assert(expr bool, str string) {
	if !expr {
		panic(str)
	}

}

func main() {
	var stop bool
	for !stop {
		working_dir, err := os.Getwd()
		if err != nil {
			log.Fatal("getcwd: %w", err)
		}
		cur_user, err := user.LookupId(strconv.Itoa(os.Getuid()))
		if err != nil {
			log.Fatal("userid: %w", err)
		}
		hostname, err := os.Hostname()
		if err != nil {
			log.Fatal("hostname: %w", err)
		}
		fmt.Printf("%s@%s:%s?> ", cur_user.Name, hostname, working_dir)
		var input string
		fmt.Scanln(&input)
		// result, err := eval(input)
		result, err := input, nil
		if err != nil {
			log.Fatal("%w", err)
		} else {
			fmt.Println(result)
		}
	}
}

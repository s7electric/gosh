package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"os/user"
	"strconv"
)

var DEBUG bool

func assert(expr bool, str string) {
	if !expr {
		panic(str)
	}
}

func main() {
	debug_ptr := flag.Bool("v", false, "enable verbose output")
	flag.Parse()
	DEBUG = *debug_ptr
	var stop bool
	for !stop {
		if DEBUG {
			log.Println("#### TOP OF LOOP")
		}
		working_dir, err := os.Getwd()
		if err != nil {
			log.Fatal("getcwd: ", err.Error())
		}
		cur_user, err := user.LookupId(strconv.Itoa(os.Getuid()))
		if err != nil {
			log.Fatal("userid: ", err.Error())
		}
		hostname, err := os.Hostname()
		if err != nil {
			log.Fatal("hostname: ", err.Error())
		}
		fmt.Printf("%s@%s:%s?> ", cur_user.Name, hostname, working_dir)
		var input string
		sc := bufio.NewScanner(os.Stdin)
		sc.Scan()
		if err = sc.Err(); err != nil {
			log.Fatal("scanner: ", err.Error())
		}
		input = sc.Text()
		if DEBUG {
			log.Println("#### SCANNED: ", input)
		}
		result, err := eval(input)
		if err != nil {
			log.Fatal(err.Error())
		}
		fmt.Println(result)

	}
}

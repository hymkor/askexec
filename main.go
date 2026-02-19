package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func askExec(cmdline string) error {
	sc := bufio.NewScanner(os.Stdin)
	fmt.Println("$", cmdline)
	for {
		fmt.Print("[Y]es: execute, [N]o: skip, [Q]uit ? ")
		if !sc.Scan() {
			break
		}
		ans := strings.TrimSpace(sc.Text())
		if strings.EqualFold(ans, "q") {
			fmt.Println("-> Quit")
			return io.EOF
		}
		if strings.EqualFold(ans, "n") {
			fmt.Println("-> Skip")
			return nil
		}
		if strings.EqualFold(ans, "y") {
			fmt.Println("-> Exec")
			cmd := newShell(cmdline)
			return cmd.Run()
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	return io.EOF
}

var (
	flagQuote = flag.Bool("q", false, "Replace single quotations to double quotations")
)

func mains(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("Usage: %s \"COMMAND-LINE\"", os.Args[0])
	}
	arg := args[0]
	if *flagQuote {
		arg = strings.ReplaceAll(arg, `'`, `"`)
	}
	return askExec(arg)
}

func main() {
	flag.Parse()
	if err := mains(flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}

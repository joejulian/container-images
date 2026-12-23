package main

import (
	"fmt"
	"os"
	"syscall"
)

func main() {
	args := os.Args[1:]
	if len(args) >= 3 && args[0] == "sh" && args[1] == "-lc" && args[2] == "cat /plugin-version" {
		version, err := os.ReadFile("/plugin-version")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		_, _ = os.Stdout.Write(version)
		return
	}
	if len(args) > 0 && args[0] == "sh" {
		fmt.Fprintln(os.Stderr, "unsupported shell command")
		os.Exit(2)
	}

	managerArgs := append([]string{"/manager.bin"}, args...)
	if err := syscall.Exec("/manager.bin", managerArgs, os.Environ()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(127)
	}
}

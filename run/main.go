package main

import (
	"fmt"

	repl "github.com/ESilva15/ESgoRepl"
)

func main() {
	r := repl.NewREPL(repl.REPLCfg{
		PS1: "\rESDI > ",
	})

	discoverDevicesREPLCmd := repl.Command{
		Name:  "discover",
		Usage: "discovers connected devices",
		Action: func(r *repl.REPL, args []string) error {
			fmt.Println("Yup, nothing!")
			return nil
		},
	}

	listDevicesREPLCmd := repl.Command{
		Name:  "list",
		Usage: "lists connected devices",
		Action: func(r *repl.REPL, args []string) error {
			fmt.Println("Nothing!")
			return nil
		},
	}

	r.RegisterCMD(discoverDevicesREPLCmd)
	r.RegisterCMD(listDevicesREPLCmd)

	r.Start()
	r.Close()
}

package main

import (
	"fmt"
	"os"

	"github.com/ipinfo/cli/lib/complete"
	"github.com/ipinfo/cli/lib/complete/predict"
	"github.com/spf13/pflag"
)

var completionsLogout = &complete.Command{
	Flags: map[string]complete.Predictor{
		"-h":     predict.Nothing,
		"--help": predict.Nothing,
	},
}

func printHelpLogout() {
	fmt.Printf(
		`Usage: %s logout [<opts>]

Options:
  --help, -h
    show help.
`, progBase)
}

func cmdLogout() error {
	pflag.BoolVarP(&fHelp, "help", "h", false, "show help.")
	pflag.Parse()

	if fHelp {
		printHelpLogout()
		return nil
	}

	envSet := os.Getenv(tokenEnvVar) != ""

	// checks if not logged in.
	if storedTokenSource() == tokenSourceNone {
		if envSet {
			fmt.Printf("not logged in; the token in %s is used instead, unset it to stop using it\n", tokenEnvVar)
			return nil
		}
		fmt.Println("not logged in")
		return nil
	}

	if err := deleteToken(); err != nil {
		return err
	}

	fmt.Println("logged out")
	if envSet {
		fmt.Printf("the token in %s is still used, unset it to stop using it\n", tokenEnvVar)
	}

	return nil
}

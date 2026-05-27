package main

import (
	"fmt"
	"os"

	"github.com/urfave/cli/v2"
)

func main() {
	app := &cli.App{
		Name:      "goref",
		Usage:     "Show documentation for Go symbols",
		UsageText: "goref [options] <symbol>",
		Description: `Show documentation for Go symbols in the current module and its dependencies.

goref resolves short package names (as declared in source) to their full import
paths using the nearest go.mod file, then displays docs, location, signature,
and source for the requested symbol.

Examples:
   goref fmt.Println
   goref http.Server
   goref json.Decoder`,
		Action: run,
	}

	if err := app.Run(os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(c *cli.Context) error {
	if c.NArg() == 0 {
		return cli.ShowAppHelp(c)
	}

	query := c.Args().First()

	moduleDir, err := findModuleDir(".")
	if err != nil {
		return err
	}

	results, err := resolveSymbol(moduleDir, query)
	if err != nil {
		return err
	}

	for i, r := range results {
		if i > 0 {
			fmt.Println()
		}
		printSymbol(r)
	}
	return nil
}

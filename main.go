package main

import (
	"context"
	"log"
	"os"

	"github.com/davecgh/go-spew/spew"
	"github.com/jerr3n/hyacinth/internal/lexer"
	"github.com/urfave/cli/v3"
)

func main() {
	cfg := spew.ConfigState{
		DisablePointerAddresses: true,
		Indent:                  "	",
		DisableCapacities:       true,
	}

	cmd := &cli.Command{
		Name: "hyacinth",
		Arguments: []cli.Argument{
			&cli.StringArg{
				Name: "name",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			name := cmd.StringArg("name")
			data, err := os.ReadFile(name)
			if err != nil {
				return err
			}
			cfg.Dump(lexer.Lex(data))
			return nil
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}

}

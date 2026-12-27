package main

import (
	"code"
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/urfave/cli/v3"
)

func main() {
	cmd := cli.Command{
		Name:  "gendiff",
		Usage: "Compares two configuration files and shows a difference.",
		Arguments: []cli.Argument{
			&cli.StringArg{
				Name:     "file1",
				Required: true,
			},
			&cli.StringArg{
				Name:     "file2",
				Required: true,
			},
		},
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:        "format",
				Aliases:     []string{"f"},
				Value:       "stylish",
				Usage:       "output format",
				DefaultText: "stylish",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			format := cmd.String("format")

			filepath1, err := filepath.Abs(cmd.StringArg("file1"))
			if err != nil {
				return err
			}

			filepath2, err := filepath.Abs(cmd.StringArg("file2"))
			if err != nil {
				return err
			}

			res, err := code.GenDiff(format, filepath1, filepath2)
			if err != nil {
				return err
			}

			fmt.Println(res)

			return nil
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}

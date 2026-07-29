package main

import (
	"context"
	"fmt"
	"os"

	"github.com/innoai-tech/infra/pkg/cli"
)

var App = cli.NewApp("devkit", "devel")

func main() {
	if err := cli.Execute(context.Background(), App, os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
}

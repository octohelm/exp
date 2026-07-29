package main

import (
	"github.com/innoai-tech/infra/pkg/cli"
	"github.com/innoai-tech/infra/pkg/otel"
	"github.com/octohelm/gengo/pkg/format"
)

func init() {
	c := cli.AddTo(App, &Fmt{})

	c.List = true
	c.Write = true
}

type Fmt struct {
	cli.C
	otel.Otel

	format.Project
}

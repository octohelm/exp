package main

import (
	"context"

	"github.com/innoai-tech/infra/pkg/cli"
	"github.com/innoai-tech/infra/pkg/otel"
	"github.com/octohelm/gengo/pkg/agentskill"
)

func init() {
	cli.AddTo(App, &SkillsInstall{})
}

type SkillsInstall struct {
	cli.C `name:"skills-install"`
	otel.Otel

	SkillsInstaller
}

type SkillsInstaller struct{}

func (g *SkillsInstaller) Run(ctx context.Context) error {
	return (&agentskill.Installer{}).Install(ctx)
}

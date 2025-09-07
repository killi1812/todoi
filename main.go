package main

import (
	"context"
	"flag"
	"os"

	"github.com/google/subcommands"
	"github.com/killi1812/todoi/app"
	"github.com/killi1812/todoi/cmd/add"
	"github.com/killi1812/todoi/cmd/version"
)

func init() {
	app.Setup()

	subcommands.Register(subcommands.HelpCommand(), "")
	subcommands.Register(&version.VersionCmd{}, "")
	subcommands.Register(&add.AddCmd{}, "")

	flag.Parse()
}

func main() {
	ctx := context.Background()
	os.Exit(int(subcommands.Execute(ctx)))
}

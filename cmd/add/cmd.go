package add

import (
	"context"
	"flag"

	"github.com/google/subcommands"
	"go.uber.org/zap"
)

type AddCmd struct {
	startLine  int
	endLine    int
	message    string
	pathToFile string
}

// Execute implements subcommands.Command.
func (a *AddCmd) Execute(ctx context.Context, f *flag.FlagSet, args ...any) subcommands.ExitStatus {

	if len(f.Args()) != 1 {
		zap.S().Errorf("No arguments for path to file")
		return subcommands.ExitUsageError
	}

	a.pathToFile = f.Args()[0]

	zap.S().Debugf("startLine = %d", a.startLine)
	zap.S().Debugf("endLine = %d", a.endLine)
	zap.S().Debugf("message = %s", a.message)
	zap.S().Debugf("pathToFile = %s", a.pathToFile)

	return subcommands.ExitSuccess
}

// Name implements subcommands.Command.
func (a *AddCmd) Name() string {
	return "add"
}

// SetFlags implements subcommands.Command.
func (a *AddCmd) SetFlags(f *flag.FlagSet) {
	f.StringVar(&a.message, "message", "", "Provide a message for a todo")
	f.StringVar(&a.message, "m", "", "Provide a message for a todo")

	f.IntVar(&a.startLine, "start-line", 0, "Provide a starting line number for todo")
	f.IntVar(&a.startLine, "s", 0, "Provide a starting line number for todo")

	f.IntVar(&a.endLine, "end-line", 0, "Provide a end line number for todo")
	f.IntVar(&a.endLine, "e", 0, "Provide a starting line number for todo")
}

// Synopsis implements subcommands.Command.
func (a *AddCmd) Synopsis() string {
	return "Add a todo note"
}

// Usage implements subcommands.Command.
func (a *AddCmd) Usage() string {
	// TODO: style bette
	return `	todoi add [path/to/file]
	todoi add [path/to/file] -s [start line]
	todoi add [path/to/file] -s [start line] -e [stop line]
	todoi add [path/to/file] -s [start line] -e [stop line] -m [message]
`
}

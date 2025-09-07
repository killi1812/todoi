package add

import (
	"context"
	"flag"

	"github.com/google/subcommands"
	"github.com/killi1812/todoi/repo"
	"go.uber.org/zap"
)

type AddCmd struct {
	startLine  int
	endLine    int
	message    string
	pathToFile string

	newTodo repo.TodoItem
}

// Execute implements subcommands.Command.
func (a *AddCmd) Execute(ctx context.Context, f *flag.FlagSet, args ...any) subcommands.ExitStatus {

	if len(f.Args()) != 1 {
		zap.S().Errorf("No arguments for path to file")
		return subcommands.ExitUsageError
	}

	a.newTodo.Path = f.Args()[0]
	zap.S().Debugf("newTodo = %+v", a.newTodo)

	err := repo.Instance.Save(a.newTodo)
	if err != nil {
		zap.S().Errorf("Faled to save, err = %w", err)
		return subcommands.ExitFailure
	}

	return subcommands.ExitSuccess
}

// Name implements subcommands.Command.
func (a *AddCmd) Name() string {
	return "add"
}

// SetFlags implements subcommands.Command.
func (a *AddCmd) SetFlags(f *flag.FlagSet) {
	f.StringVar(&a.newTodo.Message, "message", "", "Provide a message for a todo")
	f.StringVar(&a.newTodo.Message, "m", "", "Provide a message for a todo")

	f.IntVar(&a.newTodo.StartLine, "start-line", 0, "Provide a starting line number for todo")
	f.IntVar(&a.newTodo.StartLine, "s", 0, "Provide a starting line number for todo")

	f.IntVar(&a.newTodo.EndLine, "end-line", 0, "Provide a end line number for todo")
	f.IntVar(&a.newTodo.EndLine, "e", 0, "Provide a starting line number for todo")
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

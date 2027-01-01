package main

import (
	"context"
	"fmt"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/rouri404/gh-tui/internal/demo"
	"github.com/rouri404/gh-tui/internal/domain"
	"github.com/rouri404/gh-tui/internal/github"
	"github.com/rouri404/gh-tui/internal/ui"
	"github.com/spf13/cobra"
)

func main() {
	if err := newRootCommand().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func newRootCommand() *cobra.Command {
	var demoMode bool
	root := &cobra.Command{
		Use:           "gh-tui",
		Short:         "A terminal queue for your GitHub work",
		SilenceUsage:  true,
		SilenceErrors: true,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
		RunE: func(command *cobra.Command, _ []string) error {
			if !isTerminal(os.Stdin) || !isTerminal(os.Stdout) {
				return fmt.Errorf("gh-tui requires an interactive terminal")
			}
			var items []domain.QueueItem
			if demoMode {
				items = demo.Queue()
			} else {
				fmt.Fprintln(command.ErrOrStderr(), "Reading your queue with gh...")
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()
				var err error
				if items, err = github.Queue(ctx, github.CLI, time.Now()); err != nil {
					return err
				}
				if len(items) == 0 {
					fmt.Fprintln(command.OutOrStdout(), "Nothing needs you right now.")
					return nil
				}
			}
			model := ui.NewModel(items)
			if !demoMode {
				model = model.WithOpener(github.Open)
			}
			program := tea.NewProgram(model)
			_, err := program.Run()
			return err
		},
	}
	root.Flags().BoolVar(&demoMode, "demo", false, "run with offline sample data instead of your GitHub queue")
	return root
}

func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

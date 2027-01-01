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
			if demoMode {
				_, err := tea.NewProgram(ui.NewModel(demo.Queue())).Run()
				return err
			}
			model := ui.NewModel(nil).WithLoader(func() ([]domain.QueueItem, error) {
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()
				return github.Queue(ctx, github.CLI, time.Now())
			}).WithOpener(github.Open).WithWriter(func(action domain.Action, item domain.QueueItem, body string) error {
				return github.Write(github.CLI, action, item, body)
			})
			final, err := tea.NewProgram(model).Run()
			if err != nil {
				return err
			}
			if result, ok := final.(ui.Model); ok {
				if result.Empty() {
					fmt.Fprintln(command.OutOrStdout(), "Nothing needs you right now.")
				}
				return result.Err()
			}
			return nil
		},
	}
	root.Flags().BoolVar(&demoMode, "demo", false, "run with offline sample data instead of your GitHub queue")
	return root
}

func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

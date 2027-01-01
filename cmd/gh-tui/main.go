package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/rouri404/gh-tui/internal/demo"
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
		Short:         "An offline terminal queue demo",
		SilenceUsage:  true,
		SilenceErrors: true,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
		RunE: func(_ *cobra.Command, _ []string) error {
			if !demoMode {
				return fmt.Errorf("this build is an offline demo; run `gh-tui --demo`")
			}
			if !isTerminal(os.Stdin) || !isTerminal(os.Stdout) {
				return fmt.Errorf("gh-tui demo requires an interactive terminal")
			}
			program := tea.NewProgram(ui.NewModel(demo.Queue()))
			_, err := program.Run()
			return err
		},
	}
	root.Flags().BoolVar(&demoMode, "demo", false, "run with offline sample data")
	return root
}

func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

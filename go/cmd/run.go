package cmd

import (
	"strings"

	"github.com/r14r/ollama-cli/internal/compose"
	"github.com/r14r/ollama-cli/internal/models"
	"github.com/spf13/cobra"
)

var runModel string

var runCmd = &cobra.Command{
	Use:          "run <PROMPT> --model <model>",
	Short:        "Run a prompt against a model",
	Args:         cobra.MinimumNArgs(1),
	SilenceUsage: true,
	// let ollama's own run flags (e.g. --verbose) through
	FParseErrWhitelist: cobra.FParseErrWhitelist{UnknownFlags: true},
	RunE: func(cmd *cobra.Command, args []string) error {
		// ponytail: no --model = old pass-through form `run <model> [prompt]`
		if runModel == "" {
			return proxyToOllama(append([]string{"run"}, args...))
		}
		if err := models.EnsureModelPulled(runModel); err != nil {
			return err
		}
		return compose.ComposeExec([]string{"ollama", "run", runModel, strings.Join(args, " ")})
	},
}

func init() {
	runCmd.Flags().StringVarP(&runModel, "model", "m", "", "Model to run the prompt with")
}

package create

import (
	"github.com/go-logr/logr"
	"github.com/spf13/cobra"
)

func NewCreateCommand(log logr.Logger) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new kantra project",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}

	cmd.AddCommand(NewStarterCommand(log))

	return cmd
}

package commands

import "github.com/spf13/cobra"

type Cmd interface {
	GetCmd() *cobra.Command
	Init()
	Run(cmd *cobra.Command, args []string)
}

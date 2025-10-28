package main

import (
	"log"

	"github.com/matiaet98/arcctl/cmd/commands"

	"github.com/spf13/cobra"
)

var arcCmd = &cobra.Command{
	Use:   "arcctl",
	Short: "My own pf cli",
}

func main() {
	cmds := []commands.Cmd{}
	cmds = append(cmds,
		&commands.PortForwardCmd{},
	)

	for _, c := range cmds {
		c.Init()
		arcCmd.AddCommand(c.GetCmd())
	}

	if err := arcCmd.Execute(); err != nil {
		log.Fatalln(err.Error())
	}
}

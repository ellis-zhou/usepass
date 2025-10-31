package cmd

import (
	"fmt"

	"github.com/ellis-zhou/usepass/app"
	"github.com/spf13/cobra"
)

var (
	scpRecursive bool
	scpSource    string
	scpTarget    string
	scpPort      int
)
var scpCmd = &cobra.Command{
	Use:              "scp -r source ... target --port <port>",
	Short:            "Use passwords to scp non-interactively",
	TraverseChildren: true,
	Run: func(cmd *cobra.Command, args []string) {
		scpSource = args[0]
		scpTarget = args[1]
		if err := app.RunScp(password, scpSource, scpTarget, scpPort, scpRecursive); err != nil {
			fmt.Println(err.Error())
			return
		}
	},
}

func init() {
	scpCmd.ArgAliases = []string{"source", "target"}
	scpCmd.Flags().BoolVarP(&scpRecursive, "recursive", "r", false, "recursively copy entire directories")
	scpCmd.Flags().IntVarP(&scpPort, "port", "p", 22, "scp port to connect to")
}

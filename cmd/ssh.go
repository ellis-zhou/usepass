package cmd

import (
	"fmt"

	"github.com/ellis-zhou/usepass/app"
	"github.com/spf13/cobra"
)

var (
	sshURL  string
	sshPort int
	sshCode string
)

var sshCmd = &cobra.Command{
	Use:              "ssh destination --port <port> [command [arguments ...]]",
	Short:            "Use passwords to ssh non-interactively",
	TraverseChildren: true,
	Run: func(cmd *cobra.Command, args []string) {
		sshURL = args[0]
		sshCode = args[1]
		if err := app.RunSsh(password, sshURL, sshPort, sshCode); err != nil {
			fmt.Println(err.Error())
			return
		}
	},
}

func init() {
	sshCmd.ArgAliases = []string{"destination"}
	sshCmd.Flags().IntVarP(&sshPort, "port", "p", 22, "ssh port to connect to")
}

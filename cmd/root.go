package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
)

var (
	password string
	useEnv   bool
	timeout  time.Duration
)

var rootCmd = &cobra.Command{
	Use:              "usepass {--password <password> | --env} [--timeout <timeout>] command",
	Example:          "usepass --password mypassword ssh user@host uname -a",
	Short:            "Use passwords to commands non-interactively",
	TraverseChildren: true,
	Run: func(cmd *cobra.Command, args []string) {
		if cmd.Name() == "usepass" {
			fmt.Println("You must specify a command\n" + cmd.UseLine())
			return
		}

		if useEnv {
			password = os.Getenv("SSHPASS")
		}
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().StringVar(&password, "password", "", "plaintext password")
	rootCmd.Flags().BoolVar(&useEnv, "env", false, "use value of $SSHPASS environment variable as password")
	rootCmd.Flags().DurationVar(&timeout, "timeout", time.Second*10, "timeout length to wait for prompt/confirmation")
	rootCmd.AddCommand(sshCmd)
	rootCmd.AddCommand(scpCmd)
}

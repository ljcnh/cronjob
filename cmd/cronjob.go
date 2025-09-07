package cmd

import (
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func init() {
	rootCmd.AddCommand(cronjobCmd)
}

var cronjobCmd = &cobra.Command{
	Use:   "cronjob",
	Short: "run a cronjob",
	PreRunE: func(cmd *cobra.Command, args []string) error {
		return viper.BindPFlags(cmd.LocalFlags())
	},
	Run: func(cmd *cobra.Command, args []string) {
	},
}

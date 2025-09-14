package cmd

import (
	"github.com/ljcnh/cronjob/internal/api"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func init() {
	rootCmd.AddCommand(cronjobCmd)
}

var cronjobCmd = &cobra.Command{
	Use:   "api",
	Short: "run a cronjob api server",
	PreRunE: func(cmd *cobra.Command, args []string) error {
		return viper.BindPFlags(cmd.LocalFlags())
	},
	Run: func(cmd *cobra.Command, args []string) {
		api.InitServerAndStart(cfgFile)
	},
}

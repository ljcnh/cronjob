package cmd

import (
	"github.com/ljcnh/cronjob/internal/executor"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(schedulerCmd)
}

var schedulerCmd = &cobra.Command{
	Use:   "executor",
	Short: "启动执行器",
	Run: func(cmd *cobra.Command, args []string) {
		executor.InitExecutorAndStart(cfgFile)
	},
}

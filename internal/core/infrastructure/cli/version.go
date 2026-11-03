package cli

import (
	"runtime"

	"github.com/spf13/cobra"
	"github.com/xvq/go-template/internal/core/infrastructure/buildinfo"
)

func newVersion() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "查看程序版本与构建信息",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.Printf("Version:    %s\nCommit:     %s\nBuild time: %s\nGo version: %s\n", buildinfo.Version, buildinfo.Commit, buildinfo.BuildTime, runtime.Version())
			return nil
		},
	}
}

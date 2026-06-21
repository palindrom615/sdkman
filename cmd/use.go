package cmd

import (
	"gitlab.com/zartc/sdkman-patched/custom_errors"
	"gitlab.com/zartc/sdkman-patched/sdk"
	"github.com/spf13/cobra"
)

// use make symbolic link named "current" to installed package.
func use(cmd *cobra.Command, args []string) error {
	store.Update(registry)
	sdk, err := sdk.GetFromVersionString(registry, sdkHome, args[0])
	if err != nil {
		return err
	}
	if !sdk.IsInstalled() {
		return custom_errors.ErrVerNotIns
	}
	return sdk.Use()
}

var useCmd = &cobra.Command{
	Use:  "use candidate@version",
	RunE: use,
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return custom_errors.ErrNoCand
		}
		return nil
	},
}

package cmd

import (
	"fmt"
	"gitlab.com/zartc/sdkman-patched/custom_errors"
	"gitlab.com/zartc/sdkman-patched/sdk"
	"github.com/spf13/cobra"
)

// Current print currently used packages
func current(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return currentAll()
	}
	return currentCandidate(args[0])
}

func currentAll() error {
	sdks := sdk.CurrentSdks(sdkHome)
	if len(sdks) == 0 {
		return custom_errors.ErrNoCurrCands
	}
	for _, s := range sdks {
		fmt.Printf("%s@%s\n", s.Candidate, s.Version)
	}
	return nil
}

func currentCandidate(candidate string) error {
	currentSdk, err := sdk.CurrentSdk(sdkHome, candidate)
	if err != nil {
		return custom_errors.ErrNoCurrSdk(candidate)

	}
	fmt.Println(currentSdk.Candidate + "@" + currentSdk.Version)
	return nil
}

var currentCmd = &cobra.Command{
	Use:     "current [candidate]",
	Aliases: []string{"c"},
	RunE:    current,
}

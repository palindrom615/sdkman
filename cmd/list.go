package cmd

import (
	"gitlab.com/zartc/sdkman-patched/api"
	"gitlab.com/zartc/sdkman-patched/custom_errors"
	"gitlab.com/zartc/sdkman-patched/sdk"
	"gitlab.com/zartc/sdkman-patched/util"
	"github.com/spf13/cobra"
)

func list(cmd *cobra.Command, args []string) error {
	store.Update(registry)
	if len(args) == 0 {
		return listAll()
	}
	return listCandidate(args[0])
}

func listAll() error {
	list, err := api.GetList(registry)
	if err == nil {
		util.Pager(list)
	}
	return err
}

func listCandidate(candidate string) error {
	if !store.HasCandidate(candidate) {
		return custom_errors.ErrNoCand
	}
	installedSdk := sdk.InstalledSdks(sdkHome, candidate)
	installedVersion := make([]string, len(installedSdk))
	for _, s := range installedSdk {
		installedVersion = append(installedVersion, s.Version)
	}
	curr, _ := sdk.CurrentSdk(sdkHome, candidate)
	list, err := api.GetVersionsList(registry, curr.Candidate, curr.Version, installedVersion)
	util.Pager(list)
	return err
}

var listCmd = &cobra.Command{
	Use:     "list [candidate]",
	Aliases: []string{"l", "ls"},
	RunE:    list,
}

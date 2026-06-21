//go:build !windows

package sdk

import "errors"

func createJunction(link, target string) error {
	return errors.New("junctions are only supported on Windows")
}

//go:build !linux

package backup

import "errors"

func publishPair(stage, target string) error {
	return errors.New("paired restore requires Linux atomic no-replace rename")
}

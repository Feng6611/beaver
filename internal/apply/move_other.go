//go:build !darwin

package apply

import "errors"

func (OSFS) Move(_, _ string) error { return errors.ErrUnsupported }

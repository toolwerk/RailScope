//go:build !windows

package tsc

import (
	"errors"

	"railscope/internal/sim"
)

func init() {
	sim.Register("tsc", func(map[string]string) (sim.Simulator, error) {
		return nil, errors.New("Train Simulator Classic runs on Windows only")
	})
}

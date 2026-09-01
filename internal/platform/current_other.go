//go:build !windows && !linux

package platform

import (
	"fmt"

	"github.com/autom8edIT/SREBrain/internal/core"
)

func Current() (core.Backend, error) {
	return nil, fmt.Errorf("no backend is available for this platform")
}

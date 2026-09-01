//go:build linux

package platform

import (
	"github.com/autom8edIT/SREBrain/backends/linux"
	"github.com/autom8edIT/SREBrain/internal/core"
)

func Current() (core.Backend, error) {
	return linux.New()
}

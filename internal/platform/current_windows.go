//go:build windows

package platform

import (
	"github.com/autom8edIT/SREBrain/backends/windows"
	"github.com/autom8edIT/SREBrain/internal/core"
)

func Current() (core.Backend, error) {
	return windows.New()
}

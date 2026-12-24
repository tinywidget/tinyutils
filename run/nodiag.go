//go:build !tinygo || !diag

package run

import "time"

func diagStart() {}

func diagTick(time.Time) {}

var diagPage any

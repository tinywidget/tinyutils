//go:build esp32p4

package run

import "github.com/tinywidget/tinywidget/backend/jc4880"

// open starts the Guition JC4880P443C, with 480x800 pixels on 4.3 inches.
func open() (board, error) { return jc4880.Open() }

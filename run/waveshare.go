//go:build esp32s3

package run

import (
	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/backend/waveshare/s3lcd35b"
)

// open starts the Waveshare ESP32-S3-Touch-LCD-3.5B, with 320x480 pixels on
// 3.5 inches.
func open() (board, error) { return s3lcd35b.Open() }

// Online is Main for an app that needs Wi-Fi or the time of day. There is no
// Wi-Fi on this board yet, so a person has to set the clock.
func Online(title string, new func() tw.Widget) { Main(title, new) }

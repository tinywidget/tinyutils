//go:build esp32s3

package run

import "github.com/tinywidget/tinywidget/backend/waveshare/s3lcd35b"

// open starts the Waveshare ESP32-S3-Touch-LCD-3.5B, with 320x480 pixels on
// 3.5 inches.
func open() (board, error) { return s3lcd35b.Open() }

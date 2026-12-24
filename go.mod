module tinyutils

go 1.27.5

require (
	github.com/hajimehoshi/ebiten/v2 v2.10.7
	github.com/tinywidget/tinywidget v0.1.0
	github.com/tinywidget/tinywidget/backend/desktop v0.0.0-00010101000000-000000000000
	github.com/tinywidget/tinywidget/backend/jc4880 v0.0.0-00010101000000-000000000000
	golang.org/x/image v0.45.0
)

require (
	github.com/ebitengine/gomobile v0.0.0-20260820040257-d11f821a26a6 // indirect
	github.com/ebitengine/hideconsole v1.0.0 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	golang.org/x/sync v0.22.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.41.0 // indirect
)

replace (
	github.com/tinywidget/tinywidget => ../tinywidget
	github.com/tinywidget/tinywidget/backend/desktop => ../tinywidget/backend/desktop
	github.com/tinywidget/tinywidget/backend/jc4880 => ../tinywidget/backend/jc4880
)

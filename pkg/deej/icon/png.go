package icon

import (
	_ "embed"
)

// PNG versions of the icons, used on Linux (the D-Bus tray implementation only decodes PNG)

//go:embed png/logo.png
var DeejLogoPNG []byte

//go:embed png/edit-config.png
var EditConfigPNG []byte

//go:embed png/refresh-sessions.png
var RefreshSessionsPNG []byte

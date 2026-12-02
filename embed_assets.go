package serveralive

import "embed"

// BuiltinImages embeds the default brand logo and background wallpaper under image/.
//
//go:embed image/*
var BuiltinImages embed.FS

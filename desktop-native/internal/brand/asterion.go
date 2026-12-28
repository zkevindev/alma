//go:build darwin && asterion

// Package brand supplies display assets only. Keep protocol and storage names stable.
package brand

import _ "embed"

const Name = "Asterion"

//go:embed avatar.png
var avatar []byte

//go:embed dock.png
var dock []byte

//go:embed tray.png
var Tray []byte

func Avatar(_ []byte) []byte { return avatar }
func Dock(_ []byte) []byte   { return dock }

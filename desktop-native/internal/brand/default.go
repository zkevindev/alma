//go:build !darwin || !asterion

package brand

const Name = "Alma"

var Tray []byte

func Avatar(original []byte) []byte { return original }
func Dock(original []byte) []byte   { return original }

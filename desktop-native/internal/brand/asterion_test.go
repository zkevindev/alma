//go:build darwin && asterion

package brand

import (
	"bytes"
	"image/png"
	"testing"
)

func TestAsterionIcons(t *testing.T) {
	for size, data := range map[int][]byte{512: Avatar(nil), 1024: Dock(nil), 36: Tray} {
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		if b := img.Bounds(); b.Dx() != size || b.Dy() != size {
			t.Fatalf("expected %d square, got %v", size, b)
		}
		if size == 36 {
			// Sample both cut-out eyes, the bridge, raised tail and gap above it.
			for _, p := range []struct {
				x, y  int
				solid bool
			}{{14, 21, false}, {22, 21, false}, {18, 21, true}, {32, 17, true}, {28, 12, false}} {
				_, _, _, alpha := img.At(p.x, p.y).RGBA()
				if (alpha > 32767) != p.solid {
					t.Errorf("spirit template pixel %d,%d has alpha %d", p.x, p.y, alpha)
				}
			}
		}
	}
}

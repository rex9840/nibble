package app

import (
	"image"

	"nibble/internal/art"
)

// iconImage is the hatchling, cropped so it fills a size x size icon. Windows
// use 128 px: a 256 px icon never reached the window on X11.
func iconImage(size int) image.Image {
	src := art.Draw(art.Look{Stage: "baby", Mood: "happy", Frame: 20})
	var box image.Rectangle // the drawn pixels
	for y := range art.Size {
		for x := range art.Size {
			if src.RGBAAt(x, y).A != 0 {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	n := max(box.Dx(), box.Dy())
	k := size / n // whole pixels only, so every art pixel is the same size
	left, top := (size-box.Dx()*k)/2, (size-box.Dy()*k)/2
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := range box.Dy() * k {
		for x := range box.Dx() * k {
			out.SetRGBA(left+x, top+y, src.RGBAAt(box.Min.X+x/k, box.Min.Y+y/k))
		}
	}
	return out
}

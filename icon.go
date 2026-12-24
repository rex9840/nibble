package main

import (
	"image"

	"nibble/art"
)

// iconImage is the pet's face for docks and task bars. It stays at 128 px:
// a 256 px icon never reached the window on X11.
func iconImage() image.Image {
	const size = 128
	src := art.Draw(art.Look{Stage: "adult", Form: "lumen", Mood: "happy"})
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := range size {
		for x := range size {
			out.Set(x, y, src.At(x*art.Size/size, y*art.Size/size))
		}
	}
	return out
}

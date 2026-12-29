package art

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"testing"
)

// Set SHEET=/path.png to write a contact sheet of every look.
func TestEveryLookDraws(t *testing.T) {
	looks := []Look{
		{Stage: "egg"}, {Stage: "baby", Mood: "happy", Frame: 10}, {Stage: "child", Mood: "sad", Frame: 10},
		{Stage: "teen", Mood: "sick", Frame: 10, Dirty: true}, {Stage: "adult", Color: "courage", Pattern: "trust", Mood: "happy", Frame: 10},
		{Stage: "adult", Color: "patience", Pattern: "mood", Mood: "sleep", Frame: 10}, {Stage: "adult", Color: "mood", Pattern: "courage", Mood: "sad", Frame: 10},
		{Stage: "elder", Color: "courage", Pattern: "trust", Mood: "happy", Frame: 30}, {Stage: "adult", Mood: "dead"},
		{Stage: "adult", Color: "patience", Pattern: "mood", Mood: "happy", Frame: 0, Action: "eat"}, {Stage: "child", Mood: "happy", Frame: 14, Action: "play"}, {Stage: "teen", Frame: 8, Action: "walk"},
	}
	sheet := image.NewRGBA(image.Rect(0, 0, Size*5, Size*3))
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(color.RGBA{90, 90, 100, 255}), image.Point{}, draw.Src)
	for i, l := range looks {
		img := Draw(l)
		if img.Bounds().Dx() != Size {
			t.Fatal("bad size")
		}
		at := image.Pt(i%5*Size, i/5*Size)
		draw.Draw(sheet, img.Bounds().Add(at), img, image.Point{}, draw.Over)
	}
	path := os.Getenv("SHEET")
	if path == "" {
		return
	}
	big := image.NewRGBA(image.Rect(0, 0, Size*30, Size*18))
	for y := 0; y < Size*18; y++ {
		for x := 0; x < Size*30; x++ {
			big.Set(x, y, sheet.At(x/6, y/6))
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, big); err != nil {
		t.Fatal(err)
	}
}

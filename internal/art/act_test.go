package art

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"sort"
	"strings"
	"testing"
)

// Set ACTS=/path.png to write a contact sheet: one row per life stage.
func TestScenes(t *testing.T) {
	for name, sc := range scenes {
		for _, p := range sc.props {
			if sprites[p.sprite] == "" {
				t.Errorf("%s: no sprite %q", name, p.sprite)
			}
		}
	}
	stages := []string{"egg", "baby", "child", "teen", "adult", "elder"}
	used := map[string]bool{}
	for activity := range acts {
		for _, stage := range stages {
			list := Scenes(activity, stage)
			if len(list) == 0 {
				t.Errorf("%s: nothing for %s", activity, stage)
			}
			for _, name := range list {
				used[name] = true
				if _, ok := scenes[name]; !ok {
					t.Errorf("%s: no scene %q", activity, name)
				}
			}
		}
	}
	names := make([]string, 0, len(scenes))
	for name := range scenes {
		if !used[name] {
			t.Errorf("%s is never played", name)
		}
		for _, stage := range stages {
			changed := false
			for f := 0; f < 120; f += 7 {
				l := Look{Stage: stage, Frame: f}
				plain := Draw(l).Pix
				l.Scene = name
				changed = changed || !bytes.Equal(plain, Draw(l).Pix)
			}
			if !changed && stage != "egg" {
				t.Errorf("%s does nothing for %s", name, stage)
			}
		}
		names = append(names, name)
	}
	path := os.Getenv("ACTS")
	if path == "" {
		return
	}
	sort.Strings(names)
	t.Log(strings.Join(names, " "))
	const cols, k = 12, 4
	rows := (len(names) + cols - 1) / cols
	sheet := image.NewRGBA(image.Rect(0, 0, Size*cols, Size*rows))
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(color.RGBA{90, 90, 100, 255}), image.Point{}, draw.Src)
	for i, name := range names {
		img := Draw(Look{Stage: stages[1+i%5], Color: "patience", Frame: 34, Scene: name})
		draw.Draw(sheet, img.Bounds().Add(image.Pt(i%cols*Size, i/cols*Size)), img, image.Point{}, draw.Over)
	}
	big := image.NewRGBA(image.Rect(0, 0, sheet.Rect.Dx()*k, sheet.Rect.Dy()*k))
	for y := range big.Rect.Dy() {
		for x := range big.Rect.Dx() {
			big.Set(x, y, sheet.At(x/k, y/k))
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

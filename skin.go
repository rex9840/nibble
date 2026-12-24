package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
)

// skin is a user-made creature: one horizontal sprite strip plus skin.json.
type skin struct {
	Size       int              `json:"size"`       // frame width and height in pixels
	Animations map[string][]int `json:"animations"` // name -> frame numbers
	sheet      *image.RGBA
}

func loadSkin(dir string) (*skin, error) {
	b, err := os.ReadFile(filepath.Join(dir, "skin.json"))
	if err != nil {
		return nil, err
	}
	s := &skin{}
	if err := json.Unmarshal(b, s); err != nil {
		return nil, fmt.Errorf("skin.json: %w", err)
	}
	f, err := os.Open(filepath.Join(dir, "sheet.png"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	cfg, err := png.DecodeConfig(f)
	if err != nil {
		return nil, fmt.Errorf("sheet.png: %w", err)
	}
	if s.Size < 8 || s.Size > 128 || cfg.Height != s.Size || cfg.Width%s.Size != 0 || cfg.Width > 64*s.Size {
		return nil, fmt.Errorf("sheet.png must be one row of up to 64 frames, each %dx%d (size 8-128)", s.Size, s.Size)
	}
	if _, err := f.Seek(0, 0); err != nil {
		return nil, err
	}
	img, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("sheet.png: %w", err)
	}
	s.sheet = image.NewRGBA(img.Bounds())
	draw.Draw(s.sheet, img.Bounds(), img, img.Bounds().Min, draw.Src)
	if len(s.Animations["idle"]) == 0 {
		return nil, fmt.Errorf(`skin.json needs an "idle" animation`)
	}
	for name, frames := range s.Animations {
		for _, n := range frames {
			if n < 0 || n >= cfg.Width/s.Size {
				return nil, fmt.Errorf("animation %q uses frame %d, sheet has %d", name, n, cfg.Width/s.Size)
			}
		}
	}
	return s, nil
}

// frame picks the picture: "<stage>.<name>", then "<name>", then "idle".
func (s *skin) frame(stage, name string, tick int) *image.RGBA {
	var frames []int
	for _, key := range []string{stage + "." + name, name, stage + ".idle", "idle"} {
		if frames = s.Animations[key]; len(frames) > 0 {
			break
		}
	}
	x := frames[tick/15%len(frames)] * s.Size
	out := image.NewRGBA(image.Rect(0, 0, s.Size, s.Size))
	draw.Draw(out, out.Bounds(), s.sheet, image.Pt(x, 0), draw.Src)
	return out
}

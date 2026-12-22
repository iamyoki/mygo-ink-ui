package main

import (
	"bytes"
	_ "embed"
	"image"
	_ "image/jpeg"
	"sync"

	"github.com/egoist/mygo/ui"
)

// lokiJPEG is the embedded Loki portrait used by the vfx.Image story and poster examples.
//
//go:embed assets/loki.jpg
var lokiJPEG []byte

var (
	sampleOnce sync.Once
	sampleBmp  *ui.Bitmap
)

// getSamplePortraitBitmap decodes the embedded Loki portrait once and reuses it across frames.
func getSamplePortraitBitmap() *ui.Bitmap {
	sampleOnce.Do(func() {
		img, _, err := image.Decode(bytes.NewReader(lokiJPEG))
		if err != nil {
			img = image.NewNRGBA(image.Rect(0, 0, 1, 1))
		}
		sampleBmp = ui.NewBitmap(img)
	})
	return sampleBmp
}

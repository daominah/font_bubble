package genwordimg

import (
	"bytes"
	"embed"
	"image"
	"image/draw"
	"image/png"
	"strings"
)

//go:embed alphabet_img/*.png
var alphabetFS embed.FS

//go:embed alphabet_img_upper/*.png
var alphabetFSUpper embed.FS

var charImageMap map[rune]image.Image
var charBaselineMap map[rune]float64
var charSpacing int
var spaceWidth int
var spaceImage image.Image

func init() {
	charImageMap = make(map[rune]image.Image)
	charBaselineMap = make(map[rune]float64)
	var iWidth int
	// Load lowercase images
	for c := 'a'; c <= 'z'; c++ {
		filename := "alphabet_img/" + string(c) + ".png"
		data, err := alphabetFS.ReadFile(filename)
		if err != nil {
			continue
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			continue
		}
		charImageMap[c] = img
		if c == 'i' {
			iWidth = img.Bounds().Dx()
		}
		if strings.ContainsRune("gjpqy", c) {
			charBaselineMap[c] = 0.76
		} else {
			charBaselineMap[c] = 1.0
		}
	}
	// Load uppercase images
	for c := 'A'; c <= 'Z'; c++ {
		filename := "alphabet_img_upper/" + string(c) + ".png"
		data, err := alphabetFSUpper.ReadFile(filename)
		if err != nil {
			continue
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			continue
		}
		charImageMap[c] = img
		charBaselineMap[c] = 1.0 // always 1.0 for uppercase
	}
	if iWidth == 0 {
		iWidth = 8 // fallback default if 'i' missing
	}
	charSpacing = iWidth / 8
	spaceWidth = iWidth
	spaceImage = image.NewRGBA(image.Rect(0, 0, spaceWidth, 1))
}

func GenerateWordImage(word string) image.Image {
	var charImages []image.Image
	var baselines []float64
	var aboveBaselines []int
	var belowBaselines []int
	totalWidth := 0
	for _, c := range word {
		var img image.Image
		var baseline float64
		if c == ' ' {
			img = spaceImage
			baseline = 1.0
		} else {
			var ok bool
			img, ok = charImageMap[c]
			if !ok {
				// insert a space for missing/non-alphabet chars
				img = spaceImage
			}
			baseline = charBaselineMap[c]
		}
		charImages = append(charImages, img)
		baselines = append(baselines, baseline)
		bounds := img.Bounds()
		imgHeight := bounds.Dy()
		baselineY := int(float64(imgHeight) * baseline)
		aboveBaselines = append(aboveBaselines, baselineY)
		belowBaselines = append(belowBaselines, imgHeight-baselineY)
		totalWidth += bounds.Dx() + charSpacing
	}
	if len(charImages) == 0 {
		return nil
	}
	totalWidth -= charSpacing // no space after last char
	maxAbove := 0
	maxBelow := 0
	for i := range charImages {
		if aboveBaselines[i] > maxAbove {
			maxAbove = aboveBaselines[i]
		}
		if belowBaselines[i] > maxBelow {
			maxBelow = belowBaselines[i]
		}
	}
	imgHeight := maxAbove + maxBelow
	result := image.NewRGBA(image.Rect(0, 0, totalWidth, imgHeight))
	x := 0
	for i, img := range charImages {
		bounds := img.Bounds()
		baselineY := aboveBaselines[i]
		verticalOffset := maxAbove - baselineY
		draw.Draw(result, image.Rect(x, verticalOffset, x+bounds.Dx(), verticalOffset+bounds.Dy()), img, bounds.Min, draw.Over)
		x += bounds.Dx()
		if i < len(charImages)-1 {
			x += charSpacing
		}
	}
	return result
}

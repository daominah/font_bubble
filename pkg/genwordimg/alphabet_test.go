package genwordimg

import (
	"image/png"
	"os"
	"testing"
)

func TestGenerateWordImage(t *testing.T) {
	word := "Tung Tham pípi"
	img := GenerateWordImage(word)
	if img == nil {
		t.Fatalf("GenerateWordImage returned nil for word '%s'", word)
	}
	file, err := os.Create("test.png")
	if err != nil {
		t.Fatalf("Failed to create output file: %v", err)
	}
	defer file.Close()
	if err := png.Encode(file, img); err != nil {
		t.Fatalf("Failed to encode image: %v", err)
	}
}

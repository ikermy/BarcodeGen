package decoder

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// rootDir возвращает корень проекта относительно этого файла теста.
func rootDir() string {
	_, filename, _, _ := runtime.Caller(0)
	// internal/decoder/real_images_test.go -> ../..  (capabilities-service root)
	return filepath.Join(filepath.Dir(filename), "..", "..")
}

func TestDecode_RealImage_IMG1348(t *testing.T) {
	path := filepath.Join(rootDir(), "IMG_1348.JPG")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read image file %s: %v", path, err)
	}

	d := New()
	result, err := d.Decode(context.Background(), data)
	if err != nil {
		t.Errorf("Decode failed: %v", err)
		return
	}
	t.Logf("Format: %s", result.Format)
	t.Logf("RawData:\n%s", result.RawData)
}

func TestDecode_RealImage_Sepi(t *testing.T) {
	path := filepath.Join(rootDir(), "sepibahadini@cox.net 1036_IMG_0046.jpg")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read image file %s: %v", path, err)
	}

	d := New()
	result, err := d.Decode(context.Background(), data)
	if err != nil {
		t.Errorf("Decode failed: %v", err)
		return
	}
	t.Logf("Format: %s", result.Format)
	t.Logf("RawData:\n%s", result.RawData)
}

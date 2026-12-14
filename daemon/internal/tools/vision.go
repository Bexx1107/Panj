package tools

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

// IsSupportedImageExtension returns true if the file extension is an image format supported for Vision inspection.
func IsSupportedImageExtension(filePath string) bool {
	ext := strings.ToLower(strings.TrimSpace(filepath.Ext(filePath)))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".webp", ".gif", ".bmp":
		return true
	default:
		return false
	}
}

func resizeImageBilinear(src image.Image, newW, newH int) *image.RGBA {
	b := src.Bounds()
	srcW := b.Dx()
	srcH := b.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, newW, newH))
	if srcW <= 0 || srcH <= 0 || newW <= 0 || newH <= 0 {
		return dst
	}

	xRatio := float64(srcW) / float64(newW)
	yRatio := float64(srcH) / float64(newH)

	for y := 0; y < newH; y++ {
		sy := (float64(y)+0.5)*yRatio - 0.5
		if sy < 0 {
			sy = 0
		}
		y0 := int(sy)
		y1 := y0 + 1
		if y1 >= srcH {
			y1 = srcH - 1
		}
		wy := sy - float64(y0)

		for x := 0; x < newW; x++ {
			sx := (float64(x)+0.5)*xRatio - 0.5
			if sx < 0 {
				sx = 0
			}
			x0 := int(sx)
			x1 := x0 + 1
			if x1 >= srcW {
				x1 = srcW - 1
			}
			wx := sx - float64(x0)

			r00, g00, b00, a00 := src.At(b.Min.X+x0, b.Min.Y+y0).RGBA()
			r10, g10, b10, a10 := src.At(b.Min.X+x1, b.Min.Y+y0).RGBA()
			r01, g01, b01, a01 := src.At(b.Min.X+x0, b.Min.Y+y1).RGBA()
			r11, g11, b11, a11 := src.At(b.Min.X+x1, b.Min.Y+y1).RGBA()

			w00 := (1 - wx) * (1 - wy)
			w10 := wx * (1 - wy)
			w01 := (1 - wx) * wy
			w11 := wx * wy

			rf := (float64(r00)*w00 + float64(r10)*w10 + float64(r01)*w01 + float64(r11)*w11) / 257.0
			gf := (float64(g00)*w00 + float64(g10)*w10 + float64(g01)*w01 + float64(g11)*w11) / 257.0
			bf := (float64(b00)*w00 + float64(b10)*w10 + float64(b01)*w01 + float64(b11)*w11) / 257.0
			af := (float64(a00)*w00 + float64(a10)*w10 + float64(a01)*w01 + float64(a11)*w11) / 257.0

			if af < 255 {
				alpha := af / 255.0
				rf = rf*alpha + 17.0*(1.0-alpha)
				gf = gf*alpha + 17.0*(1.0-alpha)
				bf = bf*alpha + 21.0*(1.0-alpha)
			}

			dst.SetRGBA(x, y, color.RGBA{
				R: uint8(clampByte(rf)),
				G: uint8(clampByte(gf)),
				B: uint8(clampByte(bf)),
				A: 255,
			})
		}
	}
	return dst
}

func clampByte(v float64) int {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return int(v + 0.5)
}

// LoadAndOptimizeImageForVision loads an image file from disk and downscales large images to <= maxDim (default 1568px).
func LoadAndOptimizeImageForVision(filePath string, maxDim int) (dataURI string, mimeType string, width int, height int, origBytes int, optBytes int, err error) {
	if maxDim <= 0 {
		maxDim = 1568
	}

	rawData, readErr := os.ReadFile(filePath)
	if readErr != nil {
		return "", "", 0, 0, 0, 0, fmt.Errorf("failed to read image file %s: %w", filePath, readErr)
	}
	if len(rawData) == 0 {
		return "", "", 0, 0, 0, 0, fmt.Errorf("image file %s is empty (0 bytes)", filePath)
	}
	origBytes = len(rawData)

	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".png":
		mimeType = "image/png"
	case ".jpg", ".jpeg":
		mimeType = "image/jpeg"
	case ".webp":
		mimeType = "image/webp"
	case ".gif":
		mimeType = "image/gif"
	case ".bmp":
		mimeType = "image/bmp"
	default:
		mimeType = "image/jpeg"
	}

	img, format, decErr := image.Decode(bytes.NewReader(rawData))
	if decErr == nil && img != nil {
		b := img.Bounds()
		w := b.Dx()
		h := b.Dy()
		if w > 0 && h > 0 {
			switch format {
			case "png":
				mimeType = "image/png"
			case "jpeg":
				mimeType = "image/jpeg"
			case "gif":
				mimeType = "image/gif"
			}

			if w > maxDim || h > maxDim || origBytes > 450*1024 {
				newW := w
				newH := h
				if w > maxDim || h > maxDim {
					if w >= h {
						newW = maxDim
						newH = int(float64(h) * float64(maxDim) / float64(w))
					} else {
						newH = maxDim
						newW = int(float64(w) * float64(maxDim) / float64(h))
					}
					if newW < 1 {
						newW = 1
					}
					if newH < 1 {
						newH = 1
					}
				}
				resized := resizeImageBilinear(img, newW, newH)
				var jpgBuf bytes.Buffer
				if encErr := jpeg.Encode(&jpgBuf, resized, &jpeg.Options{Quality: 85}); encErr == nil && jpgBuf.Len() > 0 {
					b64 := base64.StdEncoding.EncodeToString(jpgBuf.Bytes())
					return "data:image/jpeg;base64," + b64, "image/jpeg", newW, newH, origBytes, jpgBuf.Len(), nil
				}
				var pngBuf bytes.Buffer
				if encErr := png.Encode(&pngBuf, resized); encErr == nil && pngBuf.Len() > 0 {
					b64 := base64.StdEncoding.EncodeToString(pngBuf.Bytes())
					return "data:image/png;base64," + b64, "image/png", newW, newH, origBytes, pngBuf.Len(), nil
				}
			}

			b64 := base64.StdEncoding.EncodeToString(rawData)
			return fmt.Sprintf("data:%s;base64,%s", mimeType, b64), mimeType, w, h, origBytes, origBytes, nil
		}
	}

	b64 := base64.StdEncoding.EncodeToString(rawData)
	return fmt.Sprintf("data:%s;base64,%s", mimeType, b64), mimeType, 0, 0, origBytes, origBytes, nil
}

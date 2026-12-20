package httpapi

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	xdraw "golang.org/x/image/draw"
)

// Image upload limits. Separate caps for item photos (shown large) and logos.
const (
	maxItemImageBytes = 8 << 20 // 8 MiB raw upload
	maxLogoImageBytes = 4 << 20 // 4 MiB
	maxItemImageDim   = 1600    // longest side in px; larger is downscaled
	maxLogoImageDim   = 640
)

// maxDecodePixels guards against decompression bombs: an image whose declared
// pixel count exceeds this is rejected before the pixels are decoded. A var so
// tests can tighten it.
var maxDecodePixels int64 = 40_000_000 // ~40 megapixels

var errBadImage = errors.New("unsupported image — upload a JPEG or PNG")

// processImage validates raw bytes as JPEG or PNG, guards against
// decompression bombs, strips all metadata by re-encoding (which also
// neutralizes any non-image payload hidden in a polyglot file), downscales so
// the longest side is at most maxDim, and returns the encoded bytes + extension.
func processImage(data []byte, maxDim int) (out []byte, ext string, err error) {
	// Header-only read: format + declared dimensions, before decoding pixels.
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, "", errBadImage
	}
	if format != "jpeg" && format != "png" {
		return nil, "", errBadImage
	}
	if cfg.Width <= 0 || cfg.Height <= 0 ||
		int64(cfg.Width)*int64(cfg.Height) > maxDecodePixels {
		return nil, "", errBadImage
	}

	img, format2, err := image.Decode(bytes.NewReader(data))
	if err != nil || format2 != format {
		return nil, "", errBadImage
	}

	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if maxDim > 0 && (w > maxDim || h > maxDim) {
		nw, nh := w, h
		if w >= h {
			nw, nh = maxDim, h*maxDim/w
		} else {
			nw, nh = w*maxDim/h, maxDim
		}
		if nw < 1 {
			nw = 1
		}
		if nh < 1 {
			nh = 1
		}
		dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
		xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, b, xdraw.Over, nil)
		img = dst
	}

	var buf bytes.Buffer
	if format == "png" {
		if err := (&png.Encoder{CompressionLevel: png.DefaultCompression}).Encode(&buf, img); err != nil {
			return nil, "", err
		}
		return buf.Bytes(), "png", nil
	}
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), "jpg", nil
}

func randomName() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

// handleRenterUploadImage accepts one multipart image field "file", validates
// and re-encodes it, stores it under the upload dir and returns its URL path.
// ?kind=logo applies the smaller limits; anything else uses the item limits.
func (s *Server) handleRenterUploadImage(w http.ResponseWriter, r *http.Request) {
	maxBytes, maxDim := int64(maxItemImageBytes), maxItemImageDim
	if r.URL.Query().Get("kind") == "logo" {
		maxBytes, maxDim = maxLogoImageBytes, maxLogoImageDim
	}
	// Cap the whole request body so an oversized upload can't exhaust memory.
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes+(1<<20))
	if err := r.ParseMultipartForm(maxBytes); err != nil {
		writeErr(w, http.StatusRequestEntityTooLarge, "image too large")
		return
	}
	defer r.MultipartForm.RemoveAll()

	file, hdr, err := r.FormFile("file")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "no file")
		return
	}
	defer file.Close()
	if hdr.Size > maxBytes {
		writeErr(w, http.StatusRequestEntityTooLarge, "image too large")
		return
	}
	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "could not read file")
		return
	}
	if int64(len(data)) > maxBytes {
		writeErr(w, http.StatusRequestEntityTooLarge, "image too large")
		return
	}

	out, ext, err := processImage(data, maxDim)
	if err != nil {
		writeErr(w, http.StatusUnsupportedMediaType, err.Error())
		return
	}
	name, err := randomName()
	if err != nil {
		serverError(w, "upload failed", err)
		return
	}
	if err := os.MkdirAll(s.cfg.UploadDir, 0o755); err != nil {
		serverError(w, "upload failed", err)
		return
	}
	fname := name + "." + ext
	if err := os.WriteFile(filepath.Join(s.cfg.UploadDir, fname), out, 0o644); err != nil {
		serverError(w, "upload failed", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"url": "/uploads/" + fname})
}

// serveUploads streams a stored image with a safe content type. It never lists
// directories and rejects any path that tries to escape the upload dir.
func (s *Server) serveUploads(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/uploads/")
	if name == "" || strings.ContainsAny(name, "/\\") || strings.Contains(name, "..") {
		http.NotFound(w, r)
		return
	}
	ct := map[string]string{
		".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".png": "image/png",
	}[strings.ToLower(filepath.Ext(name))]
	if ct == "" {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(filepath.Join(s.cfg.UploadDir, filepath.Base(name)))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || fi.IsDir() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeContent(w, r, name, fi.ModTime(), f)
}

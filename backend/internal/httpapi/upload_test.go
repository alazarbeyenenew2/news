package httpapi

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/medicine-finder/backend/internal/config"
)

func makePNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), 128, 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return b.Bytes()
}

func makeJPEG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatalf("encode jpeg: %v", err)
	}
	return b.Bytes()
}

func TestProcessImage_ValidPNG_ReEncodesAndResizes(t *testing.T) {
	out, ext, err := processImage(makePNG(t, 2000, 1000), 1600)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if ext != "png" {
		t.Fatalf("ext = %q, want png", ext)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(out))
	if err != nil {
		t.Fatalf("output is not a decodable image: %v", err)
	}
	if format != "png" {
		t.Fatalf("output format = %q", format)
	}
	if cfg.Width != 1600 || cfg.Height != 800 {
		t.Fatalf("resized to %dx%d, want 1600x800", cfg.Width, cfg.Height)
	}
}

func TestProcessImage_JPEGStaysJPEG(t *testing.T) {
	_, ext, err := processImage(makeJPEG(t, 400, 300), 1600)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if ext != "jpg" {
		t.Fatalf("ext = %q, want jpg", ext)
	}
}

func TestProcessImage_RejectsNonImage(t *testing.T) {
	cases := map[string][]byte{
		"plain text":    []byte("this is definitely not an image, it is just text"),
		"svg (xss)":     []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`),
		"empty":         {},
		"html polyglot": []byte("<html><body>nope</body></html>"),
	}
	for name, data := range cases {
		if _, _, err := processImage(data, 1600); err == nil {
			t.Errorf("%s: expected rejection, got nil error", name)
		}
	}
}

func TestProcessImage_RejectsDecompressionBomb(t *testing.T) {
	// A real (small) PNG, but the pixel-count guard is tightened so it counts
	// as a "bomb". Exercises the pre-decode dimension check.
	orig := maxDecodePixels
	maxDecodePixels = 100
	defer func() { maxDecodePixels = orig }()

	if _, _, err := processImage(makePNG(t, 50, 50), 1600); err == nil {
		t.Fatal("expected oversize-pixels rejection, got nil")
	}
}

// uploadRequest builds a multipart POST with one file field.
func uploadRequest(t *testing.T, kind, filename string, data []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile("file", filename)
	if err != nil {
		t.Fatal(err)
	}
	fw.Write(data)
	mw.Close()
	url := "/api/renter/upload"
	if kind != "" {
		url += "?kind=" + kind
	}
	req := httptest.NewRequest(http.MethodPost, url, &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return req
}

func TestUploadHandler_AcceptsPNG(t *testing.T) {
	dir := t.TempDir()
	srv := &Server{cfg: config.Config{UploadDir: dir}}
	rec := httptest.NewRecorder()
	srv.handleRenterUploadImage(rec, uploadRequest(t, "", "photo.png", makePNG(t, 300, 200)))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "/uploads/") {
		t.Fatalf("response missing url: %s", rec.Body.String())
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("expected 1 stored file, got %d", len(entries))
	}
	if ext := filepath.Ext(entries[0].Name()); ext != ".png" {
		t.Fatalf("stored ext = %q", ext)
	}
}

func TestUploadHandler_RejectsNonImage(t *testing.T) {
	srv := &Server{cfg: config.Config{UploadDir: t.TempDir()}}
	rec := httptest.NewRecorder()
	srv.handleRenterUploadImage(rec, uploadRequest(t, "", "evil.png", []byte("<script>alert(1)</script>")))
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("status = %d, want 415; body=%s", rec.Code, rec.Body.String())
	}
}

func TestUploadHandler_RejectsTooLarge(t *testing.T) {
	// Item limit is 8 MiB; send ~9 MiB and expect a 413 (no file stored).
	dir := t.TempDir()
	srv := &Server{cfg: config.Config{UploadDir: dir}}
	big := bytes.Repeat([]byte{0x89}, 9<<20)
	rec := httptest.NewRecorder()
	srv.handleRenterUploadImage(rec, uploadRequest(t, "", "big.png", big))
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413; body=%s", rec.Code, rec.Body.String())
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("oversize upload should store nothing, found %d files", len(entries))
	}
}

func TestUploadHandler_LogoSizeIsStricter(t *testing.T) {
	// Logo limit is 4 MiB; a ~5 MiB payload must be rejected under kind=logo.
	srv := &Server{cfg: config.Config{UploadDir: t.TempDir()}}
	big := bytes.Repeat([]byte{0x89}, 5<<20)
	rec := httptest.NewRecorder()
	srv.handleRenterUploadImage(rec, uploadRequest(t, "logo", "logo.png", big))
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413; body=%s", rec.Code, rec.Body.String())
	}
}

func TestUploadHandler_NoFile(t *testing.T) {
	srv := &Server{cfg: config.Config{UploadDir: t.TempDir()}}
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	mw.WriteField("notafile", "x")
	mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/api/renter/upload", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	srv.handleRenterUploadImage(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestServeUploads_RejectsTraversalAndNonImages(t *testing.T) {
	dir := t.TempDir()
	// A secret file outside the uploads dir must never be reachable.
	secret := filepath.Join(filepath.Dir(dir), "secret.txt")
	os.WriteFile(secret, []byte("top secret"), 0o600)
	srv := &Server{cfg: config.Config{UploadDir: dir}}

	for _, path := range []string{
		"/uploads/../secret.txt",
		"/uploads/..%2fsecret.txt",
		"/uploads/sub/dir.png",
		"/uploads/config.json",
		"/uploads/",
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		srv.serveUploads(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s => %d, want 404; body=%s", path, rec.Code, rec.Body.String())
		}
	}
}

func TestServeUploads_ServesStoredImageWithNosniff(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.png"), makePNG(t, 10, 10), 0o644)
	srv := &Server{cfg: config.Config{UploadDir: dir}}
	rec := httptest.NewRecorder()
	srv.serveUploads(rec, httptest.NewRequest(http.MethodGet, "/uploads/a.png", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("missing nosniff header, got %q", got)
	}
	if got := rec.Header().Get("Content-Type"); got != "image/png" {
		t.Fatalf("content-type = %q, want image/png", got)
	}
}

package media

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSaveAndServe(t *testing.T) {
	st, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	url, err := st.Save(&buf)
	if err != nil || !strings.HasPrefix(url, "/media/") || !strings.HasSuffix(url, ".png") {
		t.Fatalf("Save = %q, %v", url, err)
	}

	rec := httptest.NewRecorder()
	st.Serve(rec, httptest.NewRequest("GET", url, nil), strings.TrimPrefix(url, "/media/"))
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("serve: %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}

	if _, err := st.Save(strings.NewReader("<html>not an image</html>")); !errors.Is(err, ErrNotAnImage) {
		t.Fatalf("want ErrNotAnImage, got %v", err)
	}

	rec = httptest.NewRecorder()
	st.Serve(rec, httptest.NewRequest("GET", "/media/x", nil), "../../etc/passwd")
	if rec.Code != 404 {
		t.Fatalf("path traversal must be rejected, got %d", rec.Code)
	}
}

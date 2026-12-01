// Package media stores product photos on disk and serves them.
package media

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
)

const MaxSize = 10 << 20 // 10 MB per photo

var (
	ErrTooLarge   = errors.New("фото больше 10 МБ")
	ErrNotAnImage = errors.New("можно загрузить только JPG, PNG или WebP")
	nameRe        = regexp.MustCompile(`^[a-f0-9]{32}\.(jpg|png|webp)$`)
	extByType     = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}
)

type Store struct {
	dir string
}

func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("media dir: %w", err)
	}
	return &Store{dir: dir}, nil
}

// Save writes an image and returns its public path "/media/<name>".
func (s *Store) Save(r io.Reader) (string, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxSize+1))
	if err != nil {
		return "", err
	}
	if len(data) > MaxSize {
		return "", ErrTooLarge
	}
	ext, ok := extByType[http.DetectContentType(data)]
	if !ok {
		return "", ErrNotAnImage
	}

	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", err
	}
	name := hex.EncodeToString(id[:]) + ext

	tmp, err := os.CreateTemp(s.dir, ".upload-*")
	if err != nil {
		return "", err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return "", err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	if err := os.Rename(tmp.Name(), filepath.Join(s.dir, name)); err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	_ = os.Chmod(filepath.Join(s.dir, name), 0o644)
	return "/media/" + name, nil
}

// Serve sends a stored image; names are random, so files never change.
func (s *Store) Serve(w http.ResponseWriter, r *http.Request, name string) {
	if !nameRe.MatchString(name) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeFile(w, r, filepath.Join(s.dir, name))
}

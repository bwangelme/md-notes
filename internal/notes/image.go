package notes

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"path"
	"time"
)

const imageDir = "assets/imgs"

// SaveImage stores a pasted image under a new name in assets/imgs and returns
// its path. The bytes decide the file type, whatever the clipboard claimed.
func (r *Root) SaveImage(data []byte) (string, error) {
	var ext string
	switch http.DetectContentType(data) {
	case "image/png":
		ext = ".png"
	case "image/gif":
		ext = ".gif"
	case "image/jpeg":
		ext = ".jpg"
	default:
		return "", errors.New("只支持粘贴 PNG、GIF 和 JPEG 图片")
	}
	var id [4]byte
	rand.Read(id[:]) // never fails
	name := time.Now().Format("20060102-150405") + "-" + hex.EncodeToString(id[:]) + ext
	rel := path.Join(imageDir, name)
	p, err := r.absItem(rel)
	if err != nil {
		return "", err
	}
	if err := writeAtomic(p, data, 0o644); err != nil {
		return "", fmt.Errorf("保存图片失败：%w", err)
	}
	return rel, nil
}

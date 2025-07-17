package ports

import (
	"mime/multipart"
	"net/http"
)

type ImageRepository interface {
	UploadImage(file *multipart.FileHeader) (string, error)
	GetImagePath(filename string) string
	DeleteImage(filename string) error
	ServeImage(w http.ResponseWriter, r *http.Request, filename string) error
}

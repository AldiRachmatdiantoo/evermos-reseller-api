package domain

import "mime/multipart"

// FileStorage menyimpan file upload dan mengembalikan URL publiknya.
type FileStorage interface {
	SaveImage(fh *multipart.FileHeader) (url string, err error)
	Remove(url string)
}

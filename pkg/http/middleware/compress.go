package middleware

import (
	"net/http"

	"github.com/klauspost/compress/gzhttp"
)

type Compress struct {
	wrap func(http.Handler) http.HandlerFunc
}

// NewCompress compresses responses of 1 KiB and more with pooled gzip writers.
func NewCompress() *Compress {
	wrap, err := gzhttp.NewWrapper(gzhttp.EnableZstd(false))
	if err != nil {
		panic(err)
	}

	return &Compress{wrap: wrap}
}

func (middleware *Compress) Wrap(next http.Handler) http.Handler {
	return middleware.wrap(next)
}

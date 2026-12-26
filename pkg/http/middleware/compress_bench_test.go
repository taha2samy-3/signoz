package middleware

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type discardResponse struct {
	header http.Header
	bytes  int
}

func (r *discardResponse) Header() http.Header { return r.header }
func (r *discardResponse) WriteHeader(int)     {}
func (r *discardResponse) Write(data []byte) (int, error) {
	r.bytes += len(data)
	return len(data), nil
}

func BenchmarkCompress(b *testing.B) {
	var text strings.Builder
	for i := 0; text.Len() < 1_000_000; i++ {
		fmt.Fprintf(&text, `{"timestamp":%d,"value":%d.%d},`, 1760000000000+i*60000, i*7919%1000, i*31%97)
	}

	for _, size := range []int{300, 20_000, 1_000_000} {
		body := []byte(text.String()[:size])
		handler := NewCompress().Wrap(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
			rw.Header().Set("Content-Type", "application/json")
			_, _ = rw.Write(body)
		}))
		b.Run(fmt.Sprintf("%d_bytes", size), func(b *testing.B) {
			b.ReportAllocs()
			b.RunParallel(func(pb *testing.PB) {
				request := httptest.NewRequest(http.MethodGet, "/", nil)
				for pb.Next() {
					request.Header.Set("Accept-Encoding", "gzip")
					handler.ServeHTTP(&discardResponse{header: http.Header{}}, request)
				}
			})
		})
	}
}

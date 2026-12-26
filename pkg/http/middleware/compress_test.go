package middleware

import (
	"bufio"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func requestWithEncoding(t *testing.T, handler http.Handler, encoding string) *http.Response {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	if encoding != "" {
		request.Header.Set("Accept-Encoding", encoding)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder.Result()
}

func TestCompress(t *testing.T) {
	large := strings.Repeat(`{"timestamp":1760000000000,"value":1.5},`, 1000)

	testCases := []struct {
		name         string
		body         string
		accept       string
		header       http.Header
		wantEncoding string
	}{
		{name: "large", body: large, accept: "gzip, deflate, br, zstd", wantEncoding: "gzip"},
		{name: "small", body: `{"status":"success"}`, accept: "gzip"},
		{name: "client without gzip", body: large, accept: ""},
		{name: "client refuses gzip", body: large, accept: "gzip;q=0"},
		{name: "zstd is off", body: large, accept: "zstd"},
		{name: "already encoded", body: large, accept: "gzip", header: http.Header{"Content-Encoding": {"br"}}, wantEncoding: "br"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			handler := NewCompress().Wrap(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
				for key, values := range tc.header {
					rw.Header()[key] = values
				}
				rw.Header().Set("Content-Type", "application/json")
				rw.WriteHeader(http.StatusAccepted)
				_, _ = io.WriteString(rw, tc.body)
			}))

			response := requestWithEncoding(t, handler, tc.accept)
			assert.Equal(t, http.StatusAccepted, response.StatusCode)
			assert.Equal(t, tc.wantEncoding, response.Header.Get("Content-Encoding"))
			assert.Equal(t, "application/json", response.Header.Get("Content-Type"))
			assert.Contains(t, response.Header.Values("Vary"), "Accept-Encoding")

			var body io.Reader = response.Body
			if tc.wantEncoding == "gzip" {
				reader, err := gzip.NewReader(response.Body)
				require.NoError(t, err)
				body = reader
			}
			got, err := io.ReadAll(body)
			require.NoError(t, err)
			assert.Equal(t, tc.body, string(got))
		})
	}
}

func TestCompressDoesNotMixResponses(t *testing.T) {
	handler := NewCompress().Wrap(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		_, _ = io.WriteString(rw, strings.Repeat(req.URL.Path, 1000))
	}))
	server := httptest.NewServer(handler)
	defer server.Close()

	var wg sync.WaitGroup
	for _, path := range []string{"/a", "/bb", "/ccc", "/dddd"} {
		for range 25 {
			wg.Go(func() {
				response, err := http.Get(server.URL + path)
				if !assert.NoError(t, err) {
					return
				}
				defer func() { _ = response.Body.Close() }()
				got, err := io.ReadAll(response.Body)
				assert.NoError(t, err)
				assert.Equal(t, strings.Repeat(path, 1000), string(got))
			})
		}
	}
	wg.Wait()
}

func TestCompressSendsEachStreamedEvent(t *testing.T) {
	next := make(chan string)
	server := httptest.NewServer(NewCompress().Wrap(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
		rw.Header().Set("Content-Type", "text/event-stream")
		for event := range next {
			_, _ = io.WriteString(rw, event)
			rw.(http.Flusher).Flush()
		}
	})))
	defer server.Close()
	defer close(next)

	go func() { next <- ": connected\n" }()
	client := http.Client{Timeout: 10 * time.Second}
	response, err := client.Get(server.URL)
	require.NoError(t, err)
	defer func() { _ = response.Body.Close() }()

	lines := bufio.NewReader(response.Body)
	line, err := lines.ReadString('\n')
	require.NoError(t, err)
	assert.Equal(t, ": connected\n", line)

	next <- "data: 1\n"
	line, err = lines.ReadString('\n')
	require.NoError(t, err)
	assert.Equal(t, "data: 1\n", line)
}

package botapi

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"testing"
)

type downloadBody struct {
	*bytes.Reader
	stop   error
	closed bool
	maxAsk int
}

func (r *downloadBody) Read(buf []byte) (int, error) {
	r.maxAsk = max(r.maxAsk, len(buf))
	n, e := r.Reader.Read(buf)
	if e == io.EOF && r.stop != nil {
		return n, r.stop
	}
	return n, e
}
func (r *downloadBody) Close() error { r.closed = true; return nil }

type downloadTransport struct {
	r    *downloadBody
	hint int64
}

func (t downloadTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Body: t.r, ContentLength: t.hint, Header: http.Header{}, Request: req}, nil
}

func TestDownloadSizeHintKeepsByteContract(t *testing.T) {
	for _, c := range []struct {
		name            string
		size, hint, max int
		stop, want      error
	}{
		{"exact", 16384, 16384, 32768, nil, nil}, {"small", 517, 517, 1024, nil, nil}, {"empty-known", 0, 65536, 65536, nil, nil},
		{"zero", 4097, 0, 8192, nil, nil}, {"unspecified", 16384, -1, 32768, nil, nil}, {"overclaim", 4217, 65536, 65536, nil, nil},
		{"underclaim", 12000, 4096, 32768, nil, nil}, {"limit-exact", 8192, 4096, 8192, nil, nil},
		{"limit-plus-one", 8193, 4096, 8192, nil, ErrLimit}, {"overclaim-at-start", 0, 1 << 20, 1 << 20, nil, nil}, {"larger-than-limit-hint", 517, 1 << 30, 1024, nil, nil},
		{"mid-read-failure", 5000, 16384, 32768, io.ErrUnexpectedEOF, ErrResponse}, {"failure-at-last-byte", 8192, 8192, 32768, io.ErrUnexpectedEOF, ErrResponse},
	} {
		t.Run(c.name, func(t *testing.T) {
			payload := make([]byte, c.size)
			for i := range payload {
				payload[i] = byte(i*13 + 1)
			}
			body := &downloadBody{Reader: bytes.NewReader(payload), stop: c.stop}
			client, e := New("test", WithLimits(4096, int64(c.max), 4096), WithHTTPClient(&http.Client{Transport: downloadTransport{r: body, hint: int64(c.hint)}}))
			if e != nil {
				t.Fatal(e)
			}
			out, e := client.Download(context.Background(), "documents/sample.bin")
			if !errors.Is(e, c.want) || !body.closed {
				t.Fatal(e, body.closed)
			}
			if c.size == 0 && body.maxAsk > 512 {
				t.Fatal("empty response triggered a large allocation from Content-Length", body.maxAsk)
			}
			if c.want == nil {
				if !bytes.Equal(out, payload) {
					t.Fatal("wrong body")
				}
				if len(out) > 0 {
					out[0] ^= 255
					if out[0] == payload[0] {
						t.Fatal("output aliases response")
					}
				}
			} else if out != nil {
				t.Fatal("partial failure exposed")
			}
		})
	}
}

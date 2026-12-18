package toolchain

import (
	"bytes"
	stderrors "errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestRangeReader_ReadsAcrossBlocksAndCachesThem(t *testing.T) {
	content := bytes.Repeat([]byte("0123456789"), rangeBlockBytes/5) // two blocks
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		http.ServeContent(w, r, "file.zip", time.Time{}, bytes.NewReader(content))
	}))
	defer server.Close()
	rr := newRangeReader(server.Client(), server.URL, int64(len(content)))

	buffer := make([]byte, 20)
	n, err := rr.ReadAt(buffer, rangeBlockBytes-10)
	_, _ = rr.ReadAt(buffer[:5], rangeBlockBytes-10)

	if err != nil || n != 20 || !bytes.Equal(buffer[:n], content[rangeBlockBytes-10:rangeBlockBytes+10]) {
		t.Errorf("ReadAt = %d, %v, %q", n, err, buffer[:n])
	}
	if requests.Load() != 2 {
		t.Errorf("made %d requests, want 2 (one per block, then cached)", requests.Load())
	}
}

func TestRangeReader_ReturnsEOFPastTheEnd(t *testing.T) {
	content := []byte("short file")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "file.zip", time.Time{}, bytes.NewReader(content))
	}))
	defer server.Close()
	rr := newRangeReader(server.Client(), server.URL, int64(len(content)))

	buffer := make([]byte, 8)
	n, err := rr.ReadAt(buffer, 6)
	_, errPast := rr.ReadAt(buffer, 100)

	if n != 4 || err != io.EOF || errPast != io.EOF {
		t.Errorf("ReadAt near end = %d, %v; past end = %v", n, err, errPast)
	}
	if rr.Size() != int64(len(content)) {
		t.Errorf("Size() = %d", rr.Size())
	}
}

func TestRangeReader_FailsWhenTheServerIgnoresRanges(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("whole file"))
	}))
	defer server.Close()
	rr := newRangeReader(server.Client(), server.URL, 10)

	if _, err := rr.ReadAt(make([]byte, 4), 0); !stderrors.Is(err, ErrRangeUnsupported) {
		t.Errorf("err = %v, want ErrRangeUnsupported", err)
	}
}

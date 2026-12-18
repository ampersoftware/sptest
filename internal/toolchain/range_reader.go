package toolchain

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
)

const rangeBlockBytes = 256 << 10

func newRangeReader(client *http.Client, url string, size int64) *rangeReader {
	return &rangeReader{client: client, url: url, size: size, blocks: map[int64][]byte{}}
}

// rangeReader is an io.ReaderAt over a remote file, fetched with HTTP range
// requests. Reads are served from fixed-size blocks cached after the first
// fetch, so archive/zip can seek around without one request per small read.
type rangeReader struct {
	client *http.Client
	url    string
	size   int64

	mu     sync.Mutex
	blocks map[int64][]byte
}

func (r *rangeReader) Size() int64 { return r.size }

func (r *rangeReader) ReadAt(p []byte, off int64) (int, error) {
	if off >= r.size {
		return 0, io.EOF
	}
	n := 0
	for n < len(p) && off < r.size {
		index := off / rangeBlockBytes
		block, err := r.block(index)
		if err != nil {
			return n, err
		}
		copied := copy(p[n:], block[off-index*rangeBlockBytes:])
		n += copied
		off += int64(copied)
	}
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

func (r *rangeReader) block(index int64) ([]byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if block, ok := r.blocks[index]; ok {
		return block, nil
	}

	start := index * rangeBlockBytes
	end := min(start+rangeBlockBytes, r.size) - 1
	req, err := http.NewRequest(http.MethodGet, r.url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Range", "bytes="+strconv.FormatInt(start, 10)+"-"+strconv.FormatInt(end, 10))
	resp, err := r.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent {
		return nil, fmt.Errorf("%w: GET %s returned %s", ErrRangeUnsupported, r.url, resp.Status)
	}
	block, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if int64(len(block)) != end-start+1 {
		return nil, fmt.Errorf("range GET %s: got %d bytes, want %d", r.url, len(block), end-start+1)
	}
	r.blocks[index] = block
	return block, nil
}

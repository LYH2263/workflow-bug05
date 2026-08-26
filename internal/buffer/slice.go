package buffer

import (
	"fmt"
	"io"
)

// Slice accumulates bytes from readers with optional limits.
type Slice struct {
	buf []byte
}

// Reset clears accumulated data.
func (s *Slice) Reset() { s.buf = s.buf[:0] }

// Bytes returns a copy of accumulated data.
func (s *Slice) Bytes() []byte {
	return append([]byte(nil), s.buf...)
}

// ReadFromLimited reads up to limit bytes from r.
func (s *Slice) ReadFromLimited(r io.Reader, limit int) ([]byte, error) {
	if limit <= 0 {
		limit = 1 << 20
	}
	tmp := make([]byte, 4096)
	for len(s.buf) < limit {
		n, err := r.Read(tmp)
		if n > 0 {
			s.buf = append(s.buf, tmp[:n]...)
		}
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
	}
	if len(s.buf) > limit {
		s.buf = s.buf[:limit]
	}
	return append([]byte(nil), s.buf...), nil
}

// Put returns slice to pool via optional callback.
func (s *Slice) Put(pool *Pool) {
	if pool != nil {
		pool.Put(s)
	}
}

// Len returns buffered length.
func (s *Slice) Len() int { return len(s.buf) }

// StringPreview returns first n bytes as string for audit.
func (s *Slice) StringPreview(n int) string {
	if n <= 0 || len(s.buf) == 0 {
		return ""
	}
	if len(s.buf) < n {
		n = len(s.buf)
	}
	return fmt.Sprintf("%q", string(s.buf[:n]))
}

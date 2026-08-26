package buffer

import "sync"

// Pool recycles Slice buffers.
type Pool struct {
	pool sync.Pool
}

// NewPool creates a buffer pool.
func NewPool() *Pool {
	return &Pool{pool: sync.Pool{New: func() any { return &Slice{} }}}
}

// Get returns a slice from the pool.
func (p *Pool) Get() *Slice {
	return p.pool.Get().(*Slice)
}

// Put returns a slice to the pool.
func (p *Pool) Put(s *Slice) {
	s.Reset()
	p.pool.Put(s)
}

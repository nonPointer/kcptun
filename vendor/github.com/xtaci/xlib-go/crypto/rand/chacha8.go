package rand

import (
	"io"
	"math/rand/v2"
	"sync"
)

type rngChacha8 struct {
	mutex sync.Mutex
	rand  *rand.ChaCha8
	count uint64
}

func NewChacha8() io.Reader {
	var seed [32]byte
	randRead(seed[:])

	return &rngChacha8{
		rand: rand.NewChaCha8(seed),
	}
}

func (r *rngChacha8) reseed() {
	if r.count < reseedInterval {
		r.count++
		return
	}

	var seed [32]byte
	randRead(seed[:])

	r.rand.Seed(seed)
	r.count = 0
}

func (r *rngChacha8) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}

	r.mutex.Lock()
	r.reseed()
	n, err := r.rand.Read(p)
	r.mutex.Unlock()
	return n, err
}

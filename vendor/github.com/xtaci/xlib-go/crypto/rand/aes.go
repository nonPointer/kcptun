package rand

import (
	"crypto/aes"
	"crypto/cipher"
	"io"
	"sync"
)

type rngAES struct {
	mutex sync.Mutex
	block cipher.Block
	seed  [16]byte
	count uint64
}

func NewAES() io.Reader {
	r := new(rngAES)

	// We requires
	var key [16]byte
	randRead(key[:])
	randRead(r.seed[:])

	block, err := aes.NewCipher(key[:])
	if err != nil {
		panic(err)
	}
	r.block = block
	return r
}

func (r *rngAES) reseed() {
	if r.count < reseedInterval {
		r.count++
		return
	}

	var key [16]byte
	randRead(key[:])
	randRead(r.seed[:])

	block, err := aes.NewCipher(key[:])
	if err != nil {
		panic(err)
	}
	r.block = block
	r.count = 0
}

func (r *rngAES) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}

	n := 0
	r.mutex.Lock()
	for n < len(p) {
		r.reseed()
		r.block.Encrypt(r.seed[:], r.seed[:])
		n += copy(p[n:], r.seed[:])
	}
	r.mutex.Unlock()
	return n, nil
}

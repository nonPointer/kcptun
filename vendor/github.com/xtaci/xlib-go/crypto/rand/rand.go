package rand

import (
	"crypto/rand"
	"io"

	"github.com/xtaci/xlib-go/sys"
)

const reseedInterval = 1 << 24

var Reader io.Reader = New()

func New() io.Reader {
	if sys.HasAESHardwareSupport() {
		return NewAES()
	}

	return NewChacha8()
}

func randRead(p []byte) {
	for len(p) > 0 {
		n, err := rand.Read(p)
		if err != nil {
			panic("crypto/rand: failed to read random data (see https://go.dev/issue/66821): " + err.Error())
		}

		p = p[n:]
	}
}

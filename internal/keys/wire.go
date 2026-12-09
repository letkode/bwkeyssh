package keys

import (
	"encoding/binary"
	"errors"
	"math/big"
)

var errShort = errors.New("truncated key data")

// wireReader reads SSH wire-format values (RFC 4251). The first failure is
// kept in err and later reads return zero values.
type wireReader struct {
	b   []byte
	err error
}

func (r *wireReader) uint32() uint32 {
	if r.err != nil || len(r.b) < 4 {
		r.err = errShort
		return 0
	}
	v := binary.BigEndian.Uint32(r.b)
	r.b = r.b[4:]
	return v
}

func (r *wireReader) string() []byte {
	n := r.uint32()
	if r.err != nil || uint64(n) > uint64(len(r.b)) {
		r.err = errShort
		return nil
	}
	s := r.b[:n]
	r.b = r.b[n:]
	return s
}

func (r *wireReader) mpint() *big.Int {
	return new(big.Int).SetBytes(r.string())
}

func appendString(b, s []byte) []byte {
	b = binary.BigEndian.AppendUint32(b, uint32(len(s))) //nolint:gosec // key fields are far below 4 GiB
	return append(b, s...)
}

func appendMpint(b []byte, n *big.Int) []byte {
	raw := n.Bytes()
	if len(raw) > 0 && raw[0]&0x80 != 0 {
		raw = append([]byte{0}, raw...)
	}
	return appendString(b, raw)
}

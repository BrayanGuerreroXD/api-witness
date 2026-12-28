package scenario

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strconv"
)

// maxRandomInt is the largest value of {{$randomInt}}; the smallest is 1.
const maxRandomInt = 1_000_000_000

// Generators returns the names usable as {{$name}}.
func Generators() []string { return []string{"uuid", "timestamp", "randomEmail", "randomInt"} }

// generate returns a new value:
//
//   - $uuid: a random (version 4) UUID;
//   - $timestamp: the current time in seconds since 1970, a number;
//   - $randomEmail: an address under example.com;
//   - $randomInt: a number from 1 to 1000000000.
func (r *Resolver) generate(ref Ref) (any, error) {
	if !slices.Contains(Generators(), ref.Name) {
		return nil, &UndefinedError{ref}
	}
	if ref.Name == "timestamp" {
		return json.Number(strconv.FormatInt(r.clock().Unix(), 10)), nil
	}
	var b [16]byte
	if _, err := io.ReadFull(r.random, b[:]); err != nil {
		return nil, fmt.Errorf("generate %s: %w", ref, err)
	}
	switch ref.Name {
	case "uuid":
		b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
		return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
	case "randomEmail":
		return fmt.Sprintf("user-%x@example.com", b[:8]), nil
	default:
		n := binary.BigEndian.Uint64(b[:8])%maxRandomInt + 1
		return json.Number(strconv.FormatUint(n, 10)), nil
	}
}

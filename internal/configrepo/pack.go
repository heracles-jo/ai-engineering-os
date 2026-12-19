package configrepo

import (
	"bufio"
	"compress/zlib"
	"encoding/binary"
	"io"
)

// What a pack may ask of the server before git is given it. A pack says how
// large each of its objects is once unpacked, and a delta says how large
// the object it makes is; git holds such an object in memory whole. A pack
// of a kilobyte can ask for gigabytes that way, so the sizes are read here
// first and a pack that asks for too much never reaches git.
const (
	// maxObjectBytes is the largest object a pack may hold or make. It is
	// above the limit for one file, so that a file somewhat too large is
	// still refused by name.
	maxObjectBytes = 4 * maxFileBytes
	// maxUnpackedBytes is what all objects of a pack may come to: those
	// it holds, those its deltas make, and those of the repository its
	// deltas are made against.
	maxUnpackedBytes = 4 * maxTotalBytes
	// maxPackObjects is how many objects a pack may hold: every file and
	// every directory of the largest revision, with room.
	maxPackObjects = 50_000
)

const (
	packCommit   = 1
	packTree     = 2
	packBlob     = 3
	packTag      = 4
	packOfsDelta = 6
	packRefDelta = 7
)

// inspectPack reads a version 2 pack from r to its end and returns the
// rule it breaks, "" for none. It checks the shape of the pack and the
// sizes it declares; whether the objects are sound is git's to say.
//
// The pack must end where r ends: bytes after it belong to nothing.
func inspectPack(r *bufio.Reader) string {
	var head [12]byte
	if _, err := io.ReadFull(r, head[:]); err != nil || string(head[:4]) != "PACK" {
		return "bundle.invalid"
	}
	if v := binary.BigEndian.Uint32(head[4:8]); v != 2 {
		return "bundle.invalid"
	}
	count := binary.BigEndian.Uint32(head[8:12])
	if count > maxPackObjects {
		return "bundle.unpacked_too_large"
	}
	var inflater io.ReadCloser
	budget := int64(maxUnpackedBytes)
	for range count {
		kind, size, ok := packEntryHeader(r)
		if !ok {
			return "bundle.invalid"
		}
		switch kind {
		case packCommit, packTree, packBlob:
		case packOfsDelta:
			// The distance back to the base: a number of any length.
			for i := 0; ; i++ {
				b, err := r.ReadByte()
				if err != nil || i > 9 {
					return "bundle.invalid"
				}
				if b&0x80 == 0 {
					break
				}
			}
		case packRefDelta:
			if _, err := r.Discard(20); err != nil {
				return "bundle.invalid"
			}
		default:
			// A tag, or a type git does not have. A revision is a commit,
			// trees and files.
			return "bundle.invalid"
		}
		if size > maxObjectBytes {
			return "bundle.object_too_large"
		}
		budget -= size

		// The object, or the delta: a zlib stream of exactly size bytes.
		if inflater == nil {
			z, err := zlib.NewReader(r)
			if err != nil {
				return "bundle.invalid"
			}
			inflater = z
		} else if err := inflater.(zlib.Resetter).Reset(r, nil); err != nil {
			return "bundle.invalid"
		}
		var start [20]byte
		n, err := io.ReadFull(inflater, start[:min(size, int64(len(start)))])
		if err != nil {
			return "bundle.invalid"
		}
		// One byte more than declared is asked for: a stream that has it
		// is longer than it said.
		rest, err := io.Copy(io.Discard, io.LimitReader(inflater, size-int64(n)+1))
		if err != nil || int64(n)+rest != size {
			return "bundle.invalid"
		}
		if kind == packOfsDelta || kind == packRefDelta {
			// A delta begins with the size of what it is made against and
			// the size of what it makes.
			base, used, ok := deltaSize(start[:n])
			if !ok {
				return "bundle.invalid"
			}
			result, _, ok := deltaSize(start[used:n])
			if !ok {
				return "bundle.invalid"
			}
			if base > maxObjectBytes || result > maxObjectBytes {
				return "bundle.object_too_large"
			}
			budget -= result
			if kind == packRefDelta {
				// The base may be an object of the repository, which git
				// then copies beside the pack.
				budget -= base
			}
		}
		if budget < 0 {
			return "bundle.unpacked_too_large"
		}
	}
	// The checksum of the pack, which git verifies, and then nothing.
	if _, err := r.Discard(20); err != nil {
		return "bundle.invalid"
	}
	if _, err := r.ReadByte(); err != io.EOF {
		return "bundle.invalid"
	}
	return ""
}

// packEntryHeader reads the type of an object and its unpacked size.
func packEntryHeader(r *bufio.Reader) (kind int, size int64, ok bool) {
	b, err := r.ReadByte()
	if err != nil {
		return 0, 0, false
	}
	kind = int(b>>4) & 7
	size = int64(b & 0x0f)
	for shift := 4; b&0x80 != 0; shift += 7 {
		if b, err = r.ReadByte(); err != nil || shift > 60 {
			return 0, 0, false
		}
		size |= int64(b&0x7f) << shift
	}
	if size < 0 {
		return 0, 0, false
	}
	return kind, size, true
}

// deltaSize reads one of the two sizes a delta begins with and says how
// many bytes it took.
func deltaSize(p []byte) (size int64, used int, ok bool) {
	for shift := 0; used < len(p); shift += 7 {
		b := p[used]
		used++
		if shift > 56 {
			return 0, 0, false
		}
		size |= int64(b&0x7f) << shift
		if b&0x80 == 0 {
			return size, used, true
		}
	}
	return 0, 0, false
}

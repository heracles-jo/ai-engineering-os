package configspec

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"encoding/hex"
	"io"
)

// What a pack may ask of whoever reads it before git is given it. A pack says how
// large each of its objects is once unpacked, and a delta says how large
// the object it makes is; git holds such an object in memory whole. A pack
// of a kilobyte can ask for gigabytes that way, so the sizes are read here
// first and a pack that asks for too much never reaches git.
const (
	// MaxObjectBytes is the largest object a pack may hold or make. It is
	// above the limit for one file, so that a file somewhat too large is
	// still refused by name.
	MaxObjectBytes = 4 * MaxFileBytes
	// MaxUnpackedBytes is what all objects of a pack may come to: those
	// it holds, those its deltas make, and those of the repository its
	// deltas are made against.
	MaxUnpackedBytes = 4 * MaxTotalBytes
	// MaxPackObjects is how many objects a pack may hold: every file and
	// every directory of the largest revision, with room.
	MaxPackObjects = 50_000
)

// The kinds of entry a pack has.
const (
	PackCommit   = 1
	PackTree     = 2
	PackBlob     = 3
	PackTag      = 4
	PackOfsDelta = 6
	PackRefDelta = 7
)

// InspectPack reads a version 2 pack from r to its end and returns the
// rule it breaks, "" for none. It checks the shape of the pack and the
// sizes it declares; whether the objects are sound is git's to say.
//
// The pack must end where r ends: bytes after it belong to nothing.
func InspectPack(r *bufio.Reader) string {
	rule, _ := readPack(r, nil, nil)
	return rule
}

// PackEntry is an object of a pack as it is written there: whole, or the delta
// that makes it of another. That is the one Back bytes before At, or the one
// whose id is Base.
type PackEntry struct {
	Kind    int
	At      int64
	Back    int64
	Base    string
	Content []byte
}

// ReadPack reads a pack as InspectPack does, and gives each entry to visit. An
// error is that of visit, which ends it.
func ReadPack(pack []byte, visit func(PackEntry) error) (rule string, err error) {
	in := bytes.NewReader(pack)
	r := bufio.NewReader(in)
	return readPack(r, func() int64 { return int64(len(pack) - in.Len() - r.Buffered()) }, visit)
}

// readPack is both. Without visit nothing of an entry is kept, and at is not
// asked: it says how much of the pack was read.
func readPack(r *bufio.Reader, at func() int64, visit func(PackEntry) error) (rule string, err error) {
	var head [12]byte
	if _, err := io.ReadFull(r, head[:]); err != nil || string(head[:4]) != "PACK" {
		return "bundle.invalid", nil
	}
	if v := binary.BigEndian.Uint32(head[4:8]); v != 2 {
		return "bundle.invalid", nil
	}
	count := binary.BigEndian.Uint32(head[8:12])
	if count > MaxPackObjects {
		return "bundle.unpacked_too_large", nil
	}
	var inflater io.ReadCloser
	budget := int64(MaxUnpackedBytes)
	for range count {
		var e PackEntry
		if visit != nil {
			e.At = at()
		}
		kind, size, ok := packEntryHeader(r)
		if !ok {
			return "bundle.invalid", nil
		}
		switch kind {
		case PackCommit, PackTree, PackBlob:
		case PackOfsDelta:
			// The distance back to the base: a number of any length.
			for i := 0; ; i++ {
				b, err := r.ReadByte()
				if err != nil || i > 9 {
					return "bundle.invalid", nil
				}
				e.Back = min(e.Back<<7|int64(b&0x7f), 1<<40) // no pack is as long
				if b&0x80 == 0 {
					break
				}
				e.Back++
			}
		case PackRefDelta:
			var base [20]byte
			if _, err := io.ReadFull(r, base[:]); err != nil {
				return "bundle.invalid", nil
			}
			e.Base = hex.EncodeToString(base[:])
		default:
			// A tag, or a type git does not have. A revision is a commit,
			// trees and files.
			return "bundle.invalid", nil
		}
		if size > MaxObjectBytes {
			return "bundle.object_too_large", nil
		}
		budget -= size

		// The object, or the delta: a zlib stream of exactly size bytes.
		if inflater == nil {
			z, err := zlib.NewReader(r)
			if err != nil {
				return "bundle.invalid", nil
			}
			inflater = z
		} else if err := inflater.(zlib.Resetter).Reset(r, nil); err != nil {
			return "bundle.invalid", nil
		}
		var start [20]byte
		n, err := io.ReadFull(inflater, start[:min(size, int64(len(start)))])
		if err != nil {
			return "bundle.invalid", nil
		}
		// One byte more than declared is asked for: a stream that has it
		// is longer than it said.
		var content bytes.Buffer
		keep := io.Discard
		if visit != nil {
			content.Grow(int(size) + bytes.MinRead)
			content.Write(start[:n])
			keep = &content
		}
		rest, err := io.Copy(keep, io.LimitReader(inflater, size-int64(n)+1))
		if err != nil || int64(n)+rest != size {
			return "bundle.invalid", nil
		}
		if kind == PackOfsDelta || kind == PackRefDelta {
			// A delta begins with the size of what it is made against and
			// the size of what it makes.
			base, used, ok := deltaSize(start[:n])
			if !ok {
				return "bundle.invalid", nil
			}
			result, _, ok := deltaSize(start[used:n])
			if !ok {
				return "bundle.invalid", nil
			}
			if base > MaxObjectBytes || result > MaxObjectBytes {
				return "bundle.object_too_large", nil
			}
			budget -= result
			if kind == PackRefDelta {
				// The base may be an object of the repository, which git
				// then copies beside the pack.
				budget -= base
			}
		}
		if budget < 0 {
			return "bundle.unpacked_too_large", nil
		}
		if visit != nil {
			e.Kind, e.Content = kind, content.Bytes()
			if err := visit(e); err != nil {
				return "", err
			}
		}
	}
	// The checksum of the pack, which git verifies, and then nothing.
	if _, err := r.Discard(20); err != nil {
		return "bundle.invalid", nil
	}
	if _, err := r.ReadByte(); err != io.EOF {
		return "bundle.invalid", nil
	}
	return "", nil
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

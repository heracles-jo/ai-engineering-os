package configspec

import (
	"bytes"
	"regexp"
	"unicode/utf8"
)

// ContentViolation is one rule the content of a file breaks. Line is the
// line it was found on, zero when the rule is about the whole file.
type ContentViolation struct {
	Rule string
	Line int
}

// A path that only exists on one machine: a home directory by its full
// name. "~/" and "$HOME" mean the same on every machine and are accepted.
//
// Two forms. The Windows one is unmistakable. The other, /Users/<name>
// and /home/<name>, also occurs inside things that are no path of this
// machine: the path of a URL (https://host/home/news) and a path relative
// to somewhere (docs/home/intro.md). So it counts when it starts the path
// (after a space, a quote, "=", "@", "(" and the like), when the path it
// is in is absolute (/mnt/c/Users/x, /export/home/x) and when it follows
// an option letter (-I/Users/x). A name that is a placeholder (<name>,
// $USER) is no name.
var (
	homePath    = regexp.MustCompile("/(?:Users|home)/[^/\\s\"'`<>|*?:;,()\\[\\]{}$%\\\\]+")
	windowsHome = regexp.MustCompile("(?i)[a-z]:[\\\\/]+users[\\\\/]+[^\\\\/\\s\"'`<>|*?:;,()\\[\\]{}$%]+")
)

// HasDevicePath reports whether a line names a home directory of one
// machine.
func HasDevicePath(line []byte) bool {
	if windowsHome.Match(line) {
		return true
	}
	for _, at := range homePath.FindAllIndex(line, -1) {
		// The path this is part of: back over what a path is made of.
		start := at[0]
		for start > 0 && isPathByte(line[start-1]) {
			start--
		}
		before := line[start:at[0]]
		switch {
		case len(before) == 0:
			return true
		case bytes.HasPrefix(before, []byte("//")) && start > 0 && line[start-1] == ':':
			// scheme://host/home/x. Only a file URL is a path here.
			if bytes.HasSuffix(line[:start], []byte("file:")) {
				return true
			}
		case before[0] == '/' || before[0] == '-':
			return true
		}
	}
	return false
}

func isPathByte(c byte) bool {
	return c == '/' || c == '.' || c == '_' || c == '-' || c == '~' || c == '+' ||
		(c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c >= 0x80
}

// IsText reports whether content is what a revision may hold: UTF-8
// without a NUL.
func IsText(content []byte) bool {
	return utf8.Valid(content) && bytes.IndexByte(content, 0) < 0
}

// CheckContent returns what the content of one file breaks, in the order
// of its lines. It is every rule about content that needs nothing but the
// content: the Control Plane checks more (secrets), a Worker checks this
// much before it sends a file.
func CheckContent(content []byte) []ContentViolation {
	if !IsText(content) {
		return []ContentViolation{{Rule: "content.not_text"}}
	}
	var out []ContentViolation
	line := 0
	for len(content) > 0 {
		line++
		var text []byte
		if i := bytes.IndexByte(content, '\n'); i >= 0 {
			text, content = content[:i], content[i+1:]
		} else {
			text, content = content, nil
		}
		if HasDevicePath(text) {
			out = append(out, ContentViolation{Rule: "content.device_path", Line: line})
		}
	}
	return out
}

// Persists terminal bytes in numbered chunks under the session's private directory.
// Readers page backward from a byte offset; retained data has a fixed per-session ceiling.
package terminal

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const chunkSize = 32768
const chunkLimit = 256

// Readline toggles bracketed paste around each prompt. Keep literal printable text.
const pasteOn = "\x1b[?2004h"
const pasteOff = "\x1b[?2004l"

var pasteModes = strings.NewReplacer(pasteOn, "", pasteOff, "")

type scrollback struct {
	dir    string
	offset int64
}

func (b *scrollback) Write(data []byte) (int, error) {
	count := len(data)
	for len(data) > 0 {
		index := b.offset / chunkSize
		used := int(b.offset % chunkSize)
		size := min(len(data), chunkSize-used)
		name := filepath.Join(b.dir, fmt.Sprintf("output-%016x", index))
		if used == 0 && index >= chunkLimit {
			_ = os.Remove(filepath.Join(b.dir, fmt.Sprintf("output-%016x", index-chunkLimit)))
		}
		f, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
		if err != nil {
			return count, nil
		}
		n, err := f.Write(data[:size])
		_ = f.Close()
		b.offset += int64(n)
		if err != nil || n != size {
			return count, nil
		}
		data = data[size:]
	}
	return count, nil
}
func readOutput(dir, cursor string) (string, string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", "", err
	}
	var pages []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "output-") {
			pages = append(pages, e.Name())
		}
	}
	if len(pages) == 0 {
		return "No retained output", "", nil
	}
	sort.Strings(pages)
	first, _ := strconv.ParseInt(strings.TrimPrefix(pages[0], "output-"), 16, 64)
	last, _ := strconv.ParseInt(strings.TrimPrefix(pages[len(pages)-1], "output-"), 16, 64)
	info, err := os.Stat(filepath.Join(dir, pages[len(pages)-1]))
	if err != nil {
		return "", "", err
	}
	limit := last*chunkSize + info.Size()
	end := limit
	if cursor != "" {
		end, err = strconv.ParseInt(cursor, 10, 64)
		if err != nil {
			return "", "", err
		}
	}
	if end < 0 || end > limit {
		return "", "", errors.New("invalid terminal history position")
	}
	if end <= first*chunkSize {
		return "End of retained output", "", nil
	}
	// Look back far enough to keep a UTF-8 rune or paste switch on one
	// page. A read can cross at most one storage chunk boundary.
	start := max(first*chunkSize, end-4096)
	base := max(first*chunkSize, start-int64(len(pasteOn)-1))
	data := make([]byte, end-base)
	for pos := base; pos < end; {
		size := min(end-pos, chunkSize-pos%chunkSize)
		f, err := os.Open(filepath.Join(dir, fmt.Sprintf("output-%016x", pos/chunkSize)))
		if err != nil {
			return "", "", err
		}
		_, err = f.ReadAt(data[pos-base:pos-base+size], pos%chunkSize)
		_ = f.Close()
		if err != nil {
			return "", "", err
		}
		pos += size
	}
	// A split switch belongs entirely to the preceding page, like a split rune.
	window := string(data)
	for pos := base; pos < start; pos++ {
		tail := window[pos-base:]
		if (strings.HasPrefix(tail, pasteOn) || strings.HasPrefix(tail, pasteOff)) && pos+int64(len(pasteOn)) > start {
			start = pos + int64(len(pasteOn))
			break
		}
		_, size := utf8.DecodeRune(data[pos-base:])
		if pos+int64(size) > start {
			start = pos + int64(size)
			break
		}
	}
	// Render inert text. Control data is never interpreted by the host console or the clipboard.
	value := strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' || !unicode.IsControl(r) {
			return r
		}
		return -1
	}, pasteModes.Replace(window[start-base:]))
	next := ""
	if start > first*chunkSize {
		next = strconv.FormatInt(start, 10)
	}
	return value, next, nil
}

package knowledge

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// Local lexical mode counts Unicode code points, not provider tokens.
const ChunkVersion = "md-rune-512-v1"
const Tokenizer = "unicode-codepoint-v1"
const chunkLimit = 512

type Chunk struct {
	ID, DocumentID, Text, Hash          string
	HeadingPath                         []string
	Ordinal, StartLine, EndLine, Tokens int
}

func compact(v any) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
	return bytes.TrimSuffix(b.Bytes(), []byte("\n"))
}
func hash(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

type section struct {
	start int
	path  []string
}

func sections(body string, canonicalRoot bool) ([]section, map[int]bool) {
	data := []byte(body)
	tree := goldmark.DefaultParser().Parse(text.NewReader(data))
	out := []section{{0, []string{}}}
	var levels []int
	var headings []string
	if canonicalRoot {
		headings = []string{}
	}
	counts := map[string]int{}
	used := map[string]bool{}
	breaks := map[int]bool{}
	for n := tree.FirstChild(); n != nil; n = n.NextSibling() {
		// Prefer a boundary before a top-level block to keep short fences and
		// lists together even when their contents contain blank lines.
		first := n
		for first != nil && first.Lines().Len() == 0 {
			first = first.FirstChild()
			if first != nil && first.Type() == ast.TypeInline {
				first = nil
			}
		}
		if first != nil {
			offset := first.Lines().At(0).Start
			start := bytes.LastIndexByte(data[:offset], '\n') + 1
			if _, fenced := n.(*ast.FencedCodeBlock); fenced && start > 0 {
				start = bytes.LastIndexByte(data[:start-1], '\n') + 1
			}
			breaks[start] = true
		}
		h, ok := n.(*ast.Heading)
		if !ok || h.Lines().Len() == 0 {
			continue
		}
		title := strings.TrimSpace(string(h.Lines().Value(data)))
		if title == "" {
			continue
		}
		offset := h.Lines().At(0).Start
		start := bytes.LastIndexByte(data[:offset], '\n') + 1
		for len(levels) > 0 && levels[len(levels)-1] >= h.Level {
			levels = levels[:len(levels)-1]
			headings = headings[:len(headings)-1]
		}
		key := string(compact([]any{headings, title}))
		label := title
		for {
			counts[key]++
			if counts[key] > 1 {
				label = fmt.Sprintf("%s [%d]", title, counts[key])
			}
			k := string(compact([]any{headings, label}))
			if !used[k] {
				used[k] = true
				break
			}
		}
		headings = append(headings, label)
		levels = append(levels, h.Level)
		out = append(out, section{start, append([]string{}, headings...)})
	}
	return out, breaks
}

// splitAt prefers paragraph breaks, then line boundaries. Oversize lines
// split only at Unicode boundaries, preserving all bytes of the section.
func splitAt(s string, offset int, breaks map[int]bool) int {
	count, line, paragraph, block := 0, 0, 0, 0
	for i, r := range s {
		if count == chunkLimit {
			if block > 0 {
				return block
			}
			if paragraph > 0 {
				return paragraph
			}
			if line > 0 {
				return line
			}
			return i
		}
		count++
		if r == '\n' {
			line = i + 1
			if breaks[offset+line] {
				block = line
			}
			if i > 0 && s[i-1] == '\n' {
				paragraph = line
			}
		}
	}
	return len(s)
}

// Keep the v1 addresses of every publishable document. In v1 the first
// heading has a nil parent while later top-level headings have an empty
// parent. Only re-split when that distinction would violate chunk uniqueness.
func SplitDocument(d Document) []Chunk {
	chunks := splitDocument(d, false)
	seen := make(map[string]struct{}, len(chunks))
	for _, c := range chunks {
		if _, exists := seen[c.ID]; exists {
			return splitDocument(d, true)
		}
		seen[c.ID] = struct{}{}
	}
	return chunks
}

func splitDocument(d Document, canonicalRoot bool) []Chunk {
	var breaks map[int]bool
	ss := []section{{0, []string{}}}
	if d.Type != "change" {
		ss, breaks = sections(d.Body, canonicalRoot)
	}
	line := d.BodyLine
	var chunks []Chunk
	for i, sec := range ss {
		end := len(d.Body)
		if i+1 < len(ss) {
			end = ss[i+1].start
		}
		remaining := d.Body[sec.start:end]
		for ordinal := 0; len(remaining) > 0; ordinal++ {
			size := len(remaining)
			if d.Type != "change" {
				size = splitAt(remaining, end-len(remaining), breaks)
			}
			body := remaining[:size]
			remaining = remaining[size:]
			next := line + strings.Count(body, "\n")
			last := next
			if strings.HasSuffix(body, "\n") {
				last--
			}
			digest := hash([]byte(body))
			id := hash(compact([]any{d.ID, sec.path, ordinal, digest, ChunkVersion}))
			chunks = append(chunks, Chunk{ID: id, DocumentID: d.ID, Text: body, Hash: digest, HeadingPath: sec.path, Ordinal: ordinal, StartLine: line, EndLine: last, Tokens: utf8.RuneCountInString(body)})
			line = next
		}
	}
	return chunks
}

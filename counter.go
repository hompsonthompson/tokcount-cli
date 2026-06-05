package main

import (
	"math"
	"unicode/utf8"
)

// Class groups runes by the rough number of tokens a byte-pair model spends on
// them. The mapping is deliberately coarse: it needs to be stable across
// corpora, not exact for any single vocabulary.
type Class int

const (
	// ClassSpace covers spaces, tabs and line breaks, which usually fold into
	// the neighbouring token.
	ClassSpace Class = iota
	// ClassWord covers ASCII letters, digits and the underscore.
	ClassWord
	// ClassPunct covers the remaining ASCII symbols plus any invalid byte.
	ClassPunct
	// ClassWide covers CJK, Hangul and compatibility ideographs.
	ClassWide
)

// Weight returns the estimated tokens charged for one rune of the class.
func (c Class) Weight() float64 {
	switch c {
	case ClassWord:
		return 0.25
	case ClassPunct:
		return 0.5
	case ClassWide:
		return 1.5
	default:
		return 0
	}
}

// Classify maps a rune onto its token class.
func Classify(r rune) Class {
	switch {
	case r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\v' || r == '\f':
		return ClassSpace
	case r < utf8.RuneSelf:
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' {
			return ClassWord
		}
		return ClassPunct
	case r >= 0x2E80 && r <= 0x9FFF:
		return ClassWide
	case r >= 0xAC00 && r <= 0xD7A3:
		return ClassWide
	case r >= 0xF900 && r <= 0xFAFF:
		return ClassWide
	default:
		return ClassPunct
	}
}

// Stats describes one counted file.
type Stats struct {
	Path        string  `json:"path"`
	Bytes       int     `json:"bytes"`
	Runes       int     `json:"runes"`
	Lines       int     `json:"lines"`
	Tokens      int     `json:"tokens"`
	BytesPerTok float64 `json:"bytes_per_token"`
}

// Count walks data rune by rune and accumulates the heuristic token estimate.
// Invalid UTF-8 is charged as punctuation so the totals stay finite.
func Count(path string, data []byte) Stats {
	stats := Stats{Path: path, Bytes: len(data)}
	acc := 0.0
	for len(data) > 0 {
		r, size := utf8.DecodeRune(data)
		data = data[size:]
		stats.Runes++
		if r == '\n' {
			stats.Lines++
		}
		if r == utf8.RuneError && size == 1 {
			acc += ClassPunct.Weight()
			continue
		}
		acc += Classify(r).Weight()
	}
	if stats.Bytes > 0 && stats.Lines == 0 {
		stats.Lines = 1
	}
	stats.Tokens = int(math.Round(acc))
	stats.BytesPerTok = ratio(stats.Bytes, stats.Tokens)
	return stats
}

// Total merges per-file stats into one aggregate record.
func Total(files []Stats) Stats {
	total := Stats{Path: "total"}
	for _, f := range files {
		total.Bytes += f.Bytes
		total.Runes += f.Runes
		total.Lines += f.Lines
		total.Tokens += f.Tokens
	}
	total.BytesPerTok = ratio(total.Bytes, total.Tokens)
	return total
}

// ratio returns bytes per token rounded to two decimals, or zero when empty.
func ratio(size, tokens int) float64 {
	if tokens <= 0 {
		return 0
	}
	return math.Round(float64(size)/float64(tokens)*100) / 100
}

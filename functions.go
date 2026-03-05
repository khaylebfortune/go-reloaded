package main

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// ============================================================
// 1. HEX AND BINARY CONVERSION
// ============================================================
//
// Finds "1E (hex)" or "10 (bin)" and replaces with decimal.
//
// Edge cases handled:
//   - Multiple (hex) or (bin) in the same line
//   - Invalid numbers (e.g. "ZZ (hex)") are left unchanged
//   - Mixed: "42 (hex) and 10 (bin)" both get converted
func applyHexBin(text string) string {
	re := regexp.MustCompile(`(\S+)\s+\((hex|bin)\)`)

	return re.ReplaceAllStringFunc(text, func(match string) string {
		parts := re.FindStringSubmatch(match)
		word := parts[1]
		flag := parts[2]

		var base int
		if flag == "hex" {
			base = 16
		} else {
			base = 2
		}

		val, err := strconv.ParseInt(word, base, 64)
		if err != nil {
			return match
		}
		return strconv.FormatInt(val, 10)
	})
}

// ============================================================
// 2. CASE TRANSFORMATIONS — (up), (low), (cap)
// ============================================================
//
// Modifies word(s) before the flag.
// Optional count: (up, 3) affects the 3 words before it.
//
// Edge cases handled:
//   - (cap, 6) with exactly 6 words before it
//   - Count larger than available words (caps at word count)
//   - Multiple flags in one line (processed left to right)
//   - Preserves original whitespace (tabs, multiple spaces, newlines)
//   - (low, 3) on "IT WAS THE" → "it was the"
func applyCase(text string) string {
	re := regexp.MustCompile(`\s*\((up|low|cap)(?:,\s*(\d+))?\)`)

	for re.MatchString(text) {
		loc := re.FindStringIndex(text)
		if loc == nil {
			break
		}

		matches := re.FindStringSubmatch(text[loc[0]:loc[1]])
		flag := matches[1]
		countStr := matches[2]

		count := 1
		if countStr != "" {
			count, _ = strconv.Atoi(countStr)
		}

		before := text[:loc[0]]
		after := text[loc[1]:]

		words := strings.Fields(before)

		if count > len(words) {
			count = len(words)
		}

		startIdx := len(words) - count
		for i := startIdx; i < len(words); i++ {
			switch flag {
			case "up":
				words[i] = strings.ToUpper(words[i])
			case "low":
				words[i] = strings.ToLower(words[i])
			case "cap":
				words[i] = capitalize(words[i])
			}
		}

		text = rebuildWithOriginalSpaces(before, words) + after
	}
	return text
}

// rebuildWithOriginalSpaces replaces words while keeping whitespace intact.
// Walks char by char: whitespace is kept as-is, words are swapped with new versions.
func rebuildWithOriginalSpaces(original string, newWords []string) string {
	var result strings.Builder
	wordIdx := 0
	runes := []rune(original)
	i := 0

	for i < len(runes) {
		if unicode.IsSpace(runes[i]) {
			result.WriteRune(runes[i])
			i++
		} else {
			for i < len(runes) && !unicode.IsSpace(runes[i]) {
				i++
			}
			if wordIdx < len(newWords) {
				result.WriteString(newWords[wordIdx])
				wordIdx++
			}
		}
	}
	return result.String()
}

// capitalize uppercases the first letter, lowercases the rest.
// "bridge" → "Bridge", "HELLO" → "Hello"
func capitalize(s string) string {
	if len(s) == 0 {
		return s
	}
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	for i := 1; i < len(runes); i++ {
		runes[i] = unicode.ToLower(runes[i])
	}
	return string(runes)
}

// ============================================================
// 3. PUNCTUATION SPACING
// ============================================================
//
// Removes spaces before punctuation, ensures space after.
//
// Edge cases handled:
//   - Groups like "..." and "!!" stay together
//   - "word , ." → "word,." (multiple passes needed)
//   - Punctuation at end of text (no space added after)
//   - Punctuation before newline (no space added)
//   - Punctuation before a quote mark (no space added)
func fixPunctuation(text string) string {
	// Pass 1: Remove spaces before punctuation (loop until stable)
	punctRe := regexp.MustCompile(`\s+([.,:;!?])`)
	prev := ""
	for prev != text {
		prev = text
		text = punctRe.ReplaceAllString(text, "$1")
	}

	// Pass 2: Add space after punctuation if next char is a normal character
	punctAfterRe := regexp.MustCompile(`([.,:;!?])([^\s.,:;!?\n'"])`)
	text = punctAfterRe.ReplaceAllString(text, "$1 $2")

	return text
}

// ============================================================
// 4. QUOTE FORMATTING
// ============================================================
//
// Removes extra spaces inside single-quote pairs: ' word ' → 'word'
//
// Edge cases handled:
//   - Single word: "' awesome '" → "'awesome'"
//   - Multiple words: "' hello world '" → "'hello world'"
//   - No extra spaces: "'already'" → "'already'" (unchanged)
//   - Multiple quote pairs in one line
func fixQuotes(text string) string {
	re := regexp.MustCompile(`'\s*(.*?)\s*'`)

	return re.ReplaceAllStringFunc(text, func(match string) string {
		inner := re.FindStringSubmatch(match)
		if len(inner) > 1 {
			content := strings.TrimSpace(inner[1])
			return "'" + content + "'"
		}
		return match
	})
}

// ============================================================
// 5. ARTICLE CORRECTION — "a" → "an"
// ============================================================
//
// Converts "a" to "an" before words starting with a vowel or 'h'.
//
// Edge cases handled:
//   - Uppercase "A" → "An"
//   - Lowercase "a" → "an"
//   - Word boundary ensures "a" inside "banana" is NOT matched
//   - "a car" stays "a car" (c is not a vowel/h)
//   - "a hour" → "an hour" (h triggers conversion)
//   - "a umbrella" → "an umbrella"
func fixArticles(text string) string {
	re := regexp.MustCompile(`\b([Aa])\s+([aeiouhAEIOUH]\w*)`)

	return re.ReplaceAllStringFunc(text, func(match string) string {
		parts := re.FindStringSubmatch(match)
		article := parts[1]
		nextWord := parts[2]

		if article == "A" {
			return "An " + nextWord
		}
		return "an " + nextWord
	})
}

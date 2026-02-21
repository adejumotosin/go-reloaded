package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . <input_file> <output_file>")
		os.Exit(1)
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	result := ProcessText(string(data))

	err = os.WriteFile(outputFile, []byte(result), 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
		os.Exit(1)
	}
}

// ProcessText applies all text transformations in the correct order.
func ProcessText(text string) string {
	text = convertHex(text)
	text = convertBin(text)
	text = applyCaseFlags(text)
	text = fixPunctuation(text)
	text = fixQuotes(text)
	text = fixArticles(text)
	// Clean up any extra whitespace that may have been introduced
	text = cleanSpaces(text)
	return text
}

// convertHex replaces "word (hex)" with the decimal value of the hex word.
func convertHex(text string) string {
	re := regexp.MustCompile(`(\b[0-9a-fA-F]+)\s+\(hex\)`)
	return re.ReplaceAllStringFunc(text, func(match string) string {
		sub := re.FindStringSubmatch(match)
		val, err := strconv.ParseInt(sub[1], 16, 64)
		if err != nil {
			return match
		}
		return strconv.FormatInt(val, 10)
	})
}

// convertBin replaces "word (bin)" with the decimal value of the binary word.
func convertBin(text string) string {
	re := regexp.MustCompile(`(\b[01]+)\s+\(bin\)`)
	return re.ReplaceAllStringFunc(text, func(match string) string {
		sub := re.FindStringSubmatch(match)
		val, err := strconv.ParseInt(sub[1], 2, 64)
		if err != nil {
			return match
		}
		return strconv.FormatInt(val, 10)
	})
}

// applyCaseFlags handles (up), (low), (cap) and their numbered variants (up, N).
func applyCaseFlags(text string) string {
	// Process one flag at a time, always finding the first match
	reNum := regexp.MustCompile(`(?i)\((up|low|cap),\s*(\d+)\)`)
	reSimple := regexp.MustCompile(`(?i)\((up|low|cap)\)`)

	// Handle numbered variants first
	for {
		loc := reNum.FindStringIndex(text)
		if loc == nil {
			break
		}
		match := text[loc[0]:loc[1]]
		sub := reNum.FindStringSubmatch(match)
		flag := strings.ToLower(sub[1])
		n, _ := strconv.Atoi(sub[2])
		text = transformPrevWords(text, loc[0], loc[1], flag, n)
	}

	// Handle simple variants
	for {
		loc := reSimple.FindStringIndex(text)
		if loc == nil {
			break
		}
		match := text[loc[0]:loc[1]]
		sub := reSimple.FindStringSubmatch(match)
		flag := strings.ToLower(sub[1])
		text = transformPrevWords(text, loc[0], loc[1], flag, 1)
	}

	return text
}

// transformPrevWords converts the N words before the flag located at
// text[flagStart:flagEnd], removes the flag, and returns the modified text.
func transformPrevWords(text string, flagStart, flagEnd int, caseType string, n int) string {
	before := text[:flagStart]
	after := text[flagEnd:]

	// Trim trailing spaces between the last word and flag
	trimmedBefore := strings.TrimRight(before, " ")

	// Split the before part into words, keeping separators
	words, seps := splitKeepSeps(trimmedBefore)

	count := n
	if count > len(words) {
		count = len(words)
	}

	startIdx := len(words) - count
	for i := startIdx; i < len(words); i++ {
		switch caseType {
		case "up":
			words[i] = strings.ToUpper(words[i])
		case "low":
			words[i] = strings.ToLower(words[i])
		case "cap":
			words[i] = capitalize(words[i])
		}
	}

	// Reconstruct the before part
	var sb strings.Builder
	for i, w := range words {
		if i < len(seps) {
			sb.WriteString(seps[i])
		}
		sb.WriteString(w)
	}

	return sb.String() + after
}

// splitKeepSeps splits text into words and the separators between them.
// Returns words and seps such that: seps[0] + words[0] + seps[1] + words[1] + ...
// seps[0] is leading whitespace (may be empty).
func splitKeepSeps(text string) ([]string, []string) {
	var words []string
	var seps []string

	re := regexp.MustCompile(`\S+`)
	matches := re.FindAllStringIndex(text, -1)
	if len(matches) == 0 {
		return words, seps
	}

	// Leading separator
	seps = append(seps, text[:matches[0][0]])
	words = append(words, text[matches[0][0]:matches[0][1]])

	for i := 1; i < len(matches); i++ {
		seps = append(seps, text[matches[i-1][1]:matches[i][0]])
		words = append(words, text[matches[i][0]:matches[i][1]])
	}

	return words, seps
}

// capitalize uppercases the first letter of a word.
func capitalize(word string) string {
	if len(word) == 0 {
		return word
	}
	runes := []rune(word)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

// fixPunctuation ensures punctuation marks attach to the previous word with a
// space after, and handles groups of punctuation like "..." or "!?".
func fixPunctuation(text string) string {
	// Step 1: Handle groups of same punctuation (e.g., "..." or "!!!")
	// and mixed groups (e.g., "!?")
	// First, collect punctuation that is separated by spaces into groups
	// e.g., ". . ." -> "..."
	punctChars := `.!?;:,`

	// Collapse spaced-out punctuation groups: ". . ." -> "..."
	for _, p := range punctChars {
		ps := string(p)
		escaped := regexp.QuoteMeta(ps)
		// Match sequences like ". . ." (same punctuation separated by spaces)
		pattern := escaped + `(\s+` + escaped + `)+`
		re := regexp.MustCompile(pattern)
		text = re.ReplaceAllStringFunc(text, func(match string) string {
			// Count occurrences
			count := strings.Count(match, ps)
			return strings.Repeat(ps, count)
		})
	}

	// Step 2: Attach punctuation (or punctuation groups) to the previous word
	// Match: optional spaces, then one or more punctuation chars
	re := regexp.MustCompile(`\s+([` + regexp.QuoteMeta(punctChars) + `]+)`)
	text = re.ReplaceAllString(text, "$1")

	// Step 3: Ensure space after punctuation if followed by a non-punctuation character
	// But not at end of string
	re2 := regexp.MustCompile(`([` + regexp.QuoteMeta(punctChars) + `]+)([^\s` + regexp.QuoteMeta(punctChars) + `])`)
	text = re2.ReplaceAllString(text, "$1 $2")

	return text
}

// fixQuotes properly formats single quotes around words.
// ' word ' -> 'word'
// ' multiple words ' -> 'multiple words'
func fixQuotes(text string) string {
	// Find pairs of single quotes and fix spacing
	re := regexp.MustCompile(`'\s*(.*?)\s*'`)
	text = re.ReplaceAllString(text, "'$1'")
	return text
}

// fixArticles converts "a" to "an" before words starting with a vowel or 'h'.
func fixArticles(text string) string {
	re := regexp.MustCompile(`(?i)\b(a)\s+([aeiouhAEIOUH]\w*)`)
	text = re.ReplaceAllStringFunc(text, func(match string) string {
		sub := re.FindStringSubmatch(match)
		article := sub[1]
		word := sub[2]

		// Preserve original case of 'a'
		var newArticle string
		if article == "A" {
			newArticle = "An"
		} else {
			newArticle = "an"
		}

		return newArticle + " " + word
	})
	return text
}

// cleanSpaces normalizes multiple spaces into single spaces and trims.
func cleanSpaces(text string) string {
	// Replace multiple spaces with single space
	re := regexp.MustCompile(`\s{2,}`)
	text = re.ReplaceAllString(text, " ")
	text = strings.TrimSpace(text)
	return text
}

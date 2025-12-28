package regexutils

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"golang.org/x/text/unicode/norm"
)

var GlobalMapping = make(map[string]string)

func ResetGlobalMapping() {
	GlobalMapping = make(map[string]string)
}

func GetGlobalMapping() map[string]string {
	return GlobalMapping
}

// MatchPatternInText matches pattern in text with optional filter
// Now using standard regexp.
func MatchPatternInText(text string, pattern string, filterAccented bool) []string {
	// Normalize Unicode to NFC
	normalizedText := norm.NFC.String(text)
	
	re := regexp.MustCompile(pattern)
	matches := re.FindAllString(normalizedText, -1)

	if filterAccented {
		// Use (?i) for case insensitivity
		accentedRegex := regexp.MustCompile(`(?i)[àáảãạăằắẳẵặâầấẩẫậèéẻẽẹêềếểễệìíỉĩịòóỏõọôồốổỗộơờớởỡợùúủũụưừứửữựỳýỷỹỵđ]`)
		var filtered []string
		for _, match := range matches {
			if accentedRegex.MatchString(match) {
				filtered = append(filtered, match)
			}
		}
		return filtered
	}

	return matches
}

type Result struct {
	Text    string
	Mapping map[string]string
}

func ReplaceWithPlaceholders(text string, matches []string, placeholderPrefix string) Result {
	newText := text
	mapping := make(map[string]string)
	counter := 1

	// Deduplicate
	uniqueMap := make(map[string]bool)
	var uniqueMatches []string
	for _, m := range matches {
		m = strings.TrimSpace(m)
		if m != "" && !uniqueMap[m] {
			uniqueMap[m] = true
			uniqueMatches = append(uniqueMatches, m)
		}
	}

	// Sort by length descending
	sort.Slice(uniqueMatches, func(i, j int) bool {
		return len(uniqueMatches[i]) > len(uniqueMatches[j])
	})

	for _, match := range uniqueMatches {
		// Find all positions
		var positions []int
		searchText := newText
		offset := 0
		
		for {
			idx := strings.Index(searchText, match)
			if idx == -1 {
				break
			}
			
			actualIndex := offset + idx
			
			// Check if inside placeholder ${...}
			beforeText := newText[:actualIndex]
			lastPlaceholderStart := strings.LastIndex(beforeText, "${")
			
			isInside := false
			if lastPlaceholderStart != -1 {
				afterPlaceholderStart := newText[lastPlaceholderStart:]
				placeholderEnd := strings.Index(afterPlaceholderStart, "}")
				
				if placeholderEnd != -1 {
					if (lastPlaceholderStart + placeholderEnd) > actualIndex {
						isInside = true
					}
				}
			}
			
			if isInside {
				// Skip this instance
				searchText = searchText[idx+len(match):]
				offset += idx + len(match)
				continue
			}
			
			positions = append(positions, actualIndex)
			
			// Move past this match
			searchText = searchText[idx+len(match):]
			offset += idx + len(match)
		}
		
		if len(positions) > 0 {
			placeholder := fmt.Sprintf("${%s_%d}", placeholderPrefix, counter)
			
			// Replace from end to start
			for i := len(positions) - 1; i >= 0; i-- {
				pos := positions[i]
				newText = newText[:pos] + placeholder + newText[pos+len(match):]
			}
			
			mapping[placeholder] = match
			GlobalMapping[placeholder] = match
			counter++
		}
	}

	return Result{Text: newText, Mapping: mapping}
}

func MatchVietnameseNames(text string) Result {
	upper := "A-ZÀÁẢÃẠĂẰẮẲẴẶÂẦẤẨẪẬÈÉẺẼẸÊỀẾỂỄỆÌÍỈĨỊÒÓỎÕỌÔỒỐỔỖỘƠỜỚỞỠỢÙÚỦŨỤƯỪỨỬỮỰỲÝỶỸỴĐ"
	lower := "a-zàáảãạăằắẳẵặâầấẩẫậèéẻẽẹêềếểễệìíỉĩịòóỏõọôồốổỗộơờớởỡợùúủũụưừứửữựỳýỷỹỵđ"
	
	// Removed (?<!^) which is negative lookbehind.
	// We will manually filter out matches starting at index 0.
	pattern := fmt.Sprintf(`[%s][%s]{0,15}\s[%s][%s]{1,15}(?:\s[%s][%s]{1,15}){0,3}\s?`, upper, lower, upper, lower, upper, lower)
	
	normalizedText := norm.NFC.String(text)
	re := regexp.MustCompile(pattern)
	
	// Use FindAllStringIndex to get positions
	locs := re.FindAllStringIndex(normalizedText, -1)
	
	var matches []string
	accentedRegex := regexp.MustCompile(`(?i)[àáảãạăằắẳẵặâầấẩẫậèéẻẽẹêềếểễệìíỉĩịòóỏõọôồốổỗộơờớởỡợùúủũụưừứửữựỳýỷỹỵđ]`)

	for _, loc := range locs {
		start, end := loc[0], loc[1]
		
		// Emulate (?<!^): Skip if match starts at 0
		if start == 0 {
			continue
		}
		
		matchStr := normalizedText[start:end]
		
		// Apply accented filter
		if accentedRegex.MatchString(matchStr) {
			matches = append(matches, matchStr)
		}
	}
	
	return ReplaceWithPlaceholders(text, matches, "VIETNAMESE_NAME")
}

func MatchProductCodes(text string) Result {
	pattern := `[A-Z0-9]+`
	matchesRaw := MatchPatternInText(text, pattern, false)
	
	var matches []string
	hasDigit := regexp.MustCompile(`\d`)
	hasUpper := regexp.MustCompile(`[A-Z]`)
	
	for _, m := range matchesRaw {
		if hasDigit.MatchString(m) && hasUpper.MatchString(m) && len(m) >= 6 {
			matches = append(matches, m)
		}
	}
	
	return ReplaceWithPlaceholders(text, matches, "PRODUCT_CODE")
}

func MatchParenthesesContent(text string) Result {
	// Pattern: content inside () - ASCII only
	// Go regexp supports lazy *? and capturing groups
	// Pattern: \(([A-Z0-9][A-Z0-9\s\-,.'/:]*?)\)
	// We want to extract group 1
	pattern := `(?i)\(([A-Z0-9][A-Z0-9\s\-,.'/:]*?)\)`
	re := regexp.MustCompile(pattern)
	
	var matches []string
	submatches := re.FindAllStringSubmatch(text, -1)
	for _, sub := range submatches {
		if len(sub) >= 2 {
			matches = append(matches, strings.TrimSpace(sub[1]))
		}
	}
	
	return ReplaceWithPlaceholders(text, matches, "PARENTHESES")
}

func MatchEnglishNames(text string) Result {
	// Replaced lookahead (?=...) with non-capturing group that consumes the delimiter
	// Delimiters: \s, $, ,, )
	// Pattern: [A-Z][a-z]{4,15}(?:[\s,\)]|$)
	
	patternSingle := `[A-Z][a-z]{4,15}(?:[\s,\)]|$)`
	patternPhrase := `[A-Z][a-z]{4,15}(?:\s[A-Z][a-z]{4,15}){1,3}` // Phrase usually consumes spaces between words, no need for lookahead at the end for the middle parts, but maybe at the very end?
	// Original: patternPhrase matches the phrase. 
	// The original `(?:\s[A-Z][a-z]{4,15}){1,3}` matches the rest of the phrase.
	// It relies on the generic MatchPatternInText.
	
	// NOTE: patternPhrase doesn't have a lookahead check in the original?
	// Wait, original: `patternPhrase := ...` 
	// `patternSingle := ...(?=\s|$|,|\))`
	// Ah, phrase logic is different.
	
	matchesPhrase := MatchPatternInText(text, patternPhrase, false)
	
	// For Single, we need to handle the delimiter trimming
	reSingle := regexp.MustCompile(patternSingle)
	rawSingle := reSingle.FindAllString(text, -1)
	var matchesSingle []string
	
	trimChars := " ,)"
	for _, m := range rawSingle {
		matchesSingle = append(matchesSingle, strings.TrimRight(m, trimChars))
	}
	
	blacklist := map[string]bool{
		"Giám": true, "Theo": true, "Ngày": true, "Nội": true, "Người": true, "Phòng": true,
	}
	
	accentedRegex := regexp.MustCompile(`(?i)[àáảãạăằắẳẵặâầấẩẫậèéẻẽẹêềếểễệìíỉĩịòóỏõọôồốổỗộơờớởỡợùúủũụưừứửữựỳýỷỹỵđ]`)
	
	var allMatches []string
	combined := append(matchesPhrase, matchesSingle...)
	
	for _, m := range combined {
		trimmed := strings.TrimSpace(m)
		if !accentedRegex.MatchString(m) && !blacklist[trimmed] && len(trimmed) >= 5 {
			allMatches = append(allMatches, m)
		}
	}
	
	return ReplaceWithPlaceholders(text, allMatches, "ENGLISH_NAME")
}

func MatchAcronyms(text string) Result {
	// Original: (?=\s|$|,|\.|\)|:)
	// New: (?:[\s,\.\):]|$)
	pattern := `[A-Z]{3,}(?:[\s,\.\):]|$)`
	
	re := regexp.MustCompile(pattern)
	rawMatches := re.FindAllString(text, -1)
	
	var matches []string
	trimChars := " ,.:)"
	for _, m := range rawMatches {
		matches = append(matches, strings.TrimRight(m, trimChars))
	}
	
	return ReplaceWithPlaceholders(text, matches, "ACRONYM")
}

func RestorePlaceholders(text string) string {
	restoredText := text
	for placeholder, value := range GlobalMapping {
		restoredText = strings.ReplaceAll(restoredText, placeholder, value)
	}
	return restoredText
}

func ReplaceTemplatePlaceholders(template string, values map[string]string) string {
	result := template
	for key, value := range values {
		placeholder := fmt.Sprintf("{{%s}}", key)
		result = strings.ReplaceAll(result, placeholder, value)
	}
	return result
}

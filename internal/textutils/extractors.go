package textutils

import (
	"regexp"
	"strings"
)

// Compiled regex patterns cached at package initialization for performance
var (
	// Citation patterns (cached for performance)
	citationPatterns = []*regexp.Regexp{
		regexp.MustCompile(`\d+\s+U\.S\.\s+\d+`),           // US Reports
		regexp.MustCompile(`\d+\s+S\.\s*Ct\.\s+\d+`),        // Supreme Court Reporter
		regexp.MustCompile(`\d+\s+L\.\s*Ed\.\s*(?:2d\s+)?\d+`), // Lawyers' Edition
		regexp.MustCompile(`\d+\s+F\.\s*(?:2d|3d|4th|App)\.\s+\d+`), // Federal Reporters
		regexp.MustCompile(`\d+\s+F\.\s*Supp\.\s*(?:2d|3d)?\s+\d+`), // Federal Supplement
		regexp.MustCompile(`\d+\s+[A-Z][a-z]+\.\s+[A-Z][a-z]+\.\s+\d+`), // State reporters
	}

	// Case name patterns (cached for performance)
	caseNamePatterns = []*regexp.Regexp{
		// Standard "v." pattern with capital letters starting each party name
		regexp.MustCompile(`([A-Z][a-zA-Z']+(?:\s+[a-zA-Z']+)*)\s+v\.\s+([A-Z][a-zA-Z']+(?:\s+[a-zA-Z']+)*)`),
		// Without period after v
		regexp.MustCompile(`([A-Z][a-zA-Z']+(?:\s+[a-zA-Z']+)*)\s+v\s+([A-Z][a-zA-Z']+(?:\s+[a-zA-Z']+)*)`),
		// Handle "In re", "Ex parte", "Matter of" etc.
		regexp.MustCompile(`((?:In re|Ex parte|Matter of|Estate of)\s+[A-Z][a-zA-Z']+(?:\s+[a-zA-Z']+)*)`),
	}

	// For text analysis
	sentenceSplitRe = regexp.MustCompile(`[.!?]+`)
	quotedTextRe    = regexp.MustCompile(`"([^"]+)"`)
	longQuotedRe    = regexp.MustCompile(`'([^']{10,})'`) // At least 10 chars to avoid contractions

	// For case name processing
	caseNameCleanupRe = regexp.MustCompile(`(?i)\s*,?\s*et\s+al\.?`)
	caseNameNormalRe  = regexp.MustCompile(`\s+`)
)

// ExtractCitation extracts legal citations from text
// Handles: "123 F.2d 456", "456 U.S. 789", "227 N.W.2d 169", etc.
func ExtractCitation(passage string) string {
	for _, re := range citationPatterns {
		if match := re.FindString(passage); match != "" {
			return strings.TrimSpace(match)
		}
	}
	return ""
}

// ExtractCaseNameFromPassage attempts to extract the case name from a passage
// Returns empty string if no case name pattern is found
func ExtractCaseNameFromPassage(passage string) string {
	for _, re := range caseNamePatterns {
		if matches := re.FindStringSubmatch(passage); len(matches) > 0 {
			return matches[0]
		}
	}
	return ""
}

// ExtractAssertion extracts the assertion about the case from the passage
func ExtractAssertion(passage, caseName, citation string) string {
	// Split by sentence-ending punctuation
	sentences := sentenceSplitRe.Split(passage, -1)

	for _, sentence := range sentences {
		// Check if this sentence contains the case name or citation
		if strings.Contains(sentence, caseName) || strings.Contains(sentence, citation) ||
			strings.Contains(sentence, SimplifyName(caseName)) {
			// This sentence likely contains the assertion
			return strings.TrimSpace(sentence)
		}
	}

	// If no specific sentence found, return the whole passage
	return passage
}

// ExtractQuotedText extracts quoted text from the passage
func ExtractQuotedText(passage string) []string {
	var quotes []string

	// Look for text in double quotes
	matches := quotedTextRe.FindAllStringSubmatch(passage, -1)
	for _, match := range matches {
		if len(match) > 1 {
			quotes = append(quotes, match[1])
		}
	}

	// Also look for text in single quotes (if it seems like a quote, not just an apostrophe)
	matches2 := longQuotedRe.FindAllStringSubmatch(passage, -1)
	for _, match := range matches2 {
		if len(match) > 1 {
			quotes = append(quotes, match[1])
		}
	}

	return quotes
}

// SimplifyName simplifies a case name for matching by removing common suffixes and abbreviations
func SimplifyName(name string) string {
	// Remove common case suffixes like ", et al."
	simplified := caseNameCleanupRe.ReplaceAllString(name, "")

	// Remove common corporate abbreviations and punctuation for comparison
	simplified = strings.ReplaceAll(simplified, "Inc.", "")
	simplified = strings.ReplaceAll(simplified, "Corp.", "")
	simplified = strings.ReplaceAll(simplified, "Co.", "")
	simplified = strings.ReplaceAll(simplified, "Ltd.", "")
	simplified = strings.ReplaceAll(simplified, ",", "")
	simplified = strings.ReplaceAll(simplified, ".", "")
	simplified = strings.ReplaceAll(simplified, "&", "")

	// Normalize whitespace
	simplified = caseNameNormalRe.ReplaceAllString(simplified, " ")
	return strings.TrimSpace(simplified)
}
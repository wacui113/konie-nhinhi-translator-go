package main

import (
	"fmt"
	"log"
	"strings"

	"translator-go/internal/env"
	"translator-go/internal/fileutils"
	"translator-go/internal/regexutils"
	"translator-go/internal/translator"
	"golang.org/x/text/unicode/norm"
)

func logMapping(mapping map[string]string, title string) {
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("🗺️  %s\n", title)
	fmt.Println(strings.Repeat("=", 60))
	for placeholder, value := range mapping {
		fmt.Printf("%s → \"%s\"\n", placeholder, value)
	}
	fmt.Printf("\n✅ Total: %d items\n", len(mapping))
	fmt.Println(strings.Repeat("=", 60) + "\n")
}

func extractVietnameseNames(text string) string {
	fmt.Println("🔵 STEP 1: Extracting Vietnamese Names...")
	result := regexutils.MatchVietnameseNames(text)
	fmt.Printf("   ✓ Found %d matches\n\n", len(result.Mapping))
	return result.Text
}

func extractProductCodes(text string) string {
	fmt.Println("🔵 STEP 2: Extracting Product Codes...")
	result := regexutils.MatchProductCodes(text)
	fmt.Printf("   ✓ Found %d matches\n\n", len(result.Mapping))
	return result.Text
}

func extractParentheses(text string) string {
	fmt.Println("🔵 STEP 3: Extracting Parentheses Content...")
	result := regexutils.MatchParenthesesContent(text)
	fmt.Printf("   ✓ Found %d matches\n\n", len(result.Mapping))
	return result.Text
}

func extractEnglishNames(text string) string {
	fmt.Println("🔵 STEP 4: Extracting English Names...")
	result := regexutils.MatchEnglishNames(text)
	fmt.Printf("   ✓ Found %d matches\n\n", len(result.Mapping))
	return result.Text
}

func extractAcronyms(text string) string {
	fmt.Println("🔵 STEP 5: Extracting Acronyms...")
	result := regexutils.MatchAcronyms(text)
	fmt.Printf("   ✓ Found %d matches\n\n", len(result.Mapping))
	return result.Text
}

func translateText(text string) (string, error) {
	fmt.Println("🌐 STEP 6: Translating text...")
	translatedText, err := translator.Translate(text, translator.Options{})
	if err != nil {
		return "", err
	}
	fmt.Println("   ✓ Translation completed\n")
	return translatedText, nil
}

func restoreToOriginalValues(text string) string {
	fmt.Println("🔄 STEP 7: Restoring placeholders...")
	restoredText := regexutils.RestorePlaceholders(text)
	fmt.Println("   ✓ Placeholders restored\n")
	return restoredText
}

func saveOutputFiles(textWithPlaceholders, translatedText, finalText string) {
	fmt.Println("💾 STEP 8: Saving output files...")
	// fileutils.WriteUnicodeFile("output.txt", textWithPlaceholders)
	// fileutils.WriteUnicodeFile("output_translated.txt", translatedText)
	fmt.Println("   ✓ output_final.txt - Final text with Vietnamese names")
	fileutils.WriteUnicodeFile("output_final.txt", finalText)
}

func main() {
	env.Load()

	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("🚀 VIETNAMESE TO CHINESE TRANSLATOR (Go Version)")
	fmt.Println(strings.Repeat("=", 60) + "\n")

	inputFile := env.Current.InputFile
	data, err := fileutils.ReadUnicodeFile(inputFile)
	if err != nil {
		log.Fatalf("❌ File read error: %v", err)
	}

	fmt.Printf("📄 Input file: %s\n\n", inputFile)

	// Initialize
	regexutils.ResetGlobalMapping()
	currentText := norm.NFC.String(data)

	// ========== EXTRACTION PHASE ==========
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("📋 PHASE 1: EXTRACTING PLACEHOLDERS")
	fmt.Println(strings.Repeat("=", 60) + "\n")

	currentText = extractVietnameseNames(currentText)
	currentText = extractProductCodes(currentText)
	currentText = extractParentheses(currentText)
	currentText = extractEnglishNames(currentText)
	currentText = extractAcronyms(currentText)

	// ========== TRANSLATION PHASE ==========
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("🌐 PHASE 2: TRANSLATION")
	fmt.Println(strings.Repeat("=", 60) + "\n")

	// Skip translation for debugging regex
	// fmt.Println("⚠️  Skipping translation (Debug Mode)")
	// translatedText := currentText
	
	translatedText, err := translateText(currentText)
	if err != nil {
		log.Fatalf("❌ Translation error: %v", err)
	}

	// ========== RESTORATION PHASE ==========
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("🔄 PHASE 3: RESTORING VALUES")
	fmt.Println(strings.Repeat("=", 60) + "\n")

	finalText := restoreToOriginalValues(translatedText)

	// ========== SAVE FILES ==========
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("💾 PHASE 4: SAVING FILES")
	fmt.Println(strings.Repeat("=", 60) + "\n")

	saveOutputFiles(currentText, translatedText, finalText)

	// ========== SHOW MAPPING ==========
	globalMapping := regexutils.GetGlobalMapping()
	logMapping(globalMapping, "PLACEHOLDER MAPPING (1-1)")

	// ========== SUMMARY ==========
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("✅ TRANSLATION COMPLETED SUCCESSFULLY")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("📊 Total placeholders: %d\n", len(globalMapping))
	fmt.Println("📂 Output files saved in current directory")
	fmt.Println(strings.Repeat("=", 60))
}

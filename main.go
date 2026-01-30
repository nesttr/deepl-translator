package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/candy12t/go-deepl"
)

// Supported target languages (As of Jan 2026)
var supportedTargetLangs = map[string]string{
	"ACE": "Acehnese", "AF": "Afrikaans", "AN": "Aragonese", "AR": "Arabic",
	"AS": "Assamese", "AY": "Aymara", "AZ": "Azerbaijani", "BA": "Bashkir",
	"BE": "Belarusian", "BG": "Bulgarian", "BHO": "Bhojpuri", "BN": "Bengali",
	"BR": "Breton", "BS": "Bosnian", "CA": "Catalan", "CEB": "Cebuano",
	"CKB": "Kurdish (Sorani)", "CS": "Czech", "CY": "Welsh", "DA": "Danish",
	"DE": "German", "EL": "Greek", "EN-GB": "English (British)", "EN-US": "English (American)",
	"EO": "Esperanto", "ES": "Spanish", "ES-419": "Spanish (Latin American)", "ET": "Estonian",
	"EU": "Basque", "FA": "Persian", "FI": "Finnish", "FR": "French",
	"GA": "Irish", "GL": "Galician", "GN": "Guarani", "GOM": "Konkani",
	"GU": "Gujarati", "HA": "Hausa", "HE": "Hebrew", "HI": "Hindi",
	"HR": "Croatian", "HT": "Haitian Creole", "HU": "Hungarian", "HY": "Armenian",
	"ID": "Indonesian", "IG": "Igbo", "IS": "Icelandic", "IT": "Italian",
	"JA": "Japanese", "JV": "Javanese", "KA": "Georgian", "KK": "Kazakh",
	"KMR": "Kurdish (Kurmanji)", "KO": "Korean", "KY": "Kyrgyz", "LA": "Latin",
	"LB": "Luxembourgish", "LMO": "Lombard", "LN": "Lingala", "LT": "Lithuanian",
	"LV": "Latvian", "MAI": "Maithili", "MG": "Malagasy", "MI": "Maori",
	"MK": "Macedonian", "ML": "Malayalam", "MN": "Mongolian", "MR": "Marathi",
	"MS": "Malay", "MT": "Maltese", "MY": "Burmese", "NB": "Norwegian Bokmål",
	"NE": "Nepali", "NL": "Dutch", "OC": "Occitan", "OM": "Oromo",
	"PA": "Punjabi", "PAG": "Pangasinan", "PAM": "Kapampangan", "PL": "Polish",
	"PRS": "Dari", "PS": "Pashto", "PT-BR": "Portuguese (Brazilian)", "PT-PT": "Portuguese (Standard)",
	"QU": "Quechua", "RO": "Romanian", "RU": "Russian", "SA": "Sanskrit",
	"SCN": "Sicilian", "SK": "Slovak", "SL": "Slovenian", "SQ": "Albanian",
	"SR": "Serbian", "ST": "Sesotho", "SU": "Sundanese", "SV": "Swedish",
	"SW": "Swahili", "TA": "Tamil", "TE": "Telugu", "TG": "Tajik",
	"TH": "Thai", "TK": "Turkmen", "TL": "Tagalog", "TN": "Tswana",
	"TR": "Turkish", "TS": "Tsonga", "TT": "Tatar", "UK": "Ukrainian",
	"UR": "Urdu", "UZ": "Uzbek", "VI": "Vietnamese", "WO": "Wolof",
	"XH": "Xhosa", "YI": "Yiddish", "YUE": "Cantonese", "ZH-HANS": "Chinese (Simplified)",
	"ZH-HANT": "Chinese (Traditional)", "ZU": "Zulu",
}

const (
	MaxCharLimit    = 5000
	DefaultFilePerm = 0644
)

type Translator struct {
	client     *deepl.Client
	targetLang string
}

func main() {
	if len(os.Args) < 3 {
		printUsage()
		return
	}

	inputPath := os.Args[1]
	targetLang := strings.ToUpper(os.Args[2])
	apiKey := os.Getenv("DEEPL_TOKEN")

	if apiKey == "" {
		log.Fatal("Error: DEEPL_TOKEN environment variable is not set.")
	}

	langName, exists := supportedTargetLangs[targetLang]
	if !exists {
		log.Fatalf("Error: '%s' is not a supported target language.", targetLang)
	}
	fmt.Printf("Target Language: %s (%s)\n", langName, targetLang)

	client := deepl.NewClient(apiKey)
	usage, err := client.GetUsage(context.Background())
	if err != nil {
		log.Fatalf("API Connection Error: %v", err)
	}

	if usage.CharacterCount >= usage.CharacterLimit {
		log.Fatal("Error: DeepL API character limit reached!")
	}
	fmt.Printf("Usage: %d/%d characters used.\n", usage.CharacterCount, usage.CharacterLimit)

	data, err := readJSON(inputPath)
	if err != nil {
		log.Fatalf("File Read Error: %v", err)
	}

	tr := &Translator{client: client, targetLang: targetLang}
	results := tr.translateInChunks(data)

	outputPath := fmt.Sprintf("files/%s.json", strings.ToLower(targetLang))
	if err := saveJSON(outputPath, results); err != nil {
		log.Fatalf("Save Error: %v", err)
	}

	fmt.Printf("\nSuccessfully completed! Output file: %s\n", outputPath)
}

func (tr *Translator) translateInChunks(data map[string]string) map[string]string {
	translatedMap := make(map[string]string)
	var keys, texts []string
	var currentBatchChars int

	for k, v := range data {
		vLen := len(v)
		if (currentBatchChars+vLen > MaxCharLimit || len(keys) >= 50) && len(keys) > 0 {
			tr.processBatch(keys, texts, translatedMap)
			keys, texts, currentBatchChars = nil, nil, 0
		}
		keys = append(keys, k)
		texts = append(texts, v)
		currentBatchChars += vLen
	}

	if len(keys) > 0 {
		tr.processBatch(keys, texts, translatedMap)
	}
	return translatedMap
}

func (tr *Translator) processBatch(keys, texts []string, resMap map[string]string) {
	fmt.Printf("Translating batch of %d keys...\n", len(keys))
	resp, err := tr.client.TranslateText(context.Background(), texts, tr.targetLang, deepl.TranslateOption{})
	if err != nil {
		log.Printf("Batch error: %v. Keeping original values for this batch.", err)
		for i, k := range keys {
			resMap[k] = texts[i]
		}
		return
	}
	for i, t := range resp.Translations {
		resMap[keys[i]] = t.Text
	}
}

func readJSON(path string) (map[string]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var res map[string]string
	if err := json.Unmarshal(b, &res); err != nil {
		return nil, err
	}
	return res, nil
}

func saveJSON(path string, data map[string]string) error {
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, DefaultFilePerm)
}

func printUsage() {
	fmt.Println("\nDeepL JSON Localizer CLI")
	fmt.Println("---------------------------")
	fmt.Println("Usage: DEEPL_TOKEN=key ./deepl-translator <file.json> <lang_code>")
	fmt.Println("\nExample:")
	fmt.Println("  DEEPL_TOKEN=xxx ./deepl-translator i18n/en.json TR")
	fmt.Println("  DEEPL_TOKEN=xxx ./deepl-translator i18n/en.json EN-US")
}
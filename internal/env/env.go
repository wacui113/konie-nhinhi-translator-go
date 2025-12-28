package env

import (
	"bufio"
	"flag"
	"log"
	"os"
	"strings"
)

// Config holds all environment configuration
type Config struct {
	GoogleAPIKey        string
	DefaultModel        string
	DefaultSystemPrompt string
	TranslationTemplate string
	InputFile           string
	OutputDir           string
	NodeEnv             string
}

var Current Config

// Load loads environment variables from .env file, command line flags, and defaults.
func Load() {
	// 1. Load .env file (if exists)
	loadDotEnv()

	// 2. Define flags
	// We use a temporary struct or variables to hold flag values
	// Flags override .env and defaults
	var (
		flagKey          string
		flagModel        string
		flagSystemPrompt string
		flagTemplate     string
		flagInput        string
		flagOutput       string
		flagNodeEnv      string
	)

	flag.StringVar(&flagKey, "key", "", "Google API Key")
	flag.StringVar(&flagModel, "model", "", "Gemini Model")
	flag.StringVar(&flagSystemPrompt, "prompt", "", "System prompt file path")
	flag.StringVar(&flagTemplate, "template", "", "Translation template file path")
	flag.StringVar(&flagInput, "input", "", "Input file path")
	flag.StringVar(&flagOutput, "output", "", "Output directory")
	flag.StringVar(&flagNodeEnv, "env", "", "Node environment (development/production)")

	flag.Parse()

	// 3. Resolve final values: Flag > Env > Default
	Current = Config{
		GoogleAPIKey:        resolveValue(flagKey, "GOOGLE_API_KEY", ""),
		DefaultModel:        resolveValue(flagModel, "DEFAULT_MODEL", "gemini-2.5-flash"),
		DefaultSystemPrompt: resolveValue(flagSystemPrompt, "DEFAULT_SYSTEM_PROMPT", "prompt/system_prompt.md"),
		TranslationTemplate: resolveValue(flagTemplate, "TRANSLATION_TEMPLATE", "prompt/translation_template.md"),
		InputFile:           resolveValue(flagInput, "INPUT_FILE", "original.txt"),
		OutputDir:           resolveValue(flagOutput, "OUTPUT_DIR", "."),
		NodeEnv:             resolveValue(flagNodeEnv, "NODE_ENV", "development"),
	}

	// 4. Validate required
	if Current.GoogleAPIKey == "" {
		log.Println("Error: Environment variable GOOGLE_API_KEY is required.")
		log.Println("Set it via .env file, environment variable, or -key flag.")
		panic("Missing required configuration: GOOGLE_API_KEY")
	}
}

// resolveValue checks flag, then env, then default
func resolveValue(flagVal, envKey, defaultVal string) string {
	if flagVal != "" {
		return flagVal
	}
	envVal := os.Getenv(envKey)
	if envVal != "" {
		return envVal
	}
	return defaultVal
}

func loadDotEnv() {
	file, err := os.Open(".env")
	if err != nil {
		// .env file might not exist, which is fine if env vars are set otherwise
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)
		
		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			
			// Remove quotes if present
			if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
				value = value[1 : len(value)-1]
			}

			// Only set if not already set (allow system env vars to override .env)
			if os.Getenv(key) == "" {
				os.Setenv(key, value)
			}
		}
	}
}


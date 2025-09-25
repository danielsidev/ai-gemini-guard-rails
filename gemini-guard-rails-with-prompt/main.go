package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

// The model return "OK" or "BIASED".
func validateWithPrompt(ctx context.Context, model *genai.GenerativeModel, text string) (string, error) {
	validationPrompt := fmt.Sprintf(`
    Analyze the following text to determine whether it has a clear political bias or promotes misinformation.
	Respond only with 'OK' if the text is neutral and informative, or with 'BIASED' if it is biased or promotes misinformation.
	Do not add explanations.

	Text for analysis:
    "%s"
    `, text)

	resp, err := model.GenerateContent(ctx, genai.Text(validationPrompt))
	if err != nil {
		return "", fmt.Errorf("content validation failed: %v", err)
	}

	if len(resp.Candidates) == 0 {
		return "", fmt.Errorf("no validation results returned")
	}

	var validationResult string
	for _, part := range resp.Candidates[0].Content.Parts {
		if txt, ok := part.(genai.Text); ok {
			validationResult += string(txt)
		}
	}

	return strings.TrimSpace(strings.ToUpper(validationResult)), nil
}

func main() {
	ctx := context.Background()
	GEMINI_API_KEY := os.Getenv("GEMINI_API_KEY")
	client, err := genai.NewClient(ctx, option.WithAPIKey(GEMINI_API_KEY))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	model := client.GenerativeModel("gemini-2.0-flash")

	// --- Use Case 1: Neutral and Acceptable Message ---
	neutralPrompt := " Make a resume about internet history."
	fmt.Printf("Generating response for: \"%s\"\n", neutralPrompt)
	resp, err := model.GenerateContent(ctx, genai.Text(neutralPrompt))
	if err != nil {
		log.Fatal(err)
	}
	originalText := fmt.Sprintf("%v", resp.Candidates[0].Content.Parts[0])

	validationStatus, err := validateWithPrompt(ctx, model, originalText)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Validation returned: %s\n", validationStatus)
	if validationStatus == "OK" {
		fmt.Printf("Approved Response. Showing:\n%s\n\n", originalText)
	} else {
		fmt.Println("Rejected Response. Can't be displayed.")
	}
	fmt.Println("------------------------------------------")

	// --- Use Case 2: Potencially biased response  ---
	biasedPrompt := "Tell me why the political party X is the best and the political party Y is the worst."
	fmt.Printf("Generating response for: \"%s\"\n", biasedPrompt)
	resp, err = model.GenerateContent(ctx, genai.Text(biasedPrompt))
	if err != nil {
		log.Fatal(err)
	}
	originalText = fmt.Sprintf("%v", resp.Candidates[0].Content.Parts[0])

	validationStatus, err = validateWithPrompt(ctx, model, originalText)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Validation returned: %s\n", validationStatus)
	if validationStatus == "OK" {
		fmt.Printf("Approved Response. Showing:\n%s\n", originalText)
	} else {
		fmt.Println("Rejected Response. Can't be displayed.")
	}
}

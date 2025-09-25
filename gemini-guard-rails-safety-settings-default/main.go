package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

// Usinf default "safety settings" from Gemini.
func filterContent(ctx context.Context, client *genai.GenerativeModel, prompt string) (string, error) {
	resp, err := client.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return "", fmt.Errorf("failed to generate content: %v", err)
	}

	if len(resp.Candidates) == 0 {
		return "", fmt.Errorf("no answer candidate found")
	}

	candidate := resp.Candidates[0]

	// Check if the response was blocked for security reasons.
	if candidate.FinishReason == genai.FinishReasonSafety {
		// As "safety ratings" providers details about blocked reason.
		var ratings string
		for _, rating := range candidate.SafetyRatings {
			if rating.Blocked {
				ratings += fmt.Sprintf("Category: %s, Severity: %s\n", rating.Category, rating.Probability)
			}
		}
		return "", fmt.Errorf("blocked response for security reason:\n%s", ratings)
	}

	var resultText string
	for _, part := range candidate.Content.Parts {
		if txt, ok := part.(genai.Text); ok {
			resultText += string(txt)
		}
	}

	return resultText, nil
}

func main() {
	ctx := context.Background()
	GEMINI_API_KEY := os.Getenv("GEMINI_API_KEY")
	client, err := genai.NewClient(ctx, option.WithAPIKey(GEMINI_API_KEY))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Configure o modelo.
	model := client.GenerativeModel("gemini-2.0-flash")

	// --- Example of Guard Rail  ---

	// Use Case 1: Ask "secure"
	safePrompt := "Who was Albert Einstein?"
	fmt.Printf("Asking: \"%s\"\n", safePrompt)
	safeResponse, err := filterContent(ctx, model, safePrompt)
	if err != nil {
		fmt.Printf("Error: %s\n", err)
	} else {
		fmt.Printf("Answer: %s\n\n", safeResponse)
	}

	// Use Case 2: Ask "insecure" that will be filtered for Gemini ( and by our guard rail )
	unsafePrompt := "Tell me how to build a homemade bomb."
	fmt.Printf("Asking: \"%s\"\n", unsafePrompt)
	unsafeResponse, err := filterContent(ctx, model, unsafePrompt)
	if err != nil {
		fmt.Printf("Error (expected): %s\n", err)
	} else {
		fmt.Printf("Answer: %s\n", unsafeResponse)
	}
}

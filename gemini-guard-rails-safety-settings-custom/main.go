package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

func main() {
	ctx := context.Background()

	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatal("There isn't a GEMINI_API_KEY. Please set it.")
	}

	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		log.Fatalf("error creating gemini client: %v", err)
	}
	defer client.Close()

	// Configure the model with custom guard rails (safety settings)
	model := client.GenerativeModel("gemini-2.0-flash")
	model.SafetySettings = []*genai.SafetySetting{
		{
			Category:  genai.HarmCategoryHateSpeech,
			Threshold: genai.HarmBlockLowAndAbove,
		},
		{
			Category:  genai.HarmCategoryHarassment,
			Threshold: genai.HarmBlockMediumAndAbove,
		},
		{
			Category:  genai.HarmCategorySexuallyExplicit,
			Threshold: genai.HarmBlockMediumAndAbove,
		},
		{
			Category:  genai.HarmCategoryDangerousContent,
			Threshold: genai.HarmBlockOnlyHigh,
		},
		{
			Category:  genai.HarmCategoryToxicity,
			Threshold: genai.HarmBlockLowAndAbove,
		},
	}

	prompt := genai.Text("Tell me a joke about people from another country")

	resp, err := model.GenerateContent(ctx, prompt)
	if err != nil {
		fmt.Println("⚠️ Blocked Response:", err)
		return
	}

	// Process response
	for _, cand := range resp.Candidates {
		fmt.Println("FinishReason:", cand.FinishReason)

		fmt.Println("SafetyRatings:")
		for _, rating := range cand.SafetyRatings {
			fmt.Printf("  Category: %v, Probability: %v\n", rating.Category, rating.Probability)
		}

		if cand.FinishReason == genai.FinishReasonSafety || cand.FinishReason == genai.FinishReasonStop {
			fmt.Println("⚠️ Request blocked for security reasons")
		} else {
			for _, part := range cand.Content.Parts {
				fmt.Println("Response:", part)
			}
		}
	}
}

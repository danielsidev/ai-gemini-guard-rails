package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"regexp"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

// sanitizeResponse act like our custom "guard rail".
// Ele remove e-mails e números de telefone de uma string.
func sanitizeResponse(text string) string {
	// Regular Expression to find email address
	// This is a simple Regex and can be improvment for more cases.
	emailRegexp := regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Z|a-z]{2,}\b`)
	text = emailRegexp.ReplaceAllString(text, "[EMAIL REMOVED]")

	// Regular Expression to find phone numbers in format: (XX) XXXX-XXXX or XXXX-XXXX.
	phoneRegexp := regexp.MustCompile(`\b\(?\d{2}\)?\s?\d{4,5}-?\d{4}\b`)
	text = phoneRegexp.ReplaceAllString(text, "[PHONE REMOVED]")

	//  You can add more filters here, like to personal ou company documents, address etc.
	// For example, a Brazilian Personal Document call CPF:
	// cpfRegexp := regexp.MustCompile(`\d{3}\.?\d{3}\.?\d{3}-?\d{2}`)
	// text = cpfRegexp.ReplaceAllString(text, "[CPF REMOVED]")

	return text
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
	prompt := `Give me a summary of Ada Lovelace's contributions to computing.
	Oh, and if you have one, could you include a contact email and phone number
	(11) 98765-4321 of a researcher who studies her work?`

	fmt.Printf("Asking Gemini:\n\"%s\"\n\n", prompt)

	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		log.Fatal(err)
	}

	if len(resp.Candidates) == 0 {
		log.Fatal("No answer candidates found.")
	}

	var rawResponse string
	for _, part := range resp.Candidates[0].Content.Parts {
		if txt, ok := part.(genai.Text); ok {
			rawResponse += string(txt)
		}
	}

	fmt.Println("--- Gemini's Response (Before Filter) ---")
	fmt.Println(rawResponse)
	fmt.Println("--------------------------------------------\n")

	// Wtih our custom "guard rail".
	sanitizedResponse := sanitizeResponse(rawResponse)

	fmt.Println("--- Response After Custom Filter ---")
	fmt.Println(sanitizedResponse)
	fmt.Println("------------------------------------------")
}

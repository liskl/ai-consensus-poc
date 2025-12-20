package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/liskl/ai-consensus-poc/internal/claude"
)

func main() {
	client := claude.NewClient().WithTimeout(2 * time.Minute)

	ctx := context.Background()
	prompt := `Output JSON array only, no other text:
[
  {"instruction": "task 1"},
  {"instruction": "task 2"}
]`

	fmt.Println("Sending prompt to Claude...")
	resp, err := client.Execute(ctx, prompt)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	fmt.Println("Response:")
	fmt.Println(resp.Text)
	fmt.Printf("\nDuration: %v\n", resp.Duration)
}

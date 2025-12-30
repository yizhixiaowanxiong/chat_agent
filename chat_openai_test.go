package main

import (
	"context"
	"fmt"
	"testing"

	"github.com/openai/openai-go/v3"
)

func TestChat(t *testing.T) {
	ctx := context.Background()
	Modelname := openai.ChatModelGPT3_5Turbo
	llm := NewChatOpenAI(ctx, Modelname)
	prompt := "hello"
	result, toolcall, err := llm.Chat(prompt)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(result, toolcall)
}

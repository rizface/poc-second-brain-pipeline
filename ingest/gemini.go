package main

import (
	"context"
	"encoding/json"

	"google.golang.org/genai"
)

type GeminiLLM struct {
	Client       *genai.Client
	SystemPrompt string
	Temperature  float32
}

type GeminiLLMConfig struct {
	ApiKey string
}

func NewGeminiClient(ctx context.Context, cfg GeminiLLMConfig) (*GeminiLLM, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  cfg.ApiKey,
		Backend: genai.BackendVertexAI,
	})
	if err != nil {
		return nil, err
	}

	return &GeminiLLM{
		Client:      client,
		Temperature: .2,
		SystemPrompt: `
		You are a document chunking assistant.
		Split the given document into chunks using these rules:
		- Each chunk is approximately 500 tokens
		- Consecutive chunks overlap by ~100 tokens to preserve context
		- Never split mid-sentence

		Respond ONLY with valid JSON in this exact structure, no markdown, no explanation:
		{
			"chunks": [
				{
				"chunk": "chunk text here",
				"embedding": null
				}
			]
		}
		`,
	}, nil
}

func (g *GeminiLLM) Process(ctx context.Context, attribute FileUploadedAttribute) ([]Chunk, error) {
	return g.ParseAndChunkDoc(ctx, attribute)
}

func (g *GeminiLLM) ParseAndChunkDoc(ctx context.Context, attribute FileUploadedAttribute) ([]Chunk, error) {
	var (
		config = &genai.GenerateContentConfig{
			Temperature:      genai.Ptr[float32](g.Temperature),
			ResponseMIMEType: "application/json",
			SystemInstruction: &genai.Content{
				Parts: []*genai.Part{
					{Text: g.SystemPrompt},
				},
			},
		}
		contents = []*genai.Content{
			{
				Role: "user",
				Parts: []*genai.Part{
					{
						FileData: &genai.FileData{
							FileURI:     attribute.GetGsUtilURI(),
							MIMEType:    inferMIMEType(attribute.ObjectId),
							DisplayName: attribute.ObjectId,
						},
					},
					{
						Text: "chunk this document",
					},
				},
			},
		}
	)

	resp, err := g.Client.Models.GenerateContent(ctx, "gemini-2.5-flash", contents, config)
	if err != nil {
		return nil, err
	}

	chunks := map[string][]Chunk{}

	if len(resp.Candidates) > 0 && resp.Candidates[0].Content != nil {
		for _, part := range resp.Candidates[0].Content.Parts {
			err = json.Unmarshal([]byte(part.Text), &chunks)
			if err != nil {
				return nil, err
			}
		}
	}

	return chunks["chunks"], nil
}

func (g *GeminiLLM) GenerateEmbedding(ctx context.Context, chunks []Chunk) ([]Chunk, error) {
	for i, chunk := range chunks {
		resp, err := g.Client.Models.EmbedContent(ctx, "gemini-embedding-001", []*genai.Content{
			{
				Parts: []*genai.Part{
					{
						Text: chunk.Chunk,
					},
				},
			},
		}, nil)
		if err != nil {
			return nil, err
		}

		if len(resp.Embeddings) > 0 {
			chunks[i].Embedding = resp.Embeddings[0].Values
		}
	}

	return chunks, nil
}

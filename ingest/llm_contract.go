package main

import (
	"context"
	"fmt"
	"time"
)

type GCSEventType string

const (
	GCSEventTypeObjectFinalize = "OBJECT_FINALIZE"
	GCSEventTypeObjectDelete   = "OBJECT_DELETE"
)

type FileUploadedAttribute struct {
	BucketId  string       `json:"bucketId"`
	ObjectId  string       `json:"objectId"`
	EventType GCSEventType `json:"eventType"`
	EventTime time.Time    `json:"eventTime"`
}

func (fua FileUploadedAttribute) GetGsUtilURI() string {
	return fmt.Sprintf("gs://%s/%s", fua.BucketId, fua.ObjectId)
}

type Chunk struct {
	Chunk     string    `json:"chunk"`
	Embedding []float32 `json:"embedding"`
}

type LLM interface {
	Process(ctx context.Context, attribute FileUploadedAttribute) ([]Chunk, error)
	ParseAndChunkDoc(ctx context.Context, attribute FileUploadedAttribute) ([]Chunk, error)
	GenerateEmbedding(ctx context.Context, chunks []Chunk) ([]Chunk, error)
}

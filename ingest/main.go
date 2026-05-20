package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"cloud.google.com/go/pubsub/v2"
	"cloud.google.com/go/pubsub/v2/apiv1/pubsubpb"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func processObject(ctx context.Context, processor LLM, attribute FileUploadedAttribute) ([]Chunk, error) {
	chunks, err := processor.ParseAndChunkDoc(ctx, attribute)
	if err != nil {
		return nil, err
	}

	chunks, err = processor.GenerateEmbedding(ctx, chunks)
	if err != nil {
		return nil, err
	}

	return chunks, err
}

func main() {
	var (
		ctx       = context.Background()
		apiKey    = os.Getenv("GEMINI_API_KEY") // https://console.cloud.google.com/agent-platform/studio/settings/api-keys?project=<projectId>
		projectId = os.Getenv("PROJECT_ID")
		subsName  = fmt.Sprintf("projects/%s/subscriptions/file-uploaded-subs", projectId)
	)

	gormDB, err := NewGormConn()
	panicIfErr("start gormDB", err)

	gormDB.AutoMigrate(&Doc{}, &DocEmbedding{})

	geminiClient, err := NewGeminiClient(ctx, GeminiLLMConfig{
		ApiKey: apiKey,
	})
	panicIfErr("start gemini client", err)

	pubsubClient, err := pubsub.NewClient(ctx, projectId)
	panicIfErr("start pubsub client", err)

	fileUploadedSubscriber, err := pubsubClient.SubscriptionAdminClient.CreateSubscription(ctx, &pubsubpb.Subscription{
		Name:               subsName,
		Topic:              fmt.Sprintf("projects/%s/topics/file-uploaded", projectId),
		AckDeadlineSeconds: 120,
	})
	if err != nil {
		if status.Code(err) == codes.AlreadyExists {
			fileUploadedSubscriber, err = pubsubClient.SubscriptionAdminClient.GetSubscription(ctx, &pubsubpb.GetSubscriptionRequest{
				Subscription: subsName,
			})
			panicIfErr("get subscriber", err)
		} else {
			panicIfErr("create subscriber", err)
		}
	}

	fileUploadedListener := pubsubClient.Subscriber(fileUploadedSubscriber.GetName())
	err = fileUploadedListener.Receive(ctx, func(ctx context.Context, m *pubsub.Message) {
		byteAttribute, err := json.Marshal(m.Attributes)
		if err != nil {
			log.Printf("failed marshal attribute: %s\n", err.Error())
			return
		}

		attribute := FileUploadedAttribute{}

		err = json.Unmarshal(byteAttribute, &attribute)
		if err != nil {
			log.Printf("failed unmarshall attribute: %s\n", err.Error())
			return
		}

		switch attribute.EventType {
		case GCSEventTypeObjectFinalize:
			chunks, err := processObject(ctx, geminiClient, attribute)
			if err != nil {
				log.Printf(
					"failed process objectId: %s, bucketId: %s, eventType: %s, err: %s\n",
					attribute.ObjectId, attribute.BucketId, attribute.EventType, err.Error(),
				)

				return
			}

			doc := Doc{
				Id:        uuid.NewString(),
				BucketId:  attribute.BucketId,
				ObjectId:  attribute.ObjectId,
				CreatedAt: attribute.EventTime,
			}
			embeddings := []DocEmbedding{}

			for _, chunk := range chunks {
				embeddings = append(embeddings, DocEmbedding{
					Id:        uuid.NewString(),
					DocId:     doc.Id,
					Content:   chunk.Chunk,
					Embedding: chunk.Embedding,
					CreatedAt: time.Now(),
				})
			}

			err = CreateDoc(ctx, gormDB, doc, embeddings)
			if err != nil {
				log.Printf("failed create doc: %s", err.Error())
			}
		default:
			log.Printf("%s is not supported yet", attribute.EventType)
		}

		m.Ack()
	})

	panicIfErr("receive message", err)
}

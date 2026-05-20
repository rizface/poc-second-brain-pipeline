package main

import (
	"context"
	"log"
	"time"

	pgvector "github.com/pgvector/pgvector-go"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewGormConn() (*gorm.DB, error) {
	dsn := "host=localhost user=postgres password=password dbname=second_brain port=5432 sslmode=disable TimeZone=Asia/Jakarta"
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

type Doc struct {
	Id        string    `gorm:"column:id;type:uuid;primaryKey"`
	BucketId  string    `gorm:"column:bucket_id;not null"`
	ObjectId  string    `gorm:"column:object_id;not null"`
	CreatedAt time.Time `gorm:"column:created_at;type:timestamptz;not null"`

	Embeddings []DocEmbedding `gorm:"foreignKey:DocId;references:Id"`
}

func (d Doc) TableName() string {
	return "docs"
}

type DocEmbedding struct {
	Id        string    `gorm:"column:id;type:uuid;primaryKey"`
	DocId     string    `gorm:"column:doc_id"`
	Content   string    `gorm:"column:content"`
	Embedding []float32 `gorm:"column:embedding;type:vector(3072)"`
	CreatedAt time.Time `gorm:"column:created_at;type:timestamptz;not null"`
}

func (de DocEmbedding) TableName() string {
	return "doc_embeddings"
}

func CreateDoc(ctx context.Context, db *gorm.DB, doc Doc, embeddings []DocEmbedding) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.WithContext(ctx).Create(&doc).Error; err != nil {
			return err
		}

		for i, emb := range embeddings {
			log.Printf("Start inserting %d to db\n", i)

			query := "INSERT INTO doc_embeddings (id, doc_id, content, embedding, created_at) VALUES ($1, $2, $3, $4, $5)"
			err := tx.WithContext(ctx).Exec(query,
				emb.Id,
				emb.DocId,
				emb.Content,
				pgvector.NewVector(emb.Embedding),
				emb.CreatedAt,
			).Error
			if err != nil {
				return err
			}
		}

		return nil
	})
}

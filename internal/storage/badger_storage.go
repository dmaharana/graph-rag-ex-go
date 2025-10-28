package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/dgraph-io/badger/v4"
	"graph-rag-ex/internal/models"
	"strings"
	"time"
)

// BadgerRepositoryFactory implements RepositoryFactory using BadgerDB
type BadgerRepositoryFactory struct {
	db *badger.DB
}

// NewBadgerRepositoryFactory creates a new BadgerDB repository factory
func NewBadgerRepositoryFactory(dbPath string) (*BadgerRepositoryFactory, error) {
	opts := badger.DefaultOptions(dbPath)
	db, err := badger.Open(opts)
	if err != nil {
		return nil, fmt.Errorf("failed to open badger db: %w", err)
	}
	return &BadgerRepositoryFactory{db: db}, nil
}

// Close closes the database connection
func (f *BadgerRepositoryFactory) Close() error {
	return f.db.Close()
}

// Documents returns a document repository
func (f *BadgerRepositoryFactory) Documents() DocumentRepository {
	return &badgerDocumentRepository{db: f.db}
}

// Chunks returns a chunk repository
func (f *BadgerRepositoryFactory) Chunks() ChunkRepository {
	// TODO: Implement chunk repository
	return nil
}

// Graph returns a graph repository
func (f *BadgerRepositoryFactory) Graph() GraphRepository {
	// TODO: Implement graph repository
	return nil
}

// badgerDocumentRepository implements DocumentRepository using BadgerDB
type badgerDocumentRepository struct {
	db *badger.DB
}

func (r *badgerDocumentRepository) SaveDocument(ctx context.Context, doc *models.Document) error {
	doc.CreatedAt = time.Now()
	doc.UpdatedAt = time.Now()

	data, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("failed to marshal document: %w", err)
	}

	key := []byte(fmt.Sprintf("document:%s", doc.ID))
	return r.db.Update(func(txn *badger.Txn) error {
		return txn.Set(key, data)
	})
}

func (r *badgerDocumentRepository) GetDocument(ctx context.Context, id string) (*models.Document, error) {
	key := []byte(fmt.Sprintf("document:%s", id))
	var doc models.Document

	err := r.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get(key)
		if err != nil {
			return err
		}
		return item.Value(func(val []byte) error {
			return json.Unmarshal(val, &doc)
		})
	})

	if err != nil {
		return nil, fmt.Errorf("failed to get document: %w", err)
	}

	return &doc, nil
}

func (r *badgerDocumentRepository) ListDocuments(ctx context.Context, limit, offset int) ([]*models.Document, error) {
	var documents []*models.Document
	prefix := []byte("document:")

	err := r.db.View(func(txn *badger.Txn) error {
		opts := badger.DefaultIteratorOptions
		opts.PrefetchValues = true
		it := txn.NewIterator(opts)
		defer it.Close()

		for it.Seek(prefix); it.ValidForPrefix(prefix); it.Next() {
			item := it.Item()

			if len(documents) >= offset+limit {
				break
			}

			if len(documents) >= offset {
				var doc models.Document
				err := item.Value(func(val []byte) error {
					return json.Unmarshal(val, &doc)
				})
				if err != nil {
					return fmt.Errorf("failed to unmarshal document: %w", err)
				}
				documents = append(documents, &doc)
			}
		}
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to list documents: %w", err)
	}

	if len(documents) > limit {
		documents = documents[:limit]
	}

	return documents, nil
}

func (r *badgerDocumentRepository) DeleteDocument(ctx context.Context, id string) error {
	return r.db.Update(func(txn *badger.Txn) error {
		key := []byte(fmt.Sprintf("document:%s", id))
		return txn.Delete(key)
	})
}

func (r *badgerDocumentRepository) SearchDocuments(ctx context.Context, query string) ([]*models.Document, error) {
	// Simple implementation - in practice, you'd want full-text search
	allDocs, err := r.ListDocuments(ctx, 1000, 0)
	if err != nil {
		return nil, err
	}

	var results []*models.Document
	queryLower := strings.ToLower(query)

	for _, doc := range allDocs {
		if strings.Contains(strings.ToLower(doc.Title), queryLower) ||
			strings.Contains(strings.ToLower(doc.Content), queryLower) {
			results = append(results, doc)
		}
	}

	return results, nil
}

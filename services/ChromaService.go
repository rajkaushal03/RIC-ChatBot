package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"chatbot/config"
)

type ChromaService struct {
	baseURL    string
	tenant     string
	database   string
	collection string
	client     *http.Client

	mu           sync.Mutex
	collectionID string
}

type RetrievedChunk struct {
	Text       string
	DocumentID string
	FileName   string
	Page       int
	Relevance  float64
}

type chromaChunk struct {
	ID        string         `json:"id"`
	Text      string         `json:"text"`
	Page      int            `json:"page"`
	Embedding []float32      `json:"embedding"`
	Metadata  map[string]any `json:"metadata"`
}

type chromaHTTPError struct {
	statusCode int
	message    string
}

func (e *chromaHTTPError) Error() string {
	return fmt.Sprintf("Chroma returned HTTP %d: %s", e.statusCode, e.message)
}

func NewChromaService(cfg config.Config, client *http.Client) *ChromaService {
	return &ChromaService{
		baseURL:    strings.TrimRight(cfg.ChromaBaseURL, "/"),
		tenant:     cfg.ChromaTenant,
		database:   cfg.ChromaDatabase,
		collection: cfg.ChromaCollection,
		client:     client,
	}
}

func (s *ChromaService) Healthy(ctx context.Context) error {
	return s.request(ctx, http.MethodGet, "/api/v2/heartbeat", nil, nil)
}

func (s *ChromaService) Upsert(ctx context.Context, chunks []chromaChunk) error {
	if len(chunks) == 0 {
		return nil
	}
	collectionID, err := s.ensureCollection(ctx)
	if err != nil {
		return err
	}

	ids := make([]string, len(chunks))
	documents := make([]string, len(chunks))
	embeddings := make([][]float32, len(chunks))
	metadatas := make([]map[string]any, len(chunks))
	for i, chunk := range chunks {
		ids[i] = chunk.ID
		documents[i] = chunk.Text
		embeddings[i] = chunk.Embedding
		metadatas[i] = chunk.Metadata
	}
	body := struct {
		IDs        []string         `json:"ids"`
		Documents  []string         `json:"documents"`
		Embeddings [][]float32      `json:"embeddings"`
		Metadatas  []map[string]any `json:"metadatas"`
	}{
		IDs:        ids,
		Documents:  documents,
		Embeddings: embeddings,
		Metadatas:  metadatas,
	}
	return s.request(ctx, http.MethodPost, s.collectionPath(collectionID)+"/upsert", body, nil)
}

func (s *ChromaService) DeleteIDs(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	collectionID, err := s.ensureCollection(ctx)
	if err != nil {
		return err
	}
	return s.request(ctx, http.MethodPost, s.collectionPath(collectionID)+"/delete", struct {
		IDs []string `json:"ids"`
	}{IDs: ids}, nil)
}

func (s *ChromaService) DeleteDocument(ctx context.Context, documentID string) error {
	s.mu.Lock()
	collectionID := s.collectionID
	s.mu.Unlock()

	if collectionID == "" {
		var collection struct {
			ID string `json:"id"`
		}
		err := s.request(ctx, http.MethodGet, s.collectionPath(s.collection), nil, &collection)
		if isChromaNotFound(err) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("find Chroma collection: %w", err)
		}
		if collection.ID == "" {
			return fmt.Errorf("Chroma collection %q has no id", s.collection)
		}
		collectionID = collection.ID
		s.mu.Lock()
		s.collectionID = collectionID
		s.mu.Unlock()
	}

	err := s.request(
		ctx,
		http.MethodPost,
		s.collectionPath(collectionID)+"/delete",
		struct {
			Where map[string]string `json:"where"`
		}{
			Where: map[string]string{"document_id": documentID},
		},
		nil,
	)
	if isChromaNotFound(err) {
		s.mu.Lock()
		if s.collectionID == collectionID {
			s.collectionID = ""
		}
		s.mu.Unlock()
		return nil
	}
	if err != nil {
		return fmt.Errorf("delete document chunks from Chroma: %w", err)
	}
	return nil
}

func (s *ChromaService) Query(
	ctx context.Context,
	embedding []float32,
	count int,
) ([]RetrievedChunk, error) {
	if count <= 0 {
		return nil, nil
	}
	collectionID, err := s.ensureCollection(ctx)
	if err != nil {
		return nil, err
	}
	var response struct {
		Documents [][]*string        `json:"documents"`
		Metadatas [][]map[string]any `json:"metadatas"`
		Distances [][]*float64       `json:"distances"`
	}
	request := struct {
		QueryEmbeddings [][]float32 `json:"query_embeddings"`
		Count           int         `json:"n_results"`
		Include         []string    `json:"include"`
	}{
		QueryEmbeddings: [][]float32{embedding},
		Count:           count,
		Include:         []string{"documents", "metadatas", "distances"},
	}
	if err := s.request(ctx, http.MethodPost, s.collectionPath(collectionID)+"/query", request, &response); err != nil {
		return nil, err
	}

	var chunks []RetrievedChunk
	if len(response.Documents) == 0 {
		return chunks, nil
	}
	for i, text := range response.Documents[0] {
		if text == nil || strings.TrimSpace(*text) == "" {
			continue
		}
		chunk := RetrievedChunk{Text: *text}
		if len(response.Metadatas) > 0 && i < len(response.Metadatas[0]) {
			metadata := response.Metadatas[0][i]
			chunk.DocumentID, _ = metadata["document_id"].(string)
			chunk.FileName, _ = metadata["file_name"].(string)
			if page, ok := metadata["page"].(float64); ok {
				chunk.Page = int(page)
			}
		}
		if len(response.Distances) > 0 && i < len(response.Distances[0]) && response.Distances[0][i] != nil {
			chunk.Relevance = 1 - *response.Distances[0][i]
			if chunk.Relevance < 0 {
				chunk.Relevance = 0
			} else if chunk.Relevance > 1 {
				chunk.Relevance = 1
			}
		}
		chunks = append(chunks, chunk)
	}
	return chunks, nil
}

func (s *ChromaService) ensureCollection(ctx context.Context) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.collectionID != "" {
		return s.collectionID, nil
	}
	collectionPath := fmt.Sprintf(
		"/api/v2/tenants/%s/databases/%s/collections",
		url.PathEscape(s.tenant),
		url.PathEscape(s.database),
	)
	var response struct {
		ID string `json:"id"`
	}
	body := struct {
		Name        string         `json:"name"`
		GetOrCreate bool           `json:"get_or_create"`
		Metadata    map[string]any `json:"metadata"`
	}{
		Name:        s.collection,
		GetOrCreate: true,
		Metadata:    map[string]any{"hnsw:space": "cosine"},
	}
	if err := s.request(ctx, http.MethodPost, collectionPath, body, &response); err != nil {
		return "", err
	}
	if response.ID == "" {
		return "", fmt.Errorf("Chroma created collection %q without returning an id", s.collection)
	}
	s.collectionID = response.ID
	return response.ID, nil
}

func (s *ChromaService) collectionPath(id string) string {
	return fmt.Sprintf(
		"/api/v2/tenants/%s/databases/%s/collections/%s",
		url.PathEscape(s.tenant),
		url.PathEscape(s.database),
		url.PathEscape(id),
	)
}

func (s *ChromaService) request(
	ctx context.Context,
	method string,
	path string,
	body any,
	result any,
) error {
	var requestBody io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode Chroma request: %w", err)
		}
		requestBody = bytes.NewReader(encoded)
	}
	request, err := http.NewRequestWithContext(ctx, method, s.baseURL+path, requestBody)
	if err != nil {
		return fmt.Errorf("create Chroma request: %w", err)
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := s.client.Do(request)
	if err != nil {
		return fmt.Errorf("Chroma request failed: %w", err)
	}
	defer response.Body.Close()
	responseBytes, err := io.ReadAll(io.LimitReader(response.Body, 4<<20))
	if err != nil {
		return fmt.Errorf("read Chroma response: %w", err)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return &chromaHTTPError{
			statusCode: response.StatusCode,
			message:    strings.TrimSpace(string(responseBytes)),
		}
	}
	if result != nil && len(responseBytes) > 0 {
		if err := json.Unmarshal(responseBytes, result); err != nil {
			return fmt.Errorf("decode Chroma response: %w", err)
		}
	}
	return nil
}

func isChromaNotFound(err error) bool {
	var responseError *chromaHTTPError
	return errors.As(err, &responseError) && responseError.statusCode == http.StatusNotFound
}

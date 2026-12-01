package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"

	"chatbot/api"
	"chatbot/config"

	"github.com/labstack/echo/v4"
	pdf "github.com/ledongthuc/pdf"
)

type DocumentService struct {
	config  config.Config
	ollama  *OllamaService
	chroma  *ChromaService
	mu      sync.RWMutex
	indexMu sync.Mutex
	records map[string]documentRecord
}

type documentRecord struct {
	ID         string `json:"id"`
	FileName   string `json:"fileName"`
	FilePath   string `json:"filePath"`
	ChunkCount int    `json:"chunkCount"`
	Indexed    bool   `json:"indexed"`
}

type textChunk struct {
	Text string
	Page int
}

func NewDocumentService(
	cfg config.Config,
	ollama *OllamaService,
	chroma *ChromaService,
) (*DocumentService, error) {
	if err := os.MkdirAll(cfg.UploadDirectory, 0o750); err != nil {
		return nil, fmt.Errorf("create upload directory: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(cfg.DocumentIndexFile), 0o750); err != nil {
		return nil, fmt.Errorf("create document index directory: %w", err)
	}
	service := &DocumentService{
		config:  cfg,
		ollama:  ollama,
		chroma:  chroma,
		records: make(map[string]documentRecord),
	}
	if err := service.loadIndex(); err != nil {
		return nil, err
	}
	return service, nil
}

func (s *DocumentService) GetDocuments(ctx echo.Context) error {
	s.mu.RLock()
	documents := make([]api.Document, 0, len(s.records))
	for _, record := range s.records {
		id := record.ID
		fileName := record.FileName
		chunkCount := record.ChunkCount
		indexed := record.Indexed
		documents = append(documents, api.Document{
			Id:         &id,
			FileName:   &fileName,
			ChunkCount: &chunkCount,
			Indexed:    &indexed,
		})
	}
	s.mu.RUnlock()
	sort.Slice(documents, func(i, j int) bool {
		return strings.ToLower(*documents[i].FileName) < strings.ToLower(*documents[j].FileName)
	})
	return ctx.JSON(http.StatusOK, documents)
}

func (s *DocumentService) DeleteDocument(ctx echo.Context, documentID string) error {
	if documentID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "document id is required")
	}

	s.indexMu.Lock()
	defer s.indexMu.Unlock()

	s.mu.RLock()
	record, exists := s.records[documentID]
	s.mu.RUnlock()
	if !exists {
		return echo.NewHTTPError(http.StatusNotFound, "document not found")
	}
	filePath, err := s.documentFilePath(record)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "invalid stored document path").SetInternal(err)
	}
	if err := s.chroma.DeleteDocument(ctx.Request().Context(), documentID); err != nil {
		return echo.NewHTTPError(http.StatusBadGateway, "could not remove document vectors from Chroma").SetInternal(err)
	}
	if err := os.Remove(filePath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return echo.NewHTTPError(http.StatusInternalServerError, "document vectors were removed but the file could not be deleted").SetInternal(err)
	}

	s.mu.Lock()
	delete(s.records, documentID)
	err = s.saveIndexLocked()
	if err != nil {
		s.records[documentID] = record
	}
	s.mu.Unlock()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "document vectors and file were removed but the document index could not be updated; retry deletion").SetInternal(err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

func (s *DocumentService) PostDocumentsUpload(ctx echo.Context) error {
	maxRequestBytes := s.config.MaxUploadBytes + (1 << 20)
	ctx.Request().Body = http.MaxBytesReader(ctx.Response(), ctx.Request().Body, maxRequestBytes)
	fileHeader, err := ctx.FormFile("file")
	if err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			return echo.NewHTTPError(http.StatusRequestEntityTooLarge, "file exceeds the upload size limit").SetInternal(err)
		}
		return echo.NewHTTPError(http.StatusBadRequest, "file is required").SetInternal(err)
	}

	fileName := filepath.Base(strings.ReplaceAll(fileHeader.Filename, "\\", "/"))
	extension := strings.ToLower(filepath.Ext(fileName))
	if extension != ".pdf" && extension != ".md" && extension != ".txt" {
		return echo.NewHTTPError(http.StatusUnsupportedMediaType, "only PDF, Markdown, and plain-text files are supported")
	}
	uploaded, err := fileHeader.Open()
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "could not read uploaded file").SetInternal(err)
	}
	defer uploaded.Close()

	documentID, err := newDocumentID()
	if err != nil {
		return fmt.Errorf("create document id: %w", err)
	}
	temporaryFile, err := os.CreateTemp(s.config.UploadDirectory, ".upload-*")
	if err != nil {
		return fmt.Errorf("create uploaded file: %w", err)
	}
	temporaryPath := temporaryFile.Name()
	defer os.Remove(temporaryPath)

	written, copyErr := io.Copy(temporaryFile, io.LimitReader(uploaded, s.config.MaxUploadBytes+1))
	closeErr := temporaryFile.Close()
	if copyErr != nil {
		return fmt.Errorf("save uploaded file: %w", copyErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close uploaded file: %w", closeErr)
	}
	if written > s.config.MaxUploadBytes {
		return echo.NewHTTPError(http.StatusRequestEntityTooLarge, "file exceeds the upload size limit")
	}
	if written == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "uploaded file is empty")
	}

	filePath := filepath.Join(s.config.UploadDirectory, documentID+extension)
	if err := os.Rename(temporaryPath, filePath); err != nil {
		return fmt.Errorf("store uploaded file: %w", err)
	}
	record := documentRecord{
		ID:       documentID,
		FileName: fileName,
		FilePath: filePath,
	}
	s.indexMu.Lock()
	s.mu.Lock()
	s.records[record.ID] = record
	err = s.saveIndexLocked()
	if err != nil {
		delete(s.records, record.ID)
	}
	s.mu.Unlock()
	if err != nil {
		s.indexMu.Unlock()
		_ = os.Remove(filePath)
		return fmt.Errorf("save document index: %w", err)
	}

	indexErr := s.indexDocument(ctx.Request().Context(), record.ID)
	s.indexMu.Unlock()
	if indexErr != nil {
		return echo.NewHTTPError(
			http.StatusBadGateway,
			"document was stored but indexing failed; use reindex to retry",
		).SetInternal(indexErr)
	}

	message := "Document uploaded and indexed."
	return ctx.JSON(http.StatusCreated, api.UploadResponse{
		DocumentId: &documentID,
		FileName:   &fileName,
		Message:    &message,
	})
}

func (s *DocumentService) PostDocumentsReindex(ctx echo.Context) error {
	s.indexMu.Lock()
	defer s.indexMu.Unlock()

	s.mu.RLock()
	ids := make([]string, 0, len(s.records))
	for id := range s.records {
		ids = append(ids, id)
	}
	s.mu.RUnlock()
	sort.Strings(ids)

	indexedChunks := 0
	for _, id := range ids {
		if err := s.indexDocument(ctx.Request().Context(), id); err != nil {
			return echo.NewHTTPError(
				http.StatusBadGateway,
				fmt.Sprintf("reindex failed for document %s", id),
			).SetInternal(err)
		}
		s.mu.RLock()
		indexedChunks += s.records[id].ChunkCount
		s.mu.RUnlock()
	}

	status := "complete"
	indexedDocuments := len(ids)
	return ctx.JSON(http.StatusOK, api.ReindexResponse{
		Status:           &status,
		IndexedDocuments: &indexedDocuments,
		IndexedChunks:    &indexedChunks,
	})
}

func (s *DocumentService) Search(
	ctx echo.Context,
	query string,
	count int,
) ([]RetrievedChunk, error) {
	s.mu.RLock()
	hasIndexedDocuments := false
	for _, record := range s.records {
		if record.Indexed {
			hasIndexedDocuments = true
			break
		}
	}
	s.mu.RUnlock()
	if !hasIndexedDocuments {
		return nil, nil
	}
	embeddings, err := s.ollama.Embeddings(ctx.Request().Context(), []string{query})
	if err != nil {
		return nil, fmt.Errorf("embed chat question: %w", err)
	}
	chunks, err := s.chroma.Query(ctx.Request().Context(), embeddings[0], count)
	if err != nil {
		return nil, fmt.Errorf("retrieve document chunks: %w", err)
	}
	return chunks, nil
}

func (s *DocumentService) indexDocument(ctx context.Context, id string) error {
	s.mu.RLock()
	record, exists := s.records[id]
	s.mu.RUnlock()
	if !exists {
		return fmt.Errorf("document %q is not registered", id)
	}

	chunks, err := extractChunks(record.FilePath, s.config.ChunkSize, s.config.ChunkOverlap)
	if err != nil {
		return fmt.Errorf("extract text from %q: %w", record.FileName, err)
	}
	if len(chunks) == 0 {
		return fmt.Errorf("document %q contains no extractable text", record.FileName)
	}
	texts := make([]string, len(chunks))
	for i := range chunks {
		texts[i] = chunks[i].Text
	}
	embeddings, err := s.ollama.Embeddings(ctx, texts)
	if err != nil {
		return fmt.Errorf("embed %q: %w", record.FileName, err)
	}
	vectorChunks := make([]chromaChunk, len(chunks))
	for i, chunk := range chunks {
		vectorChunks[i] = chromaChunk{
			ID:        fmt.Sprintf("%s-%06d", id, i),
			Text:      chunk.Text,
			Page:      chunk.Page,
			Embedding: embeddings[i],
			Metadata: map[string]any{
				"document_id": id,
				"file_name":   record.FileName,
				"page":        chunk.Page,
				"chunk_index": i,
			},
		}
	}
	if err := s.chroma.Upsert(ctx, vectorChunks); err != nil {
		return fmt.Errorf("index %q in Chroma: %w", record.FileName, err)
	}
	if record.ChunkCount > len(chunks) {
		obsoleteIDs := make([]string, 0, record.ChunkCount-len(chunks))
		for i := len(chunks); i < record.ChunkCount; i++ {
			obsoleteIDs = append(obsoleteIDs, fmt.Sprintf("%s-%06d", id, i))
		}
		if err := s.chroma.DeleteIDs(ctx, obsoleteIDs); err != nil {
			return fmt.Errorf("remove obsolete chunks for %q: %w", record.FileName, err)
		}
	}

	s.mu.Lock()
	record.ChunkCount = len(chunks)
	record.Indexed = true
	s.records[id] = record
	err = s.saveIndexLocked()
	s.mu.Unlock()
	if err != nil {
		return fmt.Errorf("save index state for %q: %w", record.FileName, err)
	}
	return nil
}

func (s *DocumentService) loadIndex() error {
	data, err := os.ReadFile(s.config.DocumentIndexFile)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read document index: %w", err)
	}
	var records []documentRecord
	if err := json.Unmarshal(data, &records); err != nil {
		return fmt.Errorf("decode document index: %w", err)
	}
	for _, record := range records {
		if record.ID == "" || record.FileName == "" || record.FilePath == "" {
			return fmt.Errorf("document index contains a record with missing fields")
		}
		if _, err := os.Stat(record.FilePath); errors.Is(err, os.ErrNotExist) {
			record.Indexed = false
			record.ChunkCount = 0
		} else if err != nil {
			return fmt.Errorf("check indexed document %q: %w", record.FileName, err)
		}
		s.records[record.ID] = record
	}
	return nil
}

func (s *DocumentService) saveIndexLocked() error {
	records := make([]documentRecord, 0, len(s.records))
	for _, record := range s.records {
		records = append(records, record)
	}
	sort.Slice(records, func(i, j int) bool { return records[i].ID < records[j].ID })
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return fmt.Errorf("encode document index: %w", err)
	}
	temporaryFile, err := os.CreateTemp(filepath.Dir(s.config.DocumentIndexFile), ".documents-*.json")
	if err != nil {
		return fmt.Errorf("create document index temp file: %w", err)
	}
	temporaryPath := temporaryFile.Name()
	defer os.Remove(temporaryPath)
	if _, err := temporaryFile.Write(data); err != nil {
		_ = temporaryFile.Close()
		return fmt.Errorf("write document index: %w", err)
	}
	if err := temporaryFile.Sync(); err != nil {
		_ = temporaryFile.Close()
		return fmt.Errorf("sync document index: %w", err)
	}
	if err := temporaryFile.Close(); err != nil {
		return fmt.Errorf("close document index: %w", err)
	}
	if err := os.Rename(temporaryPath, s.config.DocumentIndexFile); err != nil {
		return fmt.Errorf("replace document index: %w", err)
	}
	return nil
}

func (s *DocumentService) documentFilePath(record documentRecord) (string, error) {
	uploadDirectory, err := filepath.Abs(s.config.UploadDirectory)
	if err != nil {
		return "", fmt.Errorf("resolve upload directory: %w", err)
	}
	filePath, err := filepath.Abs(record.FilePath)
	if err != nil {
		return "", fmt.Errorf("resolve document path: %w", err)
	}
	relativePath, err := filepath.Rel(uploadDirectory, filePath)
	if err != nil {
		return "", fmt.Errorf("check document path: %w", err)
	}
	if relativePath == ".." || strings.HasPrefix(relativePath, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("document path is outside the upload directory")
	}
	return filePath, nil
}

func newDocumentID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(bytes)
	return fmt.Sprintf(
		"%s-%s-%s-%s-%s",
		encoded[:8],
		encoded[8:12],
		encoded[12:16],
		encoded[16:20],
		encoded[20:],
	), nil
}

func extractChunks(filePath string, chunkSize, overlap int) ([]textChunk, error) {
	switch strings.ToLower(filepath.Ext(filePath)) {
	case ".pdf":
		return extractPDFChunks(filePath, chunkSize, overlap)
	case ".txt", ".md":
		data, err := os.ReadFile(filePath)
		if err != nil {
			return nil, err
		}
		if !utf8.Valid(data) || strings.ContainsRune(string(data), '\x00') {
			return nil, fmt.Errorf("text document is not valid UTF-8 text")
		}
		return splitIntoChunks(string(data), 0, chunkSize, overlap), nil
	default:
		return nil, fmt.Errorf("unsupported document type %q", filepath.Ext(filePath))
	}
}

func extractPDFChunks(filePath string, chunkSize, overlap int) ([]textChunk, error) {
	file, reader, err := pdf.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var chunks []textChunk
	for pageNumber := 1; pageNumber <= reader.NumPage(); pageNumber++ {
		text, err := reader.Page(pageNumber).GetPlainText(nil)
		if err != nil {
			return nil, fmt.Errorf("read page %d: %w", pageNumber, err)
		}
		chunks = append(chunks, splitIntoChunks(text, pageNumber, chunkSize, overlap)...)
	}
	return chunks, nil
}

func splitIntoChunks(text string, page, chunkSize, overlap int) []textChunk {
	runes := []rune(strings.TrimSpace(text))
	var chunks []textChunk
	for start := 0; start < len(runes); {
		end := start + chunkSize
		if end > len(runes) {
			end = len(runes)
		}
		content := strings.TrimSpace(string(runes[start:end]))
		if content != "" {
			chunks = append(chunks, textChunk{Text: content, Page: page})
		}
		if end == len(runes) {
			break
		}
		start = end - overlap
	}
	return chunks
}

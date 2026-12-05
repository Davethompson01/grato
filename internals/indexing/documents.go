package indexing

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

type CodeDocument struct {
	ID          string `json:"id"`
	Symbol      string `json:"symbol"`
	Kind        string `json:"kind"`
	Package     string `json:"package"`
	FilePath    string `json:"file_path"`
	StartLine   int    `json:"start_line"`
	EndLine     int    `json:"end_line"`
	Content     string `json:"content"`
	ContentHash string `json:"content_hash"`
}

// EmbeddingText adds useful code metadata to the source snippet.
// This is the text we send to the embedding model.
func (d CodeDocument) EmbeddingText() string {
	return fmt.Sprintf(
		"Symbol: %s\nKind: %s\nPackage: %s\nFile: %s\n\n%s",
		d.Symbol,
		d.Kind,
		d.Package,
		d.FilePath,
		d.Content,
	)
}

func newDocumentID(filePath, kind, symbol, content string) string {
	sum := sha256.Sum256([]byte(
		filePath + "|" + kind + "|" + symbol + "|" + content,
	))

	return hex.EncodeToString(sum[:16])
}

func newContentHash(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

func normalizeSymbol(symbol string) string {
	return strings.TrimSpace(symbol)
}

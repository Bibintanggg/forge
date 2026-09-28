package service

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

type ToolsService struct{}

func NewToolsService() *ToolsService {
	return &ToolsService{}
}

func (s *ToolsService) FormatJSON(input string) (string, error) {
	var formatted bytes.Buffer

	err := json.Indent(&formatted, []byte(input), "", "  ")
	if err != nil {
		return "", err
	}

	return formatted.String(), nil
}

func (s *ToolsService) ValidateJSON(input string) bool {
	valid := json.Valid([]byte(input))
	return valid
}

func (s *ToolsService) HashSHA256(input string) string {
	data := []byte(input)

	hash := sha256.Sum256(data)
	result := hex.EncodeToString(hash[:])

	return result
}

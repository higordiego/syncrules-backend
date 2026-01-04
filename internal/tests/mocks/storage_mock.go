package mocks

import (
	"context"
	"io"
	"strings"
)

// MockStorage is a mock implementation of storage.Storage
type MockStorage struct {
	Files map[string][]byte
	Error error
}

// NewMockStorage creates a new mock storage
func NewMockStorage() *MockStorage {
	return &MockStorage{
		Files: make(map[string][]byte),
	}
}

func (m *MockStorage) Upload(ctx context.Context, key string, reader io.Reader, contentType string) (string, error) {
	if m.Error != nil {
		return "", m.Error
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		return "", err
	}
	m.Files[key] = data
	return key, nil
}

func (m *MockStorage) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	data, ok := m.Files[key]
	if !ok {
		return nil, &storageError{msg: "file not found"}
	}
	return io.NopCloser(strings.NewReader(string(data))), nil
}

type storageError struct {
	msg string
}

func (e *storageError) Error() string {
	return e.msg
}

func (m *MockStorage) Delete(ctx context.Context, key string) error {
	if m.Error != nil {
		return m.Error
	}
	delete(m.Files, key)
	return nil
}

func (m *MockStorage) Exists(ctx context.Context, key string) (bool, error) {
	if m.Error != nil {
		return false, m.Error
	}
	_, exists := m.Files[key]
	return exists, nil
}

func (m *MockStorage) GetURL(ctx context.Context, key string) (string, error) {
	if m.Error != nil {
		return "", m.Error
	}
	return "https://example.com/" + key, nil
}

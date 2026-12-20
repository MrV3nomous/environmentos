package domain

import "time"

type FileRecord struct {
	Path       string    `json:"path"`
	Language   string    `json:"language"`
	Hash       string    `json:"hash"`
	Size       int64     `json:"size"`
	ModifiedAt time.Time `json:"modifiedAt"`
}
type Symbol struct {
	FilePath   string `json:"filePath"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	LineStart  int    `json:"lineStart"`
	LineEnd    int    `json:"lineEnd"`
	Confidence string `json:"confidence"`
}

type GitState struct {
	Branch   string   `json:"branch"`
	Revision string   `json:"revision"`
	Dirty    bool     `json:"dirty"`
	Changed  []string `json:"changed"`
	Ahead    int      `json:"ahead,omitempty"`
	Behind   int      `json:"behind,omitempty"`
}

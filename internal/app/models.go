package app

import (
	"github.com/MrV3nomous/environment-os/internal/domain"
	"time"
)

type Project struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	RootPath     string     `json:"rootPath"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
	LastScanAt   *time.Time `json:"lastScanAt,omitempty"`
	LastRevision string     `json:"lastRevision,omitempty"`
	LastBranch   string     `json:"lastBranch,omitempty"`
}
type FileRecord = domain.FileRecord
type Symbol = domain.Symbol
type Edge struct {
	SourcePath string `json:"sourcePath"`
	TargetPath string `json:"targetPath"`
	Relation   string `json:"relation"`
	Confidence string `json:"confidence"`
	Evidence   string `json:"evidence,omitempty"`
}
type Memory struct {
	ID             string    `json:"id"`
	Title          string    `json:"title"`
	Content        string    `json:"content"`
	Kind           string    `json:"kind"`
	Trust          string    `json:"trust"`
	Confidence     float64   `json:"confidence"`
	Provenance     string    `json:"provenance"`
	SourcePath     string    `json:"sourcePath,omitempty"`
	SourceRevision string    `json:"sourceRevision,omitempty"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}
type Event struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Title      string         `json:"title"`
	Details    map[string]any `json:"details,omitempty"`
	Trust      string         `json:"trust"`
	Revision   string         `json:"revision,omitempty"`
	OccurredAt time.Time      `json:"occurredAt"`
}
type SearchHit struct {
	Path      string  `json:"path"`
	Score     float64 `json:"score"`
	Language  string  `json:"language"`
	Snippet   string  `json:"snippet"`
	LineStart int     `json:"lineStart"`
	LineEnd   int     `json:"lineEnd"`
	Hash      string  `json:"hash"`
}
type ContextResult struct {
	Project      Project       `json:"project"`
	Query        string        `json:"query"`
	Revision     string        `json:"revision,omitempty"`
	Branch       string        `json:"branch,omitempty"`
	GeneratedAt  time.Time     `json:"generatedAt"`
	Items        []ContextItem `json:"items"`
	Memories     []Memory      `json:"memories"`
	Warnings     []string      `json:"warnings,omitempty"`
	ApproxTokens int           `json:"approxTokens"`
}
type ContextItem struct {
	Path      string `json:"path"`
	Reason    string `json:"reason"`
	Hash      string `json:"hash"`
	LineStart int    `json:"lineStart"`
	LineEnd   int    `json:"lineEnd"`
	Content   string `json:"content"`
	Trust     string `json:"trust"`
}
type GitState = domain.GitState
type ImpactReport struct {
	Project          Project   `json:"project"`
	GeneratedAt      time.Time `json:"generatedAt"`
	Git              GitState  `json:"git"`
	ChangedFiles     []string  `json:"changedFiles"`
	Dependants       []Edge    `json:"dependants"`
	SuggestedTests   []string  `json:"suggestedTests"`
	RelevantMemories []Memory  `json:"relevantMemories"`
	Findings         []string  `json:"findings"`
	Trust            string    `json:"trust"`
}
type Integration struct {
	ID            string            `json:"id"`
	Provider      string            `json:"provider"`
	DisplayName   string            `json:"displayName"`
	Config        map[string]string `json:"config"`
	Enabled       bool              `json:"enabled"`
	LastCheckedAt *time.Time        `json:"lastCheckedAt,omitempty"`
	LastStatus    string            `json:"lastStatus,omitempty"`
	LastMessage   string            `json:"lastMessage,omitempty"`
}
type IntegrationResult struct {
	Provider  string         `json:"provider"`
	Status    string         `json:"status"`
	Message   string         `json:"message"`
	CheckedAt time.Time      `json:"checkedAt"`
	Details   map[string]any `json:"details,omitempty"`
}
type ScanProgress struct {
	Phase    string         `json:"phase"`
	Message  string         `json:"message"`
	Complete bool           `json:"complete,omitempty"`
	Result   map[string]any `json:"result,omitempty"`
	Error    string         `json:"error,omitempty"`
}
type Dashboard struct {
	Project        *Project      `json:"project,omitempty"`
	Projects       []Project     `json:"projects"`
	FileCount      int           `json:"fileCount"`
	SymbolCount    int           `json:"symbolCount"`
	EdgeCount      int           `json:"edgeCount"`
	MemoryCount    int           `json:"memoryCount"`
	EventCount     int           `json:"eventCount"`
	Git            *GitState     `json:"git,omitempty"`
	RecentEvents   []Event       `json:"recentEvents"`
	RecentMemories []Memory      `json:"recentMemories"`
	Integrations   []Integration `json:"integrations"`
	Health         string        `json:"health"`
}
type ReplayFile struct {
	Path        string `json:"path"`
	ContentHash string `json:"contentHash"`
	SizeBytes   int64  `json:"sizeBytes"`
	Content     string `json:"content"`
}
type ReplayResult struct {
	Project        Project      `json:"project"`
	Revision       string       `json:"revision"`
	CommitTime     time.Time    `json:"commitTime"`
	Subject        string       `json:"subject"`
	ChangedFiles   []string     `json:"changedFiles"`
	Files          []ReplayFile `json:"files"`
	RecordedEvents []Event      `json:"recordedEvents"`
	Memories       []Memory     `json:"memories"`
	Limitations    []string     `json:"limitations"`
}

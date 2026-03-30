package domain

type Question struct {
	Text string `json:"text"`
}

type Answer struct {
	Text    string            `json:"text"`
	Sources []SourceReference `json:"sources"`
}

type SourceReference struct {
	DocumentName string `json:"document_name"`
	ChunkIndex   int    `json:"chunk_index"`
	Content      string `json:"content"`
}

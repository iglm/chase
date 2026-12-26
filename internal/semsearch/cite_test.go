package semsearch

import (
	"math"
	"testing"
)

func TestFormatCitations(t *testing.T) {
	tests := []struct {
		name     string
		hits     []StoreHit
		minScore float64
		want     string
		wantAbst bool
	}{
		{
			name:     "empty hits abstains",
			hits:     nil,
			minScore: 0.2,
			want:     "",
			wantAbst: true,
		},
		{
			name: "all below minScore abstains",
			hits: []StoreHit{
				{
					Chunk: ChunkRecord{Source: "a.md", Section: "Intro", StartOffset: 0, EndOffset: 50, ContentHash: "deadbeef"},
					Score: 0.19,
				},
			},
			minScore: 0.2,
			want:     "",
			wantAbst: true,
		},
		{
			name: "nan score is rejected and abstains",
			hits: []StoreHit{
				{
					Chunk: ChunkRecord{Source: "nan.md", StartOffset: 0, EndOffset: 10, ContentHash: "1111"},
					Score: math.NaN(),
				},
			},
			minScore: 0.0,
			want:     "",
			wantAbst: true,
		},
		{
			name: "single hit meeting threshold exactly",
			hits: []StoreHit{
				{
					Chunk: ChunkRecord{
						Source:      "docs/arch.md",
						Section:     "Auth",
						StartOffset: 10,
						EndOffset:   120,
						ContentHash: "abc123def456",
					},
					Score: 0.5,
				},
			},
			minScore: 0.5,
			want:     "[1] docs/arch.md (Auth) [10:120] sha=abc123def456",
			wantAbst: false,
		},
		{
			name: "filters low scores and renumbers sequentially",
			hits: []StoreHit{
				{
					Chunk: ChunkRecord{
						Source:      "low.md",
						Section:     "Skip",
						StartOffset: 0,
						EndOffset:   20,
						ContentHash: "0000",
					},
					Score: 0.1,
				},
				{
					Chunk: ChunkRecord{
						Source:      "docs/rag.md",
						Section:     "Chunking",
						StartOffset: 12,
						EndOffset:   240,
						ContentHash: "aaaa1111",
					},
					Score: 0.85,
				},
				{
					Chunk: ChunkRecord{
						Source:      "docs/store.md",
						StartOffset: 0,
						EndOffset:   99,
						ContentHash: "bbbb2222",
					},
					Score: 0.4,
				},
			},
			minScore: 0.4,
			want: "[1] docs/rag.md (Chunking) [12:240] sha=aaaa1111\n" +
				"[2] docs/store.md [0:99] sha=bbbb2222",
			wantAbst: false,
		},
		{
			name: "omits empty section and sha and defaults empty source",
			hits: []StoreHit{
				{
					Chunk: ChunkRecord{
						Source:      "   ",
						Section:     "  ",
						StartOffset: 5,
						EndOffset:   15,
						ContentHash: "",
					},
					Score: 0.9,
				},
			},
			minScore: 0.5,
			want:     "[1] unknown [5:15]",
			wantAbst: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, abst := FormatCitations(tc.hits, tc.minScore)
			if abst != tc.wantAbst {
				t.Fatalf("abstained = %v, want %v (output=%q)", abst, tc.wantAbst, got)
			}
			if got != tc.want {
				t.Fatalf("FormatCitations() = %q, want %q", got, tc.want)
			}
		})
	}
}

package compute

import (
	"strings"
	"testing"
)

func TestDefaultTaskCommandSelectsBatchImplementations(t *testing.T) {
	cases := map[string][]string{
		"llm_batch":       {"modelscope", "from vllm import LLM", "llm-results.jsonl"},
		"embedding_batch": {"SentenceTransformer", "embeddings.jsonl", "snapshot_download"},
		"rerank_batch":    {"CrossEncoder", "rerank.jsonl", "snapshot_download"},
		"ocr_batch":       {"PaddleOCR", "ocr-results.jsonl", "paddleocr==2.7.3"},
	}
	for taskType, markers := range cases {
		command := strings.Join(DefaultTaskCommand(taskType, nil), " ")
		for _, marker := range markers {
			if !strings.Contains(command, marker) {
				t.Fatalf("%s command missing %q", taskType, marker)
			}
		}
	}
	if got := DefaultTaskCommand("custom", nil); len(got) != 1 || got[0] != "run-custom" {
		t.Fatalf("custom command=%+v", got)
	}
}

package services

import (
	"strings"
	"testing"
)

func TestBGERuntimeCommandUsesDomesticPyPIAndModelScopeRuntime(t *testing.T) {
	command := BGERuntimeCommand()
	for _, want := range []string{
		`python -m pip install -i "$PYPI_INDEX_URL"`,
		"fastapi",
		"uvicorn",
		"sentence-transformers",
		"modelscope",
		`uvicorn app:app --host 0.0.0.0 --port "$PORT"`,
	} {
		if !strings.Contains(command, want) {
			t.Fatalf("BGERuntimeCommand() missing %q in %q", want, command)
		}
	}
}

func TestBGERuntimeAppSourceRendersEmbeddingRuntime(t *testing.T) {
	source := BGERuntimeAppSource("embedding")
	for _, want := range []string{
		`MODEL_NAME = os.getenv("MODEL_NAME", "Xorbits/bge-m3")`,
		`FastAPI(title="WorkstationCFN BGE-M3 Embedding")`,
		"SentenceTransformer(resolve_model_path())",
		`@app.post("/v1/embeddings")`,
		`ignore_file_pattern=["*.bin", "*.onnx", "*.h5", "*.msgpack"]`,
	} {
		if !strings.Contains(source, want) {
			t.Fatalf("embedding runtime source missing %q", want)
		}
	}
}

func TestBGERuntimeAppSourceRendersRerankRuntime(t *testing.T) {
	source := BGERuntimeAppSource("rerank")
	for _, want := range []string{
		`MODEL_NAME = os.getenv("MODEL_NAME", "AI-ModelScope/bge-reranker-v2-m3")`,
		`FastAPI(title="WorkstationCFN BGE Rerank")`,
		"CrossEncoder(resolve_model_path())",
		`@app.post("/v1/rerank")`,
		`ignore_file_pattern=["*.bin", "*.onnx", "*.h5", "*.msgpack"]`,
	} {
		if !strings.Contains(source, want) {
			t.Fatalf("rerank runtime source missing %q", want)
		}
	}
}

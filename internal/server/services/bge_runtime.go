package services

import "strings"

func BGERuntimeCommand() string {
	return `python -m pip install -i "$PYPI_INDEX_URL" --no-cache-dir fastapi uvicorn sentence-transformers modelscope && cd /tmp && uvicorn app:app --host 0.0.0.0 --port "$PORT"`
}

func BGERuntimeAppSource(templateType string) string {
	if templateType == "rerank" {
		return strings.TrimSpace(`
import os
from typing import List, Union

from fastapi import FastAPI
from pydantic import BaseModel
from sentence_transformers import CrossEncoder


MODEL_NAME = os.getenv("MODEL_NAME", "AI-ModelScope/bge-reranker-v2-m3")
MODEL_DIR = os.getenv("MODEL_DIR", "/models")
MODEL_SOURCE = os.getenv("MODEL_SOURCE", "modelscope").lower()


def resolve_model_path():
    os.makedirs(MODEL_DIR, exist_ok=True)
    if MODEL_SOURCE == "modelscope":
        from modelscope import snapshot_download

        return snapshot_download(
            model_id=MODEL_NAME,
            cache_dir=MODEL_DIR,
            ignore_file_pattern=["*.bin", "*.onnx", "*.h5", "*.msgpack"],
        )
    return MODEL_NAME


app = FastAPI(title="WorkstationCFN BGE Rerank")
model = CrossEncoder(resolve_model_path())


class RerankDocument(BaseModel):
    text: str


class RerankRequest(BaseModel):
    query: str
    documents: List[Union[str, RerankDocument]]
    top_n: int | None = None
    model: str = MODEL_NAME


@app.get("/health")
def health():
    return {"status": "ok", "model": MODEL_NAME, "source": MODEL_SOURCE}


@app.post("/v1/rerank")
def rerank(req: RerankRequest):
    texts = [doc if isinstance(doc, str) else doc.text for doc in req.documents]
    pairs = [(req.query, text) for text in texts]
    scores = model.predict(pairs).tolist()
    results = [
        {"index": index, "relevance_score": float(score), "document": {"text": texts[index]}}
        for index, score in enumerate(scores)
    ]
    results.sort(key=lambda item: item["relevance_score"], reverse=True)
    if req.top_n is not None:
        results = results[: req.top_n]
    return {"model": req.model, "results": results}
`)
	}
	return strings.TrimSpace(`
import os
from typing import List, Union

from fastapi import FastAPI
from pydantic import BaseModel
from sentence_transformers import SentenceTransformer


MODEL_NAME = os.getenv("MODEL_NAME", "Xorbits/bge-m3")
MODEL_DIR = os.getenv("MODEL_DIR", "/models")
MODEL_SOURCE = os.getenv("MODEL_SOURCE", "modelscope").lower()


def resolve_model_path():
    os.makedirs(MODEL_DIR, exist_ok=True)
    if MODEL_SOURCE == "modelscope":
        from modelscope import snapshot_download

        return snapshot_download(
            model_id=MODEL_NAME,
            cache_dir=MODEL_DIR,
            ignore_file_pattern=["*.bin", "*.onnx", "*.h5", "*.msgpack"],
        )
    return MODEL_NAME


app = FastAPI(title="WorkstationCFN BGE-M3 Embedding")
model = SentenceTransformer(resolve_model_path())


class EmbeddingRequest(BaseModel):
    input: Union[str, List[str]]
    model: str = MODEL_NAME


@app.get("/health")
def health():
    return {"status": "ok", "model": MODEL_NAME, "source": MODEL_SOURCE}


@app.post("/v1/embeddings")
def embeddings(req: EmbeddingRequest):
    inputs = req.input if isinstance(req.input, list) else [req.input]
    vectors = model.encode(inputs, normalize_embeddings=True).tolist()
    return {
        "object": "list",
        "model": req.model,
        "data": [
            {"object": "embedding", "index": index, "embedding": vector}
            for index, vector in enumerate(vectors)
        ],
    }
`)
}

import os
from typing import List, Union

from fastapi import FastAPI
from pydantic import BaseModel
from sentence_transformers import CrossEncoder


MODEL_NAME = os.getenv("MODEL_NAME", "AI-ModelScope/bge-reranker-v2-m3")
MODEL_DIR = os.getenv("MODEL_DIR", "/models")
MODEL_SOURCE = os.getenv("MODEL_SOURCE", "modelscope").lower()


def resolve_model_path() -> str:
    os.makedirs(MODEL_DIR, exist_ok=True)
    if MODEL_SOURCE == "modelscope":
        from modelscope import snapshot_download

        return snapshot_download(model_id=MODEL_NAME, cache_dir=MODEL_DIR)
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

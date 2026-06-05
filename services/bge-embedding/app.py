import os
from typing import List, Union

from fastapi import FastAPI
from pydantic import BaseModel
from sentence_transformers import SentenceTransformer


MODEL_NAME = os.getenv("MODEL_NAME", "Xorbits/bge-m3")
MODEL_DIR = os.getenv("MODEL_DIR", "/models")
MODEL_SOURCE = os.getenv("MODEL_SOURCE", "modelscope").lower()


def resolve_model_path() -> str:
    os.makedirs(MODEL_DIR, exist_ok=True)
    if MODEL_SOURCE == "modelscope":
        from modelscope import snapshot_download

        return snapshot_download(model_id=MODEL_NAME, cache_dir=MODEL_DIR)
    return MODEL_NAME

app = FastAPI(title="WorkstationCFN BGE-M3 Embedding")
model = SentenceTransformer(resolve_model_path(), cache_folder=MODEL_DIR)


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

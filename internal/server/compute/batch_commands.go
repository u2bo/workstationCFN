package compute

import "strings"

func DefaultTaskCommand(taskType string, params map[string]any) []string {
	_ = params
	switch taskType {
	case "llm_batch":
		return []string{"sh", "-lc", LLMBatchCommand()}
	case "embedding_batch":
		return []string{"sh", "-lc", BGEEmbeddingBatchCommand()}
	case "rerank_batch":
		return []string{"sh", "-lc", BGERerankBatchCommand()}
	case "ocr_batch":
		return []string{"sh", "-lc", PaddleOCRBatchCommand()}
	default:
		return []string{"run-" + taskType}
	}
}

func LLMBatchCommand() string {
	return strings.TrimSpace(`
python -m pip install -i "$PYPI_INDEX_URL" --no-cache-dir modelscope &&
python - <<'PY'
import json
import os

from modelscope import snapshot_download
from vllm import LLM, SamplingParams


def bool_env(name, default=False):
    value = os.getenv(name)
    if value is None:
        return default
    return value.strip().lower() in ("1", "true", "yes", "on")


def int_env(name, default):
    value = os.getenv(name, "")
    try:
        return int(float(value))
    except ValueError:
        return default


def float_env(name, default):
    value = os.getenv(name, "")
    try:
        return float(value)
    except ValueError:
        return default


def split_patterns(value):
    return [item.strip() for item in value.split(",") if item.strip()]


def model_path():
    model_name = os.getenv("MODEL_NAME", "Qwen/Qwen2.5-1.5B-Instruct")
    model_source = os.getenv("MODEL_SOURCE", "modelscope").strip().lower()
    model_dir = os.getenv("MODEL_DIR", "/models")
    os.makedirs(model_dir, exist_ok=True)
    if model_source == "modelscope":
        kwargs = {"model_id": model_name, "cache_dir": model_dir}
        ignore_patterns = split_patterns(os.getenv("IGNORE_FILE_PATTERN", "*.bin"))
        if ignore_patterns:
            kwargs["ignore_file_pattern"] = ignore_patterns
        return snapshot_download(**kwargs)
    return model_name


def message_text(messages):
    parts = []
    for message in messages:
        if isinstance(message, dict):
            role = str(message.get("role") or "").strip()
            content = str(message.get("content") or "").strip()
            if content:
                parts.append(f"{role}: {content}" if role else content)
    return "\n".join(parts)


def prompt_from_line(line):
    line = line.strip()
    if not line:
        return None, None
    try:
        item = json.loads(line)
    except json.JSONDecodeError:
        item = {"prompt": line}
    if isinstance(item, str):
        item = {"prompt": item}
    if not isinstance(item, dict):
        item = {"prompt": str(item)}
    prompt_field = os.getenv("PROMPT_FIELD", "prompt")
    prompt = str(item.get(prompt_field) or item.get("prompt") or item.get("text") or item.get("query") or "")
    if not prompt and isinstance(item.get("messages"), list):
        prompt = message_text(item["messages"])
    system_prompt = os.getenv("SYSTEM_PROMPT", "").strip()
    if system_prompt:
        prompt = system_prompt + "\n\n" + prompt
    return item, prompt.strip()


input_source = os.environ["INPUT_SOURCE"]
output_dir = os.getenv("OUTPUT_DIR", "/data/output/llm")
batch_size = max(1, int_env("BATCH_SIZE", 4))
os.makedirs(output_dir, exist_ok=True)

llm_kwargs = {
    "model": model_path(),
    "trust_remote_code": bool_env("TRUST_REMOTE_CODE", True),
    "dtype": os.getenv("DTYPE", "auto"),
}
tensor_parallel_size = int_env("TENSOR_PARALLEL_SIZE", 1)
if tensor_parallel_size > 1:
    llm_kwargs["tensor_parallel_size"] = tensor_parallel_size
llm = LLM(**llm_kwargs)
sampling = SamplingParams(
    max_tokens=max(1, int_env("MAX_TOKENS", 1024)),
    temperature=max(0.0, float_env("TEMPERATURE", 0.2)),
    top_p=min(1.0, max(0.0, float_env("TOP_P", 0.9))),
)

out_path = os.path.join(output_dir, "llm-results.jsonl")
count = 0
with open(input_source, "r", encoding="utf-8") as source, open(out_path, "w", encoding="utf-8") as target:
    batch_records = []
    batch_prompts = []
    for line in source:
        item, prompt = prompt_from_line(line)
        if not prompt:
            continue
        batch_records.append(item)
        batch_prompts.append(prompt)
        if len(batch_prompts) >= batch_size:
            outputs = llm.generate(batch_prompts, sampling)
            for record, prompt_text, output in zip(batch_records, batch_prompts, outputs):
                choice = output.outputs[0] if output.outputs else None
                target.write(json.dumps({
                    "input": record,
                    "prompt": prompt_text,
                    "text": choice.text if choice else "",
                    "finish_reason": getattr(choice, "finish_reason", "") if choice else "",
                }, ensure_ascii=False) + "\n")
                count += 1
            batch_records = []
            batch_prompts = []
    if batch_prompts:
        outputs = llm.generate(batch_prompts, sampling)
        for record, prompt_text, output in zip(batch_records, batch_prompts, outputs):
            choice = output.outputs[0] if output.outputs else None
            target.write(json.dumps({
                "input": record,
                "prompt": prompt_text,
                "text": choice.text if choice else "",
                "finish_reason": getattr(choice, "finish_reason", "") if choice else "",
            }, ensure_ascii=False) + "\n")
            count += 1
print(f"llm batch complete: {count} rows -> {out_path}")
PY
`)
}

func BGEEmbeddingBatchCommand() string {
	return strings.TrimSpace(`
python -m pip install -i "$PYPI_INDEX_URL" --no-cache-dir sentence-transformers modelscope &&
python - <<'PY'
import json
import os

from sentence_transformers import SentenceTransformer


def model_path():
    model_name = os.getenv("MODEL_NAME", "Xorbits/bge-m3")
    model_dir = os.getenv("MODEL_DIR", "/models")
    os.makedirs(model_dir, exist_ok=True)
    if os.getenv("MODEL_SOURCE", "modelscope").lower() == "modelscope":
        from modelscope import snapshot_download

        return snapshot_download(model_id=model_name, cache_dir=model_dir)
    return model_name


def text_from_line(line):
    line = line.strip()
    if not line:
        return ""
    try:
        item = json.loads(line)
    except json.JSONDecodeError:
        return line
    if isinstance(item, str):
        return item
    return str(item.get("text") or item.get("content") or item.get("query") or "")


input_source = os.environ["INPUT_SOURCE"]
output_dir = os.getenv("OUTPUT_DIR", "/data/output/embeddings")
batch_size = int(float(os.getenv("BATCH_SIZE", "32")))
os.makedirs(output_dir, exist_ok=True)
model = SentenceTransformer(model_path())
out_path = os.path.join(output_dir, "embeddings.jsonl")
count = 0
with open(input_source, "r", encoding="utf-8") as source, open(out_path, "w", encoding="utf-8") as target:
    batch = []
    for line in source:
        text = text_from_line(line)
        if not text:
            continue
        batch.append(text)
        if len(batch) >= batch_size:
            for vector in model.encode(batch, normalize_embeddings=True).tolist():
                target.write(json.dumps({"embedding": vector}, ensure_ascii=False) + "\n")
                count += 1
            batch = []
    if batch:
        for vector in model.encode(batch, normalize_embeddings=True).tolist():
            target.write(json.dumps({"embedding": vector}, ensure_ascii=False) + "\n")
            count += 1
print(f"embedding batch complete: {count} rows -> {out_path}")
PY
`)
}

func BGERerankBatchCommand() string {
	return strings.TrimSpace(`
python -m pip install -i "$PYPI_INDEX_URL" --no-cache-dir sentence-transformers modelscope &&
python - <<'PY'
import json
import os

from sentence_transformers import CrossEncoder


def model_path():
    model_name = os.getenv("MODEL_NAME", "AI-ModelScope/bge-reranker-v2-m3")
    model_dir = os.getenv("MODEL_DIR", "/models")
    os.makedirs(model_dir, exist_ok=True)
    if os.getenv("MODEL_SOURCE", "modelscope").lower() == "modelscope":
        from modelscope import snapshot_download

        return snapshot_download(model_id=model_name, cache_dir=model_dir)
    return model_name


def normalize_documents(value):
    if isinstance(value, list):
        result = []
        for item in value:
            if isinstance(item, str):
                result.append(item)
            elif isinstance(item, dict):
                result.append(str(item.get("text") or item.get("content") or ""))
        return result
    return []


input_source = os.environ["INPUT_SOURCE"]
output_dir = os.getenv("OUTPUT_DIR", "/data/output/rerank")
top_n = int(float(os.getenv("TOP_N", "0")))
os.makedirs(output_dir, exist_ok=True)
model = CrossEncoder(model_path())
out_path = os.path.join(output_dir, "rerank.jsonl")
count = 0
with open(input_source, "r", encoding="utf-8") as source, open(out_path, "w", encoding="utf-8") as target:
    for line in source:
        if not line.strip():
            continue
        item = json.loads(line)
        query = str(item.get("query") or "")
        texts = normalize_documents(item.get("documents"))
        pairs = [(query, text) for text in texts]
        scores = model.predict(pairs).tolist() if pairs else []
        results = [
            {"index": index, "relevance_score": float(score), "document": {"text": texts[index]}}
            for index, score in enumerate(scores)
        ]
        results.sort(key=lambda row: row["relevance_score"], reverse=True)
        if top_n > 0:
            results = results[:top_n]
        target.write(json.dumps({"query": query, "results": results}, ensure_ascii=False) + "\n")
        count += 1
print(f"rerank batch complete: {count} rows -> {out_path}")
PY
`)
}

func PaddleOCRBatchCommand() string {
	return strings.TrimSpace(`
python -m pip install -i "$PYPI_INDEX_URL" --no-cache-dir paddleocr==2.7.3 &&
python - <<'PY'
import json
import os
from pathlib import Path

from paddleocr import PaddleOCR


IMAGE_EXTENSIONS = {".jpg", ".jpeg", ".png", ".bmp", ".tif", ".tiff", ".webp"}


def bool_env(name, default=False):
    value = os.getenv(name)
    if value is None:
        return default
    return value.strip().lower() in ("1", "true", "yes", "on")


def input_paths(input_source):
    source = Path(input_source)
    if source.is_dir():
        for item in sorted(source.rglob("*")):
            if item.is_file() and item.suffix.lower() in IMAGE_EXTENSIONS:
                yield item
        return
    if source.is_file() and source.suffix.lower() == ".jsonl":
        with source.open("r", encoding="utf-8") as handle:
            for line in handle:
                if not line.strip():
                    continue
                payload = json.loads(line)
                raw_path = payload.get("image") or payload.get("path") or payload.get("image_path")
                if raw_path:
                    yield Path(str(raw_path))
        return
    yield source


def normalize_lines(raw):
    if not raw:
        return []
    pages = raw
    if raw and isinstance(raw[0], list) and raw[0] and len(raw[0]) == 2 and isinstance(raw[0][1], tuple):
        pages = [raw]
    lines = []
    for page in pages:
        if not page:
            continue
        for row in page:
            try:
                box = row[0]
                text = str(row[1][0])
                score = float(row[1][1])
            except (IndexError, TypeError, ValueError):
                continue
            lines.append({"text": text, "score": score, "box": box})
    return lines


input_source = os.environ["INPUT_SOURCE"]
output_dir = os.getenv("OUTPUT_DIR", "/data/output/ocr")
language = os.getenv("LANGUAGE", "ch")
use_angle_cls = bool_env("USE_ANGLE_CLS", True)
os.makedirs(output_dir, exist_ok=True)

ocr = PaddleOCR(use_angle_cls=use_angle_cls, lang=language, show_log=False)
out_path = os.path.join(output_dir, "ocr-results.jsonl")
count = 0
with open(out_path, "w", encoding="utf-8") as target:
    for image_path in input_paths(input_source):
        record = {"image": str(image_path)}
        try:
            lines = normalize_lines(ocr.ocr(str(image_path), cls=use_angle_cls))
            record["text"] = "\n".join(line["text"] for line in lines)
            record["lines"] = lines
            count += 1
        except Exception as exc:
            record["error"] = str(exc)
        target.write(json.dumps(record, ensure_ascii=False) + "\n")
print(f"ocr batch complete: {count} files -> {out_path}")
PY
`)
}

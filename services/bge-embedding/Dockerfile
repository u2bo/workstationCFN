FROM m.daocloud.io/docker.io/python:3.11-slim

ENV MODEL_NAME=Xorbits/bge-m3 \
    MODEL_DIR=/models \
    MODEL_SOURCE=modelscope \
    PYPI_INDEX_URL=https://pypi.tuna.tsinghua.edu.cn/simple \
    HOST=0.0.0.0 \
    PORT=8000

WORKDIR /app
RUN pip install -i "$PYPI_INDEX_URL" --no-cache-dir fastapi uvicorn sentence-transformers modelscope
COPY app.py /app/app.py
EXPOSE 8000
CMD ["sh", "-c", "uvicorn app:app --host ${HOST} --port ${PORT}"]

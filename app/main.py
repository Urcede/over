from fastapi import FastAPI
from prometheus_fastapi_instrumentator import Instrumentator
import random
import time

app = FastAPI(title="Demo App", version="1.0.0")

Instrumentator().instrument(app).expose(app)

@app.get("/")
async def root():
    return {"message": "Hello from FastAPI + Prometheus", "status": "ok"}

@app.get("/random")
async def random_number():
    time.sleep(random.uniform(0.1, 0.5))
    return {"number": random.randint(1, 100)}

@app.get("/health")
async def health():
    return {"status": "healthy"}

import random
import time

from fastapi import FastAPI
from pydantic import BaseModel

app = FastAPI(title="DVIP AI Inference Service")

THREAT_LABELS = ["person", "vehicle", "intrusion"]


class FrameRequest(BaseModel):
    camera_id: str
    timestamp: int


class FrameResponse(BaseModel):
    camera_id: str
    threat_detected: bool
    confidence: float
    label: str
    processed_at: int


@app.post("/analyze", response_model=FrameResponse)
def analyze(req: FrameRequest) -> FrameResponse:
    # Simulate ~5ms inference latency
    time.sleep(0.005)

    # ~5% threat detection rate
    threat = random.random() < 0.05
    label = random.choice(THREAT_LABELS) if threat else "clear"
    confidence = round(random.uniform(0.75, 0.99), 3) if threat else 0.0

    return FrameResponse(
        camera_id=req.camera_id,
        threat_detected=threat,
        confidence=confidence,
        label=label,
        processed_at=int(time.time() * 1000),
    )


@app.get("/health")
def health():
    return {"status": "ok"}

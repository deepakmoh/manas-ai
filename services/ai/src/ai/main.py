from fastapi import FastAPI

app = FastAPI(title="Manas AI Service")


@app.get("/health")
def health():
    return {"status": "ok"}
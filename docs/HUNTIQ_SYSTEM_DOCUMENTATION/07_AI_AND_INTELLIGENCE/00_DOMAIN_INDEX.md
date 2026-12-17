# Pillar 07 — AI and Intelligence: Domain Index

**Source:** `backend/internal/ai/`, `backend/ai/script.py`, `backend/ai/policy.json`

## Overview

HUNTIQ's AI subsystem is a purpose-built marketplace intelligence engine. It is not a general-purpose chatbot. Its scope is strictly bounded to Ethiopian marketplace commerce: product search, pricing advice, broker model explanation, and multilingual interaction in English, Amharic (am), Tigrinya (ti), and Afaan Oromo (or).

The engine is architecturally split between a Go orchestrator (`internal/ai/`) and a Python execution engine (`backend/ai/script.py`). The Go layer handles request lifecycle, database queries, and response assembly. The Python layer handles language detection, domain classification, and Gemini API calls.

## Documents in This Pillar

| File | Description |
|------|-------------|
| `01_AI_ARCHITECTURE.md` | End-to-end architecture: Go supervisor + Python engine |
| `02_GEMINI_INTEGRATION/` | Gemini API integration, model config, request/response flow |
| `03_PROMPT_AND_CONTEXT_ENGINEERING/` | Context construction, prompt architecture, versioning |
| `04_AI_GOVERNANCE/` | Safety, privacy, domain restrictions, hallucination prevention |
| `05_INTELLIGENT_CLASSIFICATION.md` | Domain classification and intent routing logic |
| `06_SEMANTIC_MATCHING.md` | Semantic search term extraction |
| `07_RECOMMENDATION_INTELLIGENCE.md` | Trend-based marketplace recommendations |
| `08_MULTILINGUAL_AI.md` | Four-language detection and localized responses |
| `09_AI_MONITORING_AND_EVALUATION.md` | Health check endpoint, latency tracking |
| `10_AI_FAILURE_HANDLING.md` | Fallback strategies and error recovery |

## Implementation Status

| Feature | Status |
|---------|--------|
| Domain classification (Python) | ✅ Implemented |
| Gemini chat via Python subprocess | ✅ Implemented |
| Four-language detection | ✅ Implemented |
| Product search augmentation | ✅ Implemented |
| Trend summary injection | ✅ Implemented |
| Translation endpoint | ✅ Implemented |
| AI health endpoint | ✅ Implemented |
| Automatic model retraining | ❌ Not implemented (policy: `automatic_model_retraining: false`) |
| WebSocket streaming | ❌ Not implemented |

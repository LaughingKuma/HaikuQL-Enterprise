#!/usr/bin/env python3

import re
import time
import grpc
import logging
from typing import List, Dict, Any
from contextlib import asynccontextmanager

from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
import uvicorn

# grpc stubs (generated from proto)
import sys
import os
sys.path.append(os.path.join(os.path.dirname(__file__), '../../proto/generated'))

# placeholder imports - these would be generated from protobuf
# from haikuql.v1 import meter_pb2, meter_pb2_grpc
# from haikuql.v1 import orchestrator_pb2, orchestrator_pb2_grpc

logger = logging.getLogger(__name__)

class HaikuRequest(BaseModel):
    sql: str
    theme: str = None

class HaikuResponse(BaseModel):
    haiku: List[str]
    syllables: List[int]
    theme: str
    processing_time_ms: int

class HaikuGateway:
    def __init__(self):
        # gRPC client connections
        self.meter_channel = grpc.insecure_channel('localhost:50051')
        self.orchestrator_channel = grpc.insecure_channel('localhost:50052')
        
        # client stubs would be initialized here
        # self.meter_client = meter_pb2_grpc.MeterStub(self.meter_channel)
        # self.orchestrator_client = orchestrator_pb2_grpc.OrchestratorStub(self.orchestrator_channel)
        
        # fallback data for MVP
        self.fallback_metaphors = {
            'seas': ['waves count slowly', 'tide pools whisper', 'salt ledgers deep'],
            'stars': ['stars drift counting', 'nebula whispers', 'dark voids ledger'],
            'silos': ['grain stores counting', 'harvest whispers', 'storage ledgers']
        }

    async def transform_sql_to_haiku(self, sql: str, theme: str = None) -> HaikuResponse:
        start_time = time.time()
        
        # step 1: tokenize SQL
        tokens = self.tokenize_sql(sql)
        
        # step 2: get metaphors from orchestrator
        metaphors = await self.get_metaphors(tokens, theme or 'seas')
        
        # step 3: generate haiku lines
        lines = self.generate_haiku_lines(tokens, metaphors)
        
        # step 4: validate syllables via meter service
        syllables = await self.validate_syllables(lines)
        
        # step 5: adjust if needed
        final_lines = self.adjust_syllables(lines, syllables)
        final_syllables = await self.validate_syllables(final_lines)
        
        processing_time = int((time.time() - start_time) * 1000)
        
        return HaikuResponse(
            haiku=final_lines,
            syllables=final_syllables,
            theme=theme or 'seas',
            processing_time_ms=processing_time
        )

    def tokenize_sql(self, sql: str) -> List[str]:
        # enterprise SQL tokenization
        sql = sql.upper().strip()
        tokens = re.findall(r'\b\w+\b', sql)
        return [t.lower() for t in tokens if t.lower() not in ['THE', 'A', 'AN']]

    async def get_metaphors(self, tokens: List[str], theme: str) -> List[str]:
        # would call orchestrator service via gRPC
        # for now, return fallback metaphors
        return self.fallback_metaphors.get(theme, self.fallback_metaphors['seas'])

    def generate_haiku_lines(self, tokens: List[str], metaphors: List[str]) -> List[str]:
        # enterprise haiku generation algorithm
        line1 = f"{tokens[0]} {metaphors[0]}" if tokens else metaphors[0]
        line2 = f"{metaphors[1]} through {tokens[1] if len(tokens) > 1 else 'data'}"
        line3 = f"{metaphors[2]} softly"
        
        return [line1, line2, line3]

    async def validate_syllables(self, lines: List[str]) -> List[int]:
        # would call meter service via gRPC
        # for now, estimate syllables
        syllables = []
        for line in lines:
            words = line.split()
            count = sum(self.estimate_syllables(word) for word in words)
            syllables.append(count)
        return syllables

    def estimate_syllables(self, word: str) -> int:
        # basic syllable estimation for fallback
        word = word.lower()
        vowels = 'aeiouy'
        count = 0
        prev_was_vowel = False
        
        for char in word:
            is_vowel = char in vowels
            if is_vowel and not prev_was_vowel:
                count += 1
            prev_was_vowel = is_vowel
        
        # silent e
        if word.endswith('e') and count > 1:
            count -= 1
        
        return max(1, count)

    def adjust_syllables(self, lines: List[str], syllables: List[int]) -> List[str]:
        # ENTERPRISE CRITICAL: MUST ENFORCE 5-7-5 PATTERN
        target = [5, 7, 5]
        adjusted = []
        
        # One-syllable fillers for precise adjustment
        fillers = ['soft', 'deep', 'slow', 'still', 'bright', 'dark', 'wide', 'thin']
        
        for i, (line, actual, target_count) in enumerate(zip(lines, syllables, target)):
            words = line.split()
            
            if actual == target_count:
                adjusted.append(line)
            elif actual < target_count:
                # Add exact number of one-syllable fillers needed
                diff = target_count - actual
                needed_fillers = fillers[:diff] if diff <= len(fillers) else fillers * ((diff // len(fillers)) + 1)
                adjusted.append(f"{line} {' '.join(needed_fillers[:diff])}")
            else:
                # Remove words until we hit target syllables exactly
                while len(words) > 0:
                    current_syllables = sum(self.estimate_syllables(w) for w in words)
                    if current_syllables <= target_count:
                        # If still short, add fillers
                        if current_syllables < target_count:
                            diff = target_count - current_syllables
                            needed_fillers = fillers[:diff]
                            words.extend(needed_fillers)
                        break
                    words.pop()
                
                # Ensure we have at least one word
                if not words:
                    words = fillers[:target_count]
                    
                adjusted.append(' '.join(words))
        
        return adjusted

# fastapi setup
@asynccontextmanager
async def lifespan(app: FastAPI):
    # startup
    logger.info("starting haikuql enterprise api gateway")
    yield
    # shutdown
    logger.info("shutting down haikuql enterprise")

app = FastAPI(
    title="HaikuQL Enterprise API",
    description="Transform SQL into 5-7-5 haiku poetry via microservices",
    version="1.0.0",
    lifespan=lifespan
)

gateway = HaikuGateway()

@app.post("/v1/haiku", response_model=HaikuResponse)
async def create_haiku(request: HaikuRequest):
    """Transform SQL query into enterprise-grade haiku poetry."""
    if not request.sql.strip():
        raise HTTPException(status_code=400, detail="SQL query cannot be empty")
    
    try:
        result = await gateway.transform_sql_to_haiku(request.sql, request.theme)
        return result
    except Exception as e:
        logger.error(f"haiku generation failed: {e}")
        raise HTTPException(status_code=500, detail="Internal haiku generation error")

@app.get("/health")
async def health_check():
    """Enterprise health check endpoint."""
    return {"status": "operational", "service": "haikuql-api-gateway"}

@app.get("/metrics")
async def metrics():
    """Basic metrics endpoint for enterprise monitoring."""
    return {"metrics": "TODO: implement prometheus metrics"}

if __name__ == "__main__":
    uvicorn.run(
        "main:app",
        host="0.0.0.0",
        port=8000,
        reload=True,
        log_level="info"
    )
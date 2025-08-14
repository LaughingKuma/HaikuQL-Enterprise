**HaikuQL Enterprise — Design Document v1.1 (Final for Implementation)**
========================================================================

**Author:** Amit**Date:** 2025-08-14**Status:** Implementation-Ready**Reviewers:** \[Gemini\], \[Claude\]**Classification:** Internal (Parody Project)

0\. Change Log (v1.1 vs v1.0)
-----------------------------

*   Added **explicit API/gRPC contracts**, **error model**, and **config surfaces**.
    
*   Defined **syllable meter spec**, **lexicon format**, and **feature-flag keys**.
    
*   Added **non-functional SLOs**, **alerting rules**, **test plan**, and **acceptance criteria**.
    
*   Included **Mermaid diagram** and **reference repo layout**.
    
*   Clarified **Phase-1 MVP scope** (3 services only) with stubs for later phases.
    

1\. Overview
------------

HaikuQL Enterprise (HQL-EE) converts SQL into compliant 5-7-5 haikus with enterprise-grade reliability, observability, and multi-tenant isolation. The value is comedic; the architecture is deliberately over-engineered.

2\. Objectives
--------------

### 2.1 Functional

*   Input: arbitrary SQL (ASCII/UTF-8).
    
*   Output: 3 lines (5/7/5 syllables).
    
*   Optional: theme selection (seas|stars|silos) via feature flag.
    

### 2.2 Non-Functional (Phase-1 MVP)

*   **Latency:** p95 ≤ 300 ms for 1-KB SQL on localhost Docker Compose.
    
*   **Correctness:** 100% of responses pass 5/7/5 check from Syllable Meter Svc.
    
*   **Availability:** Degrade gracefully with structured errors; no process panics.
    
*   **Observability:** End-to-end trace per request; Prometheus metrics exposed.
    

3\. Architecture
----------------

### 3.1 High-Level (Phase-1 MVP)

Plain textANTLR4BashCC#CSSCoffeeScriptCMakeDartDjangoDockerEJSErlangGitGoGraphQLGroovyHTMLJavaJavaScriptJSONJSXKotlinLaTeXLessLuaMakefileMarkdownMATLABMarkupObjective-CPerlPHPPowerShell.propertiesProtocol BuffersPythonRRubySass (Sass)Sass (Scss)SchemeSQLShellSwiftSVGTSXTypeScriptWebAssemblyYAMLXML`   flowchart LR    A[Client] -->|HTTP POST /v1/haiku| G(API Gateway)    G --> P{{toy SQL features}}    G --> O[gRPC: Metaphor Orchestrator]    G --> M[gRPC: Syllable Meter Svc]    O -->|feature flags| F[Config/Env]    G --> R[Response (haiku + trace)]    subgraph Observability      Prom(Prometheus):::obs      Tempo(Tempo):::obs      Graf(Grafana):::obs    end    classDef obs fill:#0a0a,stroke:#333,color:#8fd;    M -. /metrics .-> Prom    G -. OTLP .-> Tempo   `

**Phase-1 services (only these are implemented now):**

*   **API Gateway** (FastAPI/Python): HTTP surface, toy SQL feature extraction, line assembly, tracing.
    
*   **Metaphor Orchestrator** (TypeScript/Node): returns theme + token pool using feature flags.
    
*   **Syllable Meter Service** (Go): authoritative syllable counting.
    

**Out of scope for Phase-1:** Kafka bus, OPA, Istio, Query-Parser Svc, Intent ML, Audit Ledger, Haiku Assembler Svc (folded into gateway for now).

4\. Interfaces & Contracts
--------------------------

### 4.1 HTTP API (API Gateway)

**Endpoint:** POST /v1/haiku**Request (JSON):**

Plain textANTLR4BashCC#CSSCoffeeScriptCMakeDartDjangoDockerEJSErlangGitGoGraphQLGroovyHTMLJavaJavaScriptJSONJSXKotlinLaTeXLessLuaMakefileMarkdownMATLABMarkupObjective-CPerlPHPPowerShell.propertiesProtocol BuffersPythonRRubySass (Sass)Sass (Scss)SchemeSQLShellSwiftSVGTSXTypeScriptWebAssemblyYAMLXML`   {    "sql": "string (required)",    "theme": "seas|stars|silos (optional)"  }   `

**Response 200 (JSON):**

Plain textANTLR4BashCC#CSSCoffeeScriptCMakeDartDjangoDockerEJSErlangGitGoGraphQLGroovyHTMLJavaJavaScriptJSONJSXKotlinLaTeXLessLuaMakefileMarkdownMATLABMarkupObjective-CPerlPHPPowerShell.propertiesProtocol BuffersPythonRRubySass (Sass)Sass (Scss)SchemeSQLShellSwiftSVGTSXTypeScriptWebAssemblyYAMLXML`   {    "lines": ["string","string","string"],    "trace_id": "string",    "latency_ms": 123.45  }   `

**Error Model (non-200):**

Plain textANTLR4BashCC#CSSCoffeeScriptCMakeDartDjangoDockerEJSErlangGitGoGraphQLGroovyHTMLJavaJavaScriptJSONJSXKotlinLaTeXLessLuaMakefileMarkdownMATLABMarkupObjective-CPerlPHPPowerShell.propertiesProtocol BuffersPythonRRubySass (Sass)Sass (Scss)SchemeSQLShellSwiftSVGTSXTypeScriptWebAssemblyYAMLXML`   {    "error": {      "code": "string",        // e.g., "SCANSION_FAILED", "INVALID_INPUT"      "message": "human-readable summary",      "details": { "hint": "optional", "trace_id": "string" }    }  }   `

**Error Codes:**

*   INVALID\_INPUT – missing/empty sql; payload >64 KB.
    
*   SCANSION\_FAILED – could not achieve 5/7/5 after max attempts.
    
*   METER\_UNAVAILABLE – gRPC call to meter failed/timeout.
    
*   ORCHESTRATOR\_UNAVAILABLE – ditto for orchestrator.
    
*   INTERNAL – unexpected exceptions.
    

**Time limits:** total request budget 1 s; gRPC sub-budgets 200 ms each, 2 retries w/ jitter.

### 4.2 gRPC — Syllable Meter

Plain textANTLR4BashCC#CSSCoffeeScriptCMakeDartDjangoDockerEJSErlangGitGoGraphQLGroovyHTMLJavaJavaScriptJSONJSXKotlinLaTeXLessLuaMakefileMarkdownMATLABMarkupObjective-CPerlPHPPowerShell.propertiesProtocol BuffersPythonRRubySass (Sass)Sass (Scss)SchemeSQLShellSwiftSVGTSXTypeScriptWebAssemblyYAMLXML`   syntax = "proto3";  package haikuql.v1;  message MeterReq { repeated string words = 1; }  message MeterResp { repeated int32 syllables = 1; }  service Meter {    rpc Count (MeterReq) returns (MeterResp); // length(words) == length(syllables)  }   `

*   **Rules:** ASCII fold to \[a-z\] for counting; exception map applied first; silent-e rule; y counts as vowel.
    
*   **Limits:** max 128 words per request, word length ≤ 64 chars.
    
*   **Metrics:**
    
    *   haiku\_meter\_count\_total (counter)
        
    *   haiku\_meter\_latency\_ms\_bucket (histogram)
        
    *   haiku\_meter\_exceptions\_total{word} (counter)
        

### 4.3 gRPC — Metaphor Orchestrator

Plain textANTLR4BashCC#CSSCoffeeScriptCMakeDartDjangoDockerEJSErlangGitGoGraphQLGroovyHTMLJavaJavaScriptJSONJSXKotlinLaTeXLessLuaMakefileMarkdownMATLABMarkupObjective-CPerlPHPPowerShell.propertiesProtocol BuffersPythonRRubySass (Sass)Sass (Scss)SchemeSQLShellSwiftSVGTSXTypeScriptWebAssemblyYAMLXML`   syntax = "proto3";  package haikuql.v1;  message Intent { string kind = 1; repeated string tables = 2; } // stub for future  message MetaReq { Intent intent = 1; string theme_override = 2; }  message Metaphor { string family = 1; repeated string tokens = 2; } // ≥4 tokens  service Orchestrator {    rpc Choose (MetaReq) returns (Metaphor);  }   `

*   **Feature flags (env):** FLAG\_FAMILY=seas|stars|silos (default seas).
    
*   **Contract:** at least 4 tokens per family; tokens are short noun phrases.
    

5\. Composition Logic (Gateway)
-------------------------------

### 5.1 Tokenization & Fitting

*   **Tokenizer:** r"\[A-Za-z'\]+" (ASCII for MVP).
    
*   **Target meter:** line1=5, line2=7, line3=5 (authoritative via Meter Svc).
    
*   **Strategy:**
    
    1.  Choose 4 metaphor tokens from orchestrator response deterministically (seed with hash(sql)).
        
    2.  **L1**: use token\[0\]; if syllables≠5, extend/shrink with filler words: \["at", "soft", "dawn", "quiet", "small"\].
        
    3.  **L2**: start with token\[1\] + token\[2\]; trim last word until ≤7; pad with "whispers" then "softly" if needed.
        
    4.  **L3**: start with token\[3\]; trim or pad with "hums" → "softly".
        
*   **Retry policy:** up to 5 layouts; on failure return SCANSION\_FAILED.
    

### 5.2 Syllable Exceptions (shared)

Plain textANTLR4BashCC#CSSCoffeeScriptCMakeDartDjangoDockerEJSErlangGitGoGraphQLGroovyHTMLJavaJavaScriptJSONJSXKotlinLaTeXLessLuaMakefileMarkdownMATLABMarkupObjective-CPerlPHPPowerShell.propertiesProtocol BuffersPythonRRubySass (Sass)Sass (Scss)SchemeSQLShellSwiftSVGTSXTypeScriptWebAssemblyYAMLXML`   {    "queue":1, "joined":1, "regex":2, "limit":2, "average":3,    "constellations":4, "galaxies":4, "nebula":3, "lantern":2  }   `

6\. Lexicon & Themes
--------------------

### 6.1 Storage Format (packages/lexicon/\*.json)

Plain textANTLR4BashCC#CSSCoffeeScriptCMakeDartDjangoDockerEJSErlangGitGoGraphQLGroovyHTMLJavaJavaScriptJSONJSXKotlinLaTeXLessLuaMakefileMarkdownMATLABMarkupObjective-CPerlPHPPowerShell.propertiesProtocol BuffersPythonRRubySass (Sass)Sass (Scss)SchemeSQLShellSwiftSVGTSXTypeScriptWebAssemblyYAMLXML`   {    "family":"stars",    "tokens":[      "census of stars",      "quiet constellations",      "nebula ledger",      "small bowls of dark"    ],    "fallbacks":["whispers","softly","hums","at dawn","low light"]  }   `

*   **Validation:** at startup, gateway checks each line’s token syllables with Meter Svc; warn if any token >7.
    
*   **Extensibility:** more families can be added later (rivers, accounting, rice fields).
    

7\. Configuration (Phase-1)
---------------------------

ComponentKeyDefaultNotesAPI GatewayOTEL\_EXPORTER\_OTLP\_ENDPOINThttp://tempo:4318tracesAPI GatewayORCH\_ADDRmetaphor-orchestrator:50052gRPCAPI GatewayMETER\_ADDRsyllable-meter-svc:50051gRPCOrchestratorFLAG\_FAMILYseasfeature familyMeterPORT50051gRPCMeterMETRICS\_PORT9102Prometheus

8\. Observability & Alerts
--------------------------

### 8.1 Metrics to expose

*   **Gateway:**
    
    *   haiku\_requests\_total{code}
        
    *   haiku\_latency\_ms\_bucket
        
    *   haiku\_scansion\_retries\_total
        
*   **Meter Svc:** (see §4.2)
    
*   **Orchestrator:**
    
    *   metaphor\_choose\_total{family}
        
    *   metaphor\_errors\_total
        

### 8.2 Alerts (Prometheus rules)

*   **MeterDown:** up{job="syllable-meter"} == 0 for 1m
    
*   **BadScansionSpike:** rate(haiku\_scansion\_retries\_total\[5m\]) > 5
    
*   **LatencySLOBreached:** histogram\_quantile(0.95,sum(rate(haiku\_latency\_ms\_bucket\[5m\])) by (le)) > 0.3
    

9\. Security
------------

*   Phase-1: in-cluster plaintext gRPC is acceptable (Docker network).
    
*   JWT/RBAC, mTLS, and OPA are explicitly deferred to Phase-2.
    
*   Input size guardrails: SQL ≤ 64 KB; reject binary payloads.
    

10\. Testing Strategy
---------------------

### 10.1 Unit

*   **Meter:** exception map precedence; silent-e edge cases; y as vowel.
    
*   **Orchestrator:** returns ≥4 tokens for each family; env flag respected.
    
*   **Gateway:** tokenizer; fitter converges within 5 retries.
    

### 10.2 Integration

*   Spin with docker-compose up; POST sample SQLs; verify 5/7/5 via _remote_ Meter Svc.
    
*   Chaos: kill Meter container → expect METER\_UNAVAILABLE error model.
    

### 10.3 Golden Samples (examples/\*.json)

*   Provide 10 SQL inputs → expected haiku shape (not exact text), verified by meter counts.
    

11\. Acceptance Criteria (Phase-1 “Done”)
-----------------------------------------

1.  POST /v1/haiku returns 200 with 3 lines; each line’s syllables verified by Meter Svc as 5/7/5.
    
2.  p95 latency ≤ 300 ms on local docker-compose for 100 requests/sec burst of 1-KB SQL.
    
3.  Prometheus shows non-zero metrics for all three services; Tempo receives traces.
    
4.  Error model works for simulated outages of Meter/Orchestrator (graceful 5xx JSON).
    
5.  make demo produces at least one “stars” and one “seas” poem by toggling FLAG\_FAMILY.
    

12\. Reference Repo Layout
--------------------------

Plain textANTLR4BashCC#CSSCoffeeScriptCMakeDartDjangoDockerEJSErlangGitGoGraphQLGroovyHTMLJavaJavaScriptJSONJSXKotlinLaTeXLessLuaMakefileMarkdownMATLABMarkupObjective-CPerlPHPPowerShell.propertiesProtocol BuffersPythonRRubySass (Sass)Sass (Scss)SchemeSQLShellSwiftSVGTSXTypeScriptWebAssemblyYAMLXML`   haikuql-ee/    services/      api-gateway/              # FastAPI + OTLP exporter      metaphor-orchestrator/    # TS gRPC      syllable-meter-svc/       # Go gRPC + /metrics    packages/      lexicon/                   # *.json families      sdk-py/                    # Optional thin client (future)    proto/                       # .proto + generated stubs    ops/      docker-compose.yml      prometheus.yml      tempo.yaml      grafana-dashboards/    examples/      sample_requests.json    .github/workflows/ci.yml    Makefile    README.md   `

**Makefile (targets to implement):**

Plain textANTLR4BashCC#CSSCoffeeScriptCMakeDartDjangoDockerEJSErlangGitGoGraphQLGroovyHTMLJavaJavaScriptJSONJSXKotlinLaTeXLessLuaMakefileMarkdownMATLABMarkupObjective-CPerlPHPPowerShell.propertiesProtocol BuffersPythonRRubySass (Sass)Sass (Scss)SchemeSQLShellSwiftSVGTSXTypeScriptWebAssemblyYAMLXML`   make proto       # generate stubs  make build       # docker build all  make up          # docker compose up -d  make down        # docker compose down  make demo        # curls a few SQLs and prints poems   `

13\. Phase-2/3 Stubs (Not Implemented Now)
------------------------------------------

*   **Query-Parser Svc** (ANTLR), **Intent ML**, **Audit Ledger**, **OPA**, **Kafka bus**.
    
*   **Rust Rewrite** (Phase-3): scansion-core, metaphor-factory, haiku-runtime (workspace); WASM build target.
    

14\. Example End-to-End (Happy Path)
------------------------------------

**Request**

Plain textANTLR4BashCC#CSSCoffeeScriptCMakeDartDjangoDockerEJSErlangGitGoGraphQLGroovyHTMLJavaJavaScriptJSONJSXKotlinLaTeXLessLuaMakefileMarkdownMATLABMarkupObjective-CPerlPHPPowerShell.propertiesProtocol BuffersPythonRRubySass (Sass)Sass (Scss)SchemeSQLShellSwiftSVGTSXTypeScriptWebAssemblyYAMLXML`   POST /v1/haiku  Content-Type: application/json  {"sql":"SELECT COUNT(*) FROM orders WHERE total > 100;"}   `

**Response**

Plain textANTLR4BashCC#CSSCoffeeScriptCMakeDartDjangoDockerEJSErlangGitGoGraphQLGroovyHTMLJavaJavaScriptJSONJSXKotlinLaTeXLessLuaMakefileMarkdownMATLABMarkupObjective-CPerlPHPPowerShell.propertiesProtocol BuffersPythonRRubySass (Sass)Sass (Scss)SchemeSQLShellSwiftSVGTSXTypeScriptWebAssemblyYAMLXML`   {    "lines": [      "census of stars",      "quiet constellations hum",      "small bowls hold the dark"    ],    "trace_id": "7b3f2c4a1d...",    "latency_ms": 18.7  }   `

15\. Open Questions (for Gemini’s quick take)
---------------------------------------------

*   **Kigo policy (later):** should seasonal words be constrained by real calendar/locale, or purely random for satire?
    
*   **ASCII vs. Unicode:** Phase-1 constrains to ASCII tokens; do we want early support for Unicode poem output (e.g., “lantern” → “行灯”) or keep ASCII for consistency?
    
*   **Error messaging tone:** deadpan enterprise wording vs. lightly humorous hints (e.g., "Haiku Unavailable: scansion did not converge").

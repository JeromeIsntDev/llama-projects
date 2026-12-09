# Comprehensive Guide to `llama-server` Flags

`llama-server` is the HTTP server from llama.cpp that serves GGUF models with an
OpenAI-compatible API. Run `llama-server --help` for your exact build's flags.

## 1. Model Selection

| Flag | Description |
|------|-------------|
| `-m, --model FNAME` | Path to the GGUF model file (required) |
| `-hf, --hf-repo USER/REPO` | Download & run a model from Hugging Face |
| `-hf-file FILE` | Specific file within an HF repo |
| `-l, --lora FNAME` | LoRA adapter (can be repeated) |
| `--lora-scaled ID:SCALE` | LoRA with a scaling factor |
| `-mmproj FNAME` | Multimodal projector (vision models) |
| `--control-vector FNAME` | Control Vector for behavior steering |
| `--control-vector-weighted ID:SCALE` | Weighted control vector |
| `-md, --model-draft FNAME` | Draft model for speculative decoding |
| `-ot, --override-tensor` | Override tensor storage (e.g., `"exps=CPU"`) |
| `--defrag-thold N` | KV cache defragmentation threshold |
| `--pooling {none,mean,cls,last,rank}` | Pooling type for embeddings |

## 2. Runtime / Performance

| Flag | Description |
|------|-------------|
| `-ngl, --gpu-layers N` | Layers to offload to GPU (`99` = all, `0` = CPU) |
| `--device <dev>` | Target device (`CUDA0`, `Metal`, `CPU`) |
| `-tg, --tensor-split "0,1,0.5"` | Split work across multiple GPUs |
| `-sm, --split-mode {none,layer,row}` | How to split work across GPUs |
| `-main-gpu N` | GPU index for small tensors / KV cache |
| `--no-mmap` | Don't memory-map the model file |
| `-mlock` | Lock model in RAM (prevent swapping) |
| `--numa distribute\|iso\|numactl` | NUMA memory policy |
| `--numa-stride N` | NUMA allocation stride |
| `-t, --threads N` | CPU threads for generation |
| `-tb, --threads-batch N` | CPU threads for prompt processing |
| `-C, --cpu-mask MASK` | Pin CPU threads to cores (hex mask) |
| `-pb, --cpu-range LO-HI` | CPU core range (alternative to mask) |
| `--priority {0-15}` | Process priority |
| `--no-warmup` | Skip warmup run with a zero cache |
| `--check-tensors {skip,fast,full}` | Tensor integrity check on load |
| `-rg, --restart-expr REGEX` | Regex of slots to restart on next request |

## 3. Memory & KV Cache

| Flag | Description |
|------|-------------|
| `-c, --ctx-size N` | Context size in tokens (`0` = model's max) |
| `-b, --batch-size N` | Logical max batch size for prompt processing |
| `-ub, --ubatch-size N` | Physical micro-batch size |
| `-fa, --flash-attn {on,off,auto}` | Enable FlashAttention (memory/speed win) |
| `--cache-type-k TYPE` | KV cache K type (`f32`, `f16`, `bf16`, `q8_0`, `q4_0`, ...) |
| `--cache-type-v TYPE` | KV cache V type (same options) |
| `--no-kv-offload` | Keep KV cache on CPU |

## 4. Sampling & Generation Defaults

| Flag | Description |
|------|-------------|
| `--seed SEED` | RNG seed (`-1` = random) |
| `--temp N` | Temperature (default 0.8) |
| `--dynatemp-range N` | Dynamic temperature range |
| `--dynatemp-exp N` | Dynamic temperature exponent |
| `--repeat-penalty N` | Repeat penalty (default 1.0) |
| `--penalty-ngram N` | Penalty n-gram size |
| `--penalty-last-n N` | Tokens back the penalty applies |
| `--frequency-penalty N` | Frequency penalty |
| `--presence-penalty N` | Presence penalty |
| `--mirostat {0,1,2}` | Mirostat sampling mode |
| `--mirostat-lr N` | Mirostat learning rate |
| `--mirostat-ent N` | Mirostat target entropy |
| `--top-k N` | Top-k sampling |
| `--top-p N` | Top-p (nucleus) sampling |
| `--top-n-sigma N` | Top-n-sigma sampling |
| `--min-p N` | Min-p sampling |
| `--xtc-probability N` | Exclude Top Chromatic sampling probability |
| `--xtc-threshold N` | XTC threshold |
| `--typical-p N` | Typical-p sampling |
| `--samplers SAMPLERS` | Sampler pipeline (e.g. `dry;top_k;top_p;min_p;temp`) |
| `--cfg-scale N` | Classifier-free guidance scale |
| `--neg-prompt STR` | Negative prompt (for CFG) |
| `--draft N` | Draft tokens to propose |
| `--draft-min N` / `--draft-max N` | Min/max draft tokens |
| `--grammar-file FNAME` | GBNF grammar file for constrained output |
| `--jinja {on,off,auto}` | Use Jinja chat template from the model |
| `--reasoning-format {none,deepseek,deepseek-legacy}` | Reasoning/thinking output format |
| `--reasoning-budget N` | Token budget for reasoning (`-1` = unlimited) |
| `--no-context-shift` | Disable context shifting |
| `--rope-scaling {none,lineal,linear,yarn,longro}` | RoPE scaling method |
| `--rope-freq-base N` | RoPE frequency base |
| `--rope-freq-scale N` | RoPE frequency scale |
| `--yarn-orig-ctx N` | YaRN original context length |

## 5. Server / API Configuration

| Flag | Description |
|------|-------------|
| `--host HOST` | Bind address (default `127.0.0.1`) |
| `--port PORT` | Port (default `8080`) |
| `-a, --aliases NAME` | Model alias exposed via API |
| `--api-key KEY` | Require API key (or `LLAMA_API_KEY` env var) |
| `--api-key-file FNAME` | API keys from file (one per line) |
| `-np, --parallel N` | Number of parallel slots/sequences |
| `--cont-batching {on,off}` | Continuous batching (default on) |
| `--slots` | Print slot info on start |
| `-to, --timeout N` | Request read/write timeout in seconds |
| `--system-prompt-prompt STR` | System prompt wrapper |
| `--system-info-prompt STR` | Inject system info into prompt |
| `--path PATH` | Path to static files (web UI) |
| `--public-path PATH` | Public path prefix (reverse proxies) |
| `--ssl-key-file FNAME` | HTTPS key file |
| `--ssl-cert-file FNAME` | HTTPS cert file |
| `--chat-template JINJA` | Override the built-in Jinja chat template |
| `--chat-template-file FNAME` | Chat template from file |
| `--no-webui` | Disable built-in web UI |
| `--webui-config STR` | Web UI settings |
| `--webui-config-file FNAME` | Web UI settings from file |
| `--embedding {on,off}` | Serve as embedding model |
| `--reranking {on,off}` | Serve as reranker |
| `--log-file FNAME` | Write logs to file |
| `-lv, --verbosity N` | Log verbosity (0–3, or `SILENT`) |
| `--verbose` | Print timing information |
| `--completion-bash` | Print bash completion script |
| `--metrics` | Expose Prometheus metrics at `/metrics` |

## 6. Commonly Used Combinations

**Typical GPU chat server:**

```bash
llama-server -m model.gguf \
  --host 0.0.0.0 --port 8080 \
  -ngl 99 -c 8192 -fa on \
  --temp 0.7 --top-p 0.9 \
  --api-key sk-... \
  -np 4
```

**Embedding server:**

```bash
llama-server -m nomic-embed-text-v1.5.Q8_0.gguf \
  --embedding --pooling mean -ngl 99 --port 8081
```

**Vision model:**

```bash
llama-server -m llava.gguf --mmproj llava-projector.gguf -ngl 99
```

**Speculative decoding:**

```bash
llama-server -m big-model.gguf -md small-draft.gguf --draft-max 16
```

**Constrained JSON output:**

```bash
llama-server -m model.gguf --grammar-file json.gbnf
```

## 7. Key Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Liveness check |
| GET | `/v1/models` | List models |
| POST | `/v1/chat/completions` | OpenAI-compatible chat |
| POST | `/v1/completions` | Raw completions |
| POST | `/v1/embeddings` | Embeddings |
| POST | `/completions` | Completions (add `"stream": true` for SSE) |
| GET | `/props` | Server properties |
| GET | `/metrics` | Prometheus metrics (if enabled) |

## 8. Tips

1. **`-ngl 99`** offloads everything to GPU; lower it if you run out of VRAM.
2. **`-fa on`** + quantized KV cache (`--cache-type-k q8_0 --cache-type-v q8_0`) dramatically reduces memory for long contexts.
3. **`-np N`** splits your context: each parallel slot gets `ctx-size / np` tokens (unless you use unified KV).
4. **`--jinja`** makes the server use the model's own chat template — essential for correct tool calling and reasoning models.
5. Environment variables like `HF_HOME`, `LLAMA_ARG_*`, and `CUDA_VISIBLE_DEVICES` also affect behavior.
6. Always check `llama-server --help` — flags change frequently between llama.cpp releases.

| Short | Long | What it does | Example |
| --- | --- | --- | --- |
| `-m` | `--model` | Load a local GGUF file | `llama-server -m ./models/qwen3-8b-Q4_K_M.gguf` |
| `-hf` | `--hf-repo` | Download and load a model from a Hugging Face repo; add `:quant` to pick a file (default `Q4_K_M`) | `llama-server -hf ggml-org/gemma-3-4b-it-GGUF:Q4_K_M` |
| `-hff` | `--hf-file` | Pick an exact file in the repo (overrides the quant in `-hf`) | `-hf user/repo-GGUF -hff model-Q5_K_M.gguf` |
| `-hft` | `--hf-token` | Hugging Face access token for gated models (defaults to the `HF_TOKEN` env var) | `-hft hf_xxxxxxxx` |
| `-mm` | `--mmproj` | Vision projector file for image models (not needed with `-hf`) | `-m model.gguf -mm mmproj-model-f16.gguf` |
| `-c` | `--ctx-size` | Context length in tokens (0 = use the model's own) | `-c 8192` |
| `-ngl` | `--n-gpu-layers` | Layers to put in VRAM: a number, `auto` or `all` (default `auto`) | `-ngl all` or `-ngl 24` |
| `-fit` | `--fit` | Auto-adjust unset options to fit your GPU memory (`on`/`off`, default `on`) | `-fit off` |
| `-ncmoe` | `--n-cpu-moe` | Keep the MoE expert weights of the first N layers in system RAM | `-ncmoe 20` |
| `-cmoe` | `--cpu-moe` | Keep all MoE expert weights in system RAM | `-cmoe` |
| `-fa` | `--flash-attn` | Flash Attention: `on`, `off` or `auto` (default `auto`) | `-fa on` |
| `-ctk` | `--cache-type-k` | Data type of the K cache (default `f16`); `q8_0` saves VRAM | `-ctk q8_0` |
| `-ctv` | `--cache-type-v` | Data type of the V cache (default `f16`) | `-ctv q8_0` |
| `-dev` | `--device` | Devices to offload to; `none` = CPU only (list them with `--list-devices`) | `-dev CUDA0` |
| `-mg` | `--main-gpu` | Which GPU to use (default 0) | `-mg 1` |
| `-ts` | `--tensor-split` | Share of the model on each GPU | `-ts 3,1` |
| `-sm` | `--split-mode` | How to split across GPUs: `none`, `layer`, `row`, `tensor` (default `layer`) | `-sm none` |
| `-t` | `--threads` | CPU threads for generation (-1 = auto) | `-t 8` |
| `-b` | `--batch-size` | Logical max batch size (default 2048) | `-b 1024` |
| `-ub` | `--ubatch-size` | Physical max batch size (default 512) | `-ub 256` |
| `-np` | `--parallel` | Number of request slots served at once (-1 = auto) | `-np 2` |
| — | `--host` | Address to listen on (default `127.0.0.1`) | `--host 0.0.0.0` |
| — | `--port` | Port to listen on (default `9931`) | `--port 8080` |
| — | `--api-key` | Require an API key from clients | `--api-key mysecret123` |
| `-a` | `--alias` | Model name reported by the API | `-a my-local-model` |
| — | `--temp` | Sampling temperature (default 0.80) | `--temp 0.6` |
| — | `--top-p` | Nucleus sampling threshold (default 0.95) | `--top-p 0.9` |
| — | `--top-k` | Top-k sampling (default 40, 0 = off) | `--top-k 20` |
| — | `--min-p` | Min-p sampling (default 0.05, 0 = off) | `--min-p 0.0` |
| — | `--repeat-penalty` | Penalize repeated text (default 1.00 = off) | `--repeat-penalty 1.1` |
| `-n` | `--n-predict` | Max tokens per reply (-1 = no limit) | `-n 1024` |
| — | `--jinja` / `--no-jinja` | Use the model's Jinja chat template (on by default) | `--no-jinja` |
| — | `--chat-template` | Override the chat template | `--chat-template chatml` |
| — | `--reasoning-budget` | Thinking-token budget: -1 = unlimited, 0 = no thinking | `--reasoning-budget 0` |
| — | `--webui` / `--no-webui` | Turn the built-in chat web page on or off (on by default) | `--no-webui` |
| — | `--metrics` | Turn on the Prometheus metrics endpoint | `--metrics` |

**Full laptop example:** `llama-server -hf ggml-org/gemma-3-4b-it-GGUF:Q4_K_M -c 8192 -fa on -ctk q8_0 -ctv q8_0 --port 8080`

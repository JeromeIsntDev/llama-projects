# Common llama.cpp Flags

A quick reference for the flags used with `llama serve`.
Checked against llama.cpp build 13219 (`llama serve --help`).

> **New to flags?** Read [Section 9](how-to-setup-llama.md#9-configuration-the-quickstart-file)
> and [Section 10](how-to-setup-llama.md#10-tuning-for-weaker-computers) of the setup guide first.
> For every flag, run `llama serve --help` or see the
> [official server docs](https://github.com/ggml-org/llama.cpp/blob/master/tools/server/README.md).

> **Using `models.ini`?** Write each flag without the dashes: `--ctx-size 8192` becomes
> `ctx-size = 8192` (or `c = 8192`). See
> [Section 13](how-to-setup-llama.md#13-optional-model-presets-modelsini) of the setup guide.

## Models

| Short | Long | What it does | Example |
| --- | --- | --- | --- |
| `-m` | `--model` | Load a local GGUF file | `llama serve -m C:\models\model-Q4_K_M.gguf` |
| `-hf` | `--hf-repo` | Download and load a model from a Hugging Face repo; add `:quant` to pick a file (default `Q4_K_M`) | `llama serve -hf ggml-org/gemma-3-4b-it-qat-GGUF:Q4_K_M` |
| `-hff` | `--hf-file` | Pick an exact file in the repo (overrides the quant in `-hf`) | `-hf user/repo-GGUF -hff model-Q5_K_M.gguf` |
| `-hft` | `--hf-token` | Hugging Face access token for gated models (defaults to the `HF_TOKEN` env var) | `-hft hf_xxxxxxxx` |
| `-mm` | `--mmproj` | Vision projector file for image models (not needed with `-hf`) | `-m model.gguf -mm mmproj-model-f16.gguf` |
| `-cl` | `--cache-list` | List downloaded models, then exit | `llama serve -cl` |
| — | `--offline` | Use only downloaded models; no network access | `--offline` |
| `-a` | `--alias` | Model name reported by the API | `-a my-local-model` |

## Memory and speed

| Short | Long | What it does | Example |
| --- | --- | --- | --- |
| `-c` | `--ctx-size` | Context length in tokens (default `0` = use the model's own) | `-c 8192` |
| `-ngl` | `--n-gpu-layers` | Layers to put in VRAM: a number, `auto` or `all` (default `auto`) | `-ngl all` or `-ngl 24` |
| `-fit` | `--fit` | Auto-adjust options you did not set so the model fits in memory (`on`/`off`, default `on`) | `-fit off` |
| `-ncmoe` | `--n-cpu-moe` | Keep the MoE expert weights of the first N layers in system RAM | `-ncmoe 20` |
| `-cmoe` | `--cpu-moe` | Keep all MoE expert weights in system RAM | `-cmoe` |
| `-fa` | `--flash-attn` | Flash Attention: `on`, `off` or `auto` (default `auto`) | `-fa on` |
| `-ctk` | `--cache-type-k` | Data type of the K cache (default `f16`); `q8_0` or `q4_0` save memory | `-ctk q8_0` |
| `-ctv` | `--cache-type-v` | Data type of the V cache (default `f16`) | `-ctv q8_0` |
| `-t` | `--threads` | CPU threads for generation (default `-1` = auto) | `-t 8` |
| `-b` | `--batch-size` | Logical max batch size (default `2048`) | `-b 1024` |
| `-ub` | `--ubatch-size` | Physical max batch size (default `512`) | `-ub 256` |
| `-np` | `--parallel` | Number of chats served at once (default `-1` = auto) | `-np 1` |
| — | `--models-preset` | Load per-model settings from a `models.ini` file | `--models-preset models.ini` |
| — | `--models-max` | Most models loaded at once (default `4`, `0` = no limit) | `--models-max 1` |
| — | `--sleep-idle-seconds` | Unload the model after this many idle seconds (default `-1` = never) | `--sleep-idle-seconds 600` |

> **Setting a flag turns `--fit` off for that flag.** For example, `-ngl 99` is used
> exactly as written, even if it does not fit. Leave a flag out to let `--fit` choose.

## GPUs

| Short | Long | What it does | Example |
| --- | --- | --- | --- |
| `-dev` | `--device` | Devices to offload to; `none` = CPU only (list them with `--list-devices`) | `-dev CUDA0` |
| `-mg` | `--main-gpu` | Which GPU to use (default `0`) | `-mg 1` |
| `-ts` | `--tensor-split` | Share of the model on each GPU | `-ts 3,1` |
| `-sm` | `--split-mode` | How to split across GPUs: `none`, `layer`, `row`, `tensor` (default `layer`) | `-sm none` |

## Server

| Short | Long | What it does | Example |
| --- | --- | --- | --- |
| — | `--host` | Address to listen on (default `127.0.0.1`) | `--host 0.0.0.0` |
| — | `--port` | Port to listen on (default `9931`) | `--port 8080` |
| — | `--api-key` | Require an API key from clients | `--api-key mysecret123` |
| — | `--webui` / `--no-webui` | Turn the built-in chat page on or off (on by default) | `--no-webui` |
| — | `--metrics` | Turn on the Prometheus metrics endpoint | `--metrics` |

> **`--host 0.0.0.0` lets other devices on your network connect.**
> Only use it with `--api-key`, and only on a network you trust.

## Replies (sampling)

| Short | Long | What it does | Example |
| --- | --- | --- | --- |
| — | `--temp` | Sampling temperature (default `0.80`) | `--temp 0.6` |
| — | `--top-p` | Nucleus sampling threshold (default `0.95`, `1.0` = off) | `--top-p 0.9` |
| — | `--top-k` | Top-k sampling (default `40`, `0` = off) | `--top-k 20` |
| — | `--min-p` | Min-p sampling (default `0.05`, `0` = off) | `--min-p 0.0` |
| — | `--repeat-penalty` | Penalize repeated text (default `1.00` = off) | `--repeat-penalty 1.1` |
| `-n` | `--n-predict` | Max tokens per reply (default `-1` = no limit) | `-n 1024` |
| — | `--jinja` / `--no-jinja` | Use the model's Jinja chat template (on by default) | `--no-jinja` |
| — | `--chat-template` | Override the chat template | `--chat-template chatml` |
| `-rea` | `--reasoning` | "Thinking" for models that support it: `on`, `off` or `auto` (default `auto`) | `-rea off` |
| — | `--reasoning-budget` | Thinking-token budget: `-1` = unlimited (default), `0` = stop thinking at once | `--reasoning-budget 512` |

> Programs like aider can send their own sampling settings (such as temperature).
> Those replace the values set here for that request.

**Full laptop example:**
```powershell
llama serve -hf ggml-org/gemma-3-4b-it-qat-GGUF:Q4_K_M -c 8192 -fa on -ctk q8_0 -ctv q8_0 --host 127.0.0.1 --port 9931
```

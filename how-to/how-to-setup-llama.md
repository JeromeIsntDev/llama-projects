# Setting up llama.cpp

A step-by-step guide to running AI models on your own Windows PC.

## Contents
1. [About This Guide](#1-about-this-guide)
2. [Words to Know](#2-words-to-know)
3. [Prerequisites](#3-prerequisites)
4. [Before You Start](#4-before-you-start)
5. [Installation](#5-installation)
6. [Choosing a Model](#6-choosing-a-model)
7. [Downloading a Model](#7-downloading-a-model)
8. [First Run](#8-first-run)
9. [Configuration: The Quickstart File](#9-configuration-the-quickstart-file)
10. [Tuning for Weaker Computers](#10-tuning-for-weaker-computers)
11. [Benchmarking](#11-benchmarking)
12. [Saving Computer Resources](#12-saving-computer-resources)
13. [Optional: Model Presets (models.ini)](#13-optional-model-presets-modelsini)
14. [Managing Models](#14-managing-models)
15. [Updating llama.cpp](#15-updating-llamacpp)
16. [Uninstalling llama.cpp](#16-uninstalling-llamacpp)
17. [Troubleshooting](#17-troubleshooting)
18. [Additional Resources](#18-additional-resources)

---

## 1. About This Guide
- This is an informal guide for **first-time setup** only.
- It is not in-depth.
- It does not cover problems beyond the first setup.
- Follow the sections **in order**.

---

## 2. Words to Know

| Word | Meaning |
|---|---|
| **llama.cpp** | The program that runs AI models on your PC. |
| **Model** | The AI "brain". A large file that llama.cpp loads. |
| **GGUF** | The model file type llama.cpp uses. Files end in `.gguf`. |
| **Parameters (B)** | Model size. `8B` = 8 billion. Bigger = smarter, but slower. |
| **Quantization (Q)** | A shrunk copy of a model. Smaller file, a bit less quality. |
| **RAM** | Your computer's normal memory. |
| **VRAM** | Your graphics card's (GPU's) own memory. Much faster than RAM. |
| **Token** | A piece of a word. Speed is measured in tokens per second. |
| **Context** | How much of the chat the model can "remember" at once. |
| **Flag** | An option added to a command, like `--port 9931`. |
| **Terminal** | A text window for typing commands. This guide uses PowerShell. |

---

## 3. Prerequisites
- A Windows 11 computer (64-bit).
- An internet connection.
- Free disk space: about **1 GB** for llama.cpp, plus **2 to 25 GB** per model.
- At least **8 GB of RAM**. 16 GB or more is much better.
- A graphics card (GPU) is **highly recommended**, but **not required**.

> You do **not** need Python, pip, CMake, Visual Studio or Git for llama.cpp.
> (The [aider guide](how-to-setup-aider.md) installs Python and Git, if you want it later.)

---

## 4. Before You Start

### Step 4.1: Find out what hardware you have
You need this to pick a model in [Section 6](#6-choosing-a-model).

1. Press `Ctrl` + `Shift` + `Esc`. This opens **Task Manager**.
2. Click the **Performance** tab.
   It is the second icon on the left. It looks like a heart-rate graph.
3. Click each item below and write down the values:

| Click on | Write down | Example |
|---|---|---|
| **CPU** | The number next to **Cores** | `8` |
| **Memory** | The total size, top right | `16.0 GB` |
| **GPU 0** / **GPU 1** | The name, top right | `NVIDIA GeForce RTX 3060` |
| **GPU 0** / **GPU 1** | **Dedicated GPU memory** (this is your VRAM) | `12.0 GB` |

> **Built-in graphics count as "No GPU".**
> Examples: "Intel(R) UHD Graphics" or "AMD Radeon(TM) Graphics" with very little
> dedicated memory.

### Step 4.2: Turn on file extensions
Windows hides the end of file names (like `.txt` or `.bat`).
You need to see them to make a `.bat` file in
[Section 9](#9-configuration-the-quickstart-file).

1. Open any folder.
2. Click **View** at the top.
3. Click **Show**.
4. Tick **File name extensions**.

### Step 4.3: Open PowerShell
You will use PowerShell for most steps.

1. Press the `Windows` key.
2. Type `PowerShell`.
3. Click **Windows PowerShell**.

> **To paste into PowerShell:** right-click inside the window, or press `Ctrl` + `V`.

---

## 5. Installation

### Step 5.1: Install llama.cpp
1. Open PowerShell.
2. Paste this command and press `Enter`:
   ```powershell
   irm https://llama.app/install.ps1 | iex
   ```
3. Wait for it to finish.
4. **Close PowerShell and open a new one.** The new window can now find `llama`.

> **What this command does:**
> - `irm` (Invoke-RestMethod) downloads the official install script.
> - `| iex` (Invoke-Expression) runs that script.
> - The script installs the `llama` command for your user.

> **Other ways to install** (not needed if the command above worked):
> - `winget install llama.cpp`
> - Download a zip from the
>   [releases page](https://github.com/ggml-org/llama.cpp/releases).

### Step 5.2: Check that it worked
1. In the **new** PowerShell window, paste this and press `Enter`:
   ```powershell
   llama --version
   ```
2. You should see something like this:
   ```
   version: 1.1.1-dev (build 13219, commit e3473aa5c)
   built with Clang 20.1.8 for Windows x86_64
   ```
3. If you see an error instead, see [Troubleshooting](#17-troubleshooting).

> **The `llama` command has several parts.** The main ones are:
>
> | Command | What it does |
> |---|---|
> | `llama serve` | Starts a chat website and API on your PC. |
> | `llama cli` | Chat inside the terminal. |
> | `llama download` | Downloads a model. |
> | `llama bench` | Measures how fast a model runs. |
> | `llama update` | Updates llama.cpp. |
>
> Type `llama help all` to see every command.

---

## 6. Choosing a Model
A model is the AI "brain". llama.cpp is the program that runs it.
llama.cpp only uses **`.gguf`** model files.

### Step 6.1: Pick a model size for your computer
Use the values you wrote down in [Step 4.1](#step-41-find-out-what-hardware-you-have).

| RAM | VRAM (GPU) | Model size to look for | File size |
|---|---|---|---|
| 8 GB | None | 1B to 4B | Under 3 GB |
| 16 GB | None, or 4 GB | Up to 8B, or a small MoE | Under 8 GB |
| 16 GB | 8 GB | Up to 14B, or MoE like `gpt-oss-20b` | Under 13 GB |
| 32 GB | 12 GB or more | MoE like `35B-A3B` | Under 25 GB |

> **Rule of thumb:** the model file should be smaller than your RAM + VRAM,
> with a few GB to spare.

### Step 6.2: Understand MoE models
- **MoE** means "Mixture of Experts".
- A normal model uses **all** of its parameters for every token.
- A MoE model uses only a **small part** per token.
- Result: a big MoE model can run fast on a normal PC.

You can spot MoE models by their name:
```
Qwen4-35B-A3B-GGUF
      35B  = 35 billion parameters in total
      A3B  = 3 billion "Active" parameters used per token
```

### Step 6.3: Find a model on Hugging Face
1. Go to the [Hugging Face Model Hub](https://huggingface.co/models).
2. On the left, under **Apps**, select **llama.cpp**.
   This hides models llama.cpp cannot run.
3. Pick a model from a trusted uploader, such as **unsloth** or **bartowski**.
4. Prefer models with **`-it`**, **`-instruct`** or **`-chat`** in the name.
   These are trained to follow instructions and chat, so they ramble less.

> You can give Hugging Face your hardware details to see which models fit.
> This needs a free Hugging Face account.

### Step 6.4: Recommended models

| Model | Good for | Needs about |
|---|---|---|
| [unsloth/gpt-oss-20b-GGUF](https://huggingface.co/unsloth/gpt-oss-20b-GGUF) | General chat | 16 GB RAM + 8 GB VRAM |
| [unsloth/gemma-4-26B-A4B-it-qat-GGUF](https://huggingface.co/unsloth/gemma-4-26B-A4B-it-qat-GGUF) | General chat | 32 GB RAM + 12 GB VRAM |
| [unsloth/Qwen4-35B-A3B-GGUF](https://huggingface.co/unsloth/Qwen4-35B-A3B-GGUF) | Coding | 32 GB RAM + 12 GB VRAM |

### Step 6.5: Pick a quantization
Most model pages offer several versions, like `Q8_0`, `Q4_K_M` or `Q3_K_S`.
They are the same model, shrunk by different amounts.

| Quantization | Quality | File size | Speed |
|---|---|---|---|
| `Q8_0`, `Q6_K` | Best | Biggest | Slowest |
| **`Q4_K_M`** (or Unsloth's `UD-Q4_K_XL`) | **Good. Start here.** | Medium | Medium |
| `Q3_K_M`, `Q2_K` | Lower | Smallest | Fastest |

> If you do not pick a quantization, llama.cpp picks `Q4_K_M` for you.

---

## 7. Downloading a Model

### Step 7.1: Get the model name
1. Open the model's page on Hugging Face.
2. Click **Use this model** (top right).
3. Click **llama.cpp**.
4. Find the command it shows. It looks like this:
   ```powershell
   llama serve -hf unsloth/gpt-oss-20b-GGUF:Q4_K_M
   ```
5. The part after `-hf` is the model name: `unsloth/gpt-oss-20b-GGUF:Q4_K_M`.

### Step 7.2: Download it
1. In PowerShell, type `llama download -hf` followed by the model name.
   Example:
   ```powershell
   llama download -hf unsloth/gpt-oss-20b-GGUF:Q4_K_M
   ```
2. Press `Enter`.
3. Wait. Large models can take a long time.

> **What this command does:**
> - `llama download` saves a model to your PC without starting it.
> - `-hf` means "get this model from Hugging Face".
> - `unsloth/gpt-oss-20b-GGUF` is the uploader and the model.
> - `:Q4_K_M` is the quantization (see [Step 6.5](#step-65-pick-a-quantization)).

> Models are saved to `C:\Users\<YOURUSER>\.cache\huggingface\hub`.
> See [Section 14](#14-managing-models) to list or remove them.

---

## 8. First Run

### Step 8.1: Start the server
1. Paste this into PowerShell and press `Enter`:
   ```powershell
   llama serve --host 127.0.0.1 --port 9931
   ```
2. Lots of text will scroll past. Wait until you see lines like these:
   ```
   srv    operator():   [     cache] {YOURMODEL}
   srv  server_on_li: listening on http://127.0.0.1:9931
   ```

> **`--host 127.0.0.1`** sets which address llama.cpp listens on.
> `127.0.0.1` means "this computer only". Other devices cannot connect.
> This is the default. It is written out so everyone's setup matches.

> **`--port 9931`** sets the network port for the chat website.
> `9931` is the default. It is written out so everyone's setup matches.

> **No model is named in this command.** llama.cpp finds every model you
> downloaded. You pick one in the browser.

### Step 8.2: Chat with the model
1. Open any web browser.
2. Go to **http://127.0.0.1:9931**. The llama.cpp chat page appears.
3. Click the model dropdown in the chat box.
4. Select your model. It starts loading.
   Your PC's fans may speed up. This is normal.
5. When it has loaded, send a message like `Hello!`.

### Step 8.3: Check that it worked
1. Go back to PowerShell.
2. You should see a line like this:
   ```
   slot print_timing: id  0 | task 0 | prompt processing, n_tokens = 313, ...
   ```
3. If you see it, llama.cpp is working.

> llama.cpp is not tuned yet. Replies may be slow.
> Your PC may also feel slow while the model runs.
> [Section 9](#9-configuration-the-quickstart-file) fixes this.

### Step 8.4: Stop the server
1. Click on the PowerShell window.
2. Press `Ctrl` + `C`. This stops the current reply.
3. Press `Ctrl` + `C` again. This closes llama.cpp.

---

## 9. Configuration: The Quickstart File
Typing the command every time is tedious.
A `.bat` file is a small text file. Windows runs the commands inside when you
double-click it.

### Step 9.1: Create the file
1. Open a folder that is easy to find, like `Documents`.
2. Right-click on an empty space → **New** → **Text Document**.
3. Rename it to `start-llama.bat`. Replace the `.txt` part completely.
4. Press `Enter`.
5. Windows warns you about changing the extension. Click **Yes**.

> Can't see `.txt` at the end of the name?
> Go back to [Step 4.2](#step-42-turn-on-file-extensions).

### Step 9.2: Pick a template

| Your computer | Use |
|---|---|
| GPU with 8 GB VRAM or more | [Template A](#template-a-computer-with-a-decent-gpu) |
| Small GPU, or no GPU | [Template B](#template-b-weaker-computer) |

### Step 9.3: Paste the template
1. Right-click `start-llama.bat` → **Edit in Notepad**.
2. Paste in **one** template from below.
3. Change `-t 4` to the number of **Cores** from
   [Step 4.1](#step-41-find-out-what-hardware-you-have).
4. Press `Ctrl` + `S` to save.
5. Close Notepad.

#### Template A: Computer with a decent GPU
```bat
@echo off
title llama.cpp
cd /d "%~dp0"

llama serve ^
    -ngl 99 ^
    -ncmoe 28 ^
    -ctk q4_0 ^
    -ctv q4_0 ^
    --ctx-size 65536 ^
    --temp 0.5 ^
    --repeat-penalty 1.0 ^
    -t 4 ^
    --host 127.0.0.1 --port 9931

pause
```

> **What these flags do:**
> - `-ngl 99` puts up to 99 layers of the model on the GPU. In practice: all of it.
> - `-ncmoe 28` keeps the "expert" part of the first 28 layers in RAM.
>   This only matters for MoE models. It stops the GPU from running out of memory.
>   The right number depends on your model and GPU. See
>   [Section 11](#11-benchmarking) to test it.
> - `-ctk q4_0` and `-ctv q4_0` shrink the chat memory (the "KV cache").
> - `--ctx-size 65536` lets the model remember about 65,000 tokens of chat.
> - `--temp 0.5` makes replies more focused. Higher = more random.
> - `--repeat-penalty 1.0` turns the repeat penalty off.
> - `-t 4` uses 4 CPU cores.

#### Template B: Weaker computer
```bat
@echo off
title llama.cpp
cd /d "%~dp0"

llama serve ^
    --ctx-size 8192 ^
    -ctk q4_0 ^
    -ctv q4_0 ^
    --flash-attn on ^
    --parallel 1 ^
    --batch-size 512 ^
    --ubatch-size 256 ^
    -t 4 ^
    --host 127.0.0.1 --port 9931

pause
```

> **What these flags do:**
> - `--ctx-size 8192` keeps a short chat memory. This saves a lot of RAM.
> - `--flash-attn on` uses a faster, lighter way to process text.
> - `--parallel 1` allows only one chat at a time. This saves memory.
> - `--batch-size 512` and `--ubatch-size 256` read your message in smaller chunks.
>   This uses less memory.
>
> See [Section 10](#10-tuning-for-weaker-computers) for every flag in detail.

### Step 9.4: What the extra lines mean

| Line | What it does |
|---|---|
| `@echo off` | Hides clutter so the window is easier to read. |
| `title llama.cpp` | Names the window, so you can find it on the taskbar. |
| `cd /d "%~dp0"` | Makes the file work when started from a desktop shortcut. |
| `pause` | Keeps the window open if something goes wrong, so you can read the error. |

### Step 9.5: Rules for editing a .bat file
- Every line of the command **except the last** ends with a space and a `^`.
- Nothing may come after the `^`. **Not even a space.**
  A stray space after `^` breaks the file.
- The last line (`--host 127.0.0.1 --port 9931`) has **no** `^`.
- Lines starting with `rem` are notes. Windows ignores them.
  Do not put them between the `^` lines.

> **`^` means "this command continues on the next line".**
> It lets you put one long command on many short lines.

### Step 9.6: Use it
1. Double-click `start-llama.bat`.
2. Wait for `listening on` to appear.
3. Open **http://127.0.0.1:9931** in your browser.

**Optional: make a desktop shortcut**
1. Right-click `start-llama.bat`.
2. Click **Show more options**.
3. Click **Send to** → **Desktop (create shortcut)**.

> **You can change these templates.** Many Hugging Face model pages list
> recommended settings (like `--temp`). Copy those into your `.bat` file.
> A short list of common flags is in [llama_flags.md](llama_flags.md).
> The full list is in the [official server docs][server-docs].

[server-docs]: https://github.com/ggml-org/llama.cpp/blob/master/tools/server/README.md

---

## 10. Tuning for Weaker Computers
Use this section if:
- replies are very slow,
- your computer freezes, or
- llama.cpp closes with an "out of memory" error.

### Step 10.1: Change one flag at a time
1. Start from [Template B](#template-b-weaker-computer).
2. Change **one** flag from the table below.
3. Save the `.bat` file.
4. Double-click it to test.
5. Repeat until it runs well.

### Step 10.2: The flags that matter most

| Flag (short) | What it controls | Try on a weak computer |
|---|---|---|
| `--ctx-size` (`-c`) | Chat memory length | `4096` or `8192` |
| `--n-gpu-layers` (`-ngl`) | How much of the model goes on the GPU | `99`, `20`, or `0` |
| `--n-cpu-moe` (`-ncmoe`) | MoE parts kept in RAM | Raise it on GPU errors |
| `--cache-type-k` (`-ctk`) | Chat memory size (K part) | `q8_0` or `q4_0` |
| `--cache-type-v` (`-ctv`) | Chat memory size (V part) | `q8_0` or `q4_0` |
| `--flash-attn` (`-fa`) | Faster, lighter processing | `on` |
| `--threads` (`-t`) | CPU cores used | Your **Cores**, minus 1 or 2 |
| `--parallel` (`-np`) | Chats at the same time | `1` |
| `--batch-size` (`-b`) | Text read at once (logical) | `512` |
| `--ubatch-size` (`-ub`) | Text read at once (physical) | `256` |
| `--reasoning` (`-rea`) | Turns "thinking" on or off | `off` |
| `--reasoning-budget` | How long "thinking" models think | `512` |
| `--fit` | Auto-fits the model in memory | `on` (already the default) |

> **`--ctx-size`** is usually the biggest memory saver.
> A bigger context uses **a lot** more memory.

> **`--n-gpu-layers`**: use `99` if the model fits on your GPU.
> Lower it (e.g. `20`) if the GPU runs out of memory.
> Use `0` if you have no GPU.

> **`--n-cpu-moe`** is for MoE models only.
> Raise it if your GPU runs out of memory. Lower it if you have VRAM to spare.
> `--cpu-moe` keeps **all** expert parts in RAM.

> **`-ctk` / `-ctv`**: `q8_0` has almost no quality loss.
> `q4_0` saves more memory but can lower quality.

> **`--flash-attn`** defaults to `auto`. Set it to `off` if you see errors.

> **`--threads`**: if your PC becomes unusable while the model runs, lower it.

> **No GPU and only 8 GB of RAM?**
> 1. Use Template B.
> 2. Add `-ngl 0 ^` on its own line.
> 3. Change `--ctx-size` to `4096`.
> 4. Use a small 1B to 4B model.

**No flag helps as much as a smaller model or a smaller quantization.**
For example, use `Q3_K_M` instead of `Q4_K_M`.

---

## 11. Benchmarking
A benchmark measures how fast a model runs on your PC.
Use it to compare models or settings with real numbers, instead of guessing.

### Step 11.1: Run your first benchmark
1. Close llama.cpp if it is running. A running model slows the test down.
2. Paste this into PowerShell (use your own model name):
   ```powershell
   llama bench -hf unsloth/gpt-oss-20b-GGUF:Q4_K_M
   ```
3. Wait. It runs each test 5 times. This can take a few minutes.

> **What this command does:**
> - `llama bench` loads the model and times it.
> - `-hf` picks the model, just like in [Step 7.2](#step-72-download-it).
>   If the model is already downloaded, it is not downloaded again.

### Step 11.2: Read the results
You get a table like this:
```
| model                  |     size | params | backend | ngl |  test |            t/s |
| qwen2 7B Q4_K - Medium | 4.36 GiB | 7.62 B | CUDA    |  -1 | pp512 | 7340.20 ± 23.45 |
| qwen2 7B Q4_K - Medium | 4.36 GiB | 7.62 B | CUDA    |  -1 | tg128 |  120.60 ± 0.59 |
```

| Column | Meaning |
|---|---|
| `backend` | What does the work. `CUDA` = NVIDIA GPU. `CPU` = no GPU. |
| `ngl` | GPU layers used. `-1` = as many as possible. |
| `pp512` | **Prompt processing.** How fast it **reads** a 512-token message. |
| `tg128` | **Text generation.** How fast it **writes** 128 tokens of reply. |
| `t/s` | Tokens per second. **Higher is better.** |
| `±` | How much the speed changed between runs. Smaller is steadier. |

> **`tg` is the number you feel most.** It is how fast the reply appears.

| `tg` speed (t/s) | How it feels |
|---|---|
| Under 5 | Slow. Slower than you can read. |
| 5 to 15 | Usable. About reading speed. |
| 15 to 40 | Comfortable. |
| Over 40 | Fast. |

### Step 11.3: Compare settings
Give a flag several values, separated by commas.
`llama bench` tests each value and shows them side by side.

**Example: GPU vs no GPU**
```powershell
llama bench -hf unsloth/gpt-oss-20b-GGUF:Q4_K_M -ngl 0,99
```

**Example: find a good `-ncmoe` value for a MoE model**
```powershell
llama bench -hf unsloth/gpt-oss-20b-GGUF:Q4_K_M -ngl 99 -ncmoe 0,10,20,30
```

**Example: flash attention on vs off**
```powershell
llama bench -hf unsloth/gpt-oss-20b-GGUF:Q4_K_M -fa on,off
```

> **Useful `llama bench` flags:**
>
> | Flag | What it does | Default |
> |---|---|---|
> | `-p` | Length of the test message (tokens) | `512` |
> | `-n` | Length of the test reply (tokens) | `128` |
> | `-ngl` | GPU layers | `-1` (max) |
> | `-ncmoe` | MoE layers kept in RAM | `0` |
> | `-t` | CPU threads | All cores |
> | `-fa` | Flash attention | `auto` |
> | `-r` | How many times to repeat each test | `5` |
>
> If a test crashes with "out of memory", that setting is too big for your PC.

### Step 11.4: Use the results
1. Find the row with the highest `tg` speed.
2. Copy its settings (like `-ngl` and `-ncmoe`) into your `start-llama.bat`.
3. Save and restart llama.cpp.

---

## 12. Saving Computer Resources
A loaded model uses a lot of RAM and VRAM, **even when you are not chatting**.
These steps free that memory for other programs.

### Step 12.1: Close llama.cpp to unload everything
- Close the llama.cpp window. Or click it and press `Ctrl` + `C`.
- Closing the **browser tab** does **not** unload the model.
- To check: open **Task Manager** → **Performance** → **Memory** / **GPU**.
  Memory use should drop after llama.cpp closes.
- Never run two llama.cpp windows at once.
  The second one fails, because the port is already in use.

### Step 12.2: Keep only one model loaded at a time
By default, llama.cpp can keep **up to 4 models** loaded.
Picking a new model in the browser does not unload the old one.

1. Open `start-llama.bat` in Notepad.
2. Add this line above the `--host` line:
   ```bat
       --models-max 1 ^
   ```
3. Save.

> **`--models-max 1`** allows only one model in memory.
> Picking a new model unloads the old one first.

### Step 12.3: Unload automatically when idle
1. Open `start-llama.bat` in Notepad.
2. Add this line above the `--host` line:
   ```bat
       --sleep-idle-seconds 600 ^
   ```
3. Save.

> **`--sleep-idle-seconds 600`** unloads the model after 600 seconds
> (10 minutes) without use. It reloads when you send your next message.
> That first reply is slower while it loads.

### Step 12.4: Unload a model without closing llama.cpp
1. In the browser chat page, open the model dropdown.
2. Click the **⏏️** (eject) icon next to the model.

> Eject only frees memory. It does **not** delete the model file.

### Step 12.5: Other tips
- **Use a smaller `--ctx-size`** when you don't need long chats.
  You can keep two `.bat` files: one with a big context, one with a small one.
- **Close other programs**, especially games and browsers with many tabs.
- **Plug in your laptop.** Many laptops slow down on battery.

---

## 13. Optional: Model Presets (models.ini)
**This section is optional.** Skip it if one `start-llama.bat` works for you.

The templates in [Section 9](#9-configuration-the-quickstart-file) use the **same settings
for every model**. But each model works best with its own settings.
A `models.ini` file lets you save settings **per model**, and give each model a short name.

| Without `models.ini` | With `models.ini` |
|---|---|
| One set of flags for every model | Each model gets its own settings |
| Long names like `unsloth/gpt-oss-20b-GGUF:Q4_K_M` | Short names you choose, like `gpt-oss` |

> Short names are handy for other programs.
> The [aider guide](how-to-setup-aider.md) uses them.

### Step 13.1: Make a folder for llama.cpp
1. Make a new folder, like `Documents\Llama`.
2. Move your `start-llama.bat` into it.

> `start-llama.bat` and `models.ini` must be in the **same folder**.

### Step 13.2: Create the file
1. In that folder, right-click on an empty space → **New** → **Text Document**.
2. Rename it to `models.ini`. Replace the `.txt` part completely.
3. Windows warns you about changing the extension. Click **Yes**.

### Step 13.3: Paste the template
1. Right-click `models.ini` → **Edit in Notepad**
   (or **Open with** → **Notepad**).
2. Paste this in:
   ```ini
   version = 1

   ; Settings for every model
   [*]
   ngl = all
   ncmoe = 28
   ctk = q4_0
   ctv = q4_0
   c = 65536
   fa = on
   t = 4
   repeat-penalty = 1.0
   dedup-cache-models = true

   ; One section per model. The name in [ ] is the model's short name.
   [gpt-oss]
   hf-repo = unsloth/gpt-oss-20b-GGUF:Q4_K_M
   temp = 1.0
   top-p = 1.0
   top-k = 0

   [qwen4]
   hf-repo = unsloth/Qwen4-35B-A3B-GGUF:Q4_K_M
   temp = 0.6
   top-p = 0.95
   top-k = 20
   ```
3. Change the model sections to match **your** downloaded models.
   Use the same names as `llama download -hf` in [Step 7.2](#step-72-download-it).
4. Change `t = 4` to the number of **Cores** from
   [Step 4.1](#step-41-find-out-what-hardware-you-have).
5. Press `Ctrl` + `S` to save.

> The `[*]` settings match [Template A](#template-a-computer-with-a-decent-gpu).
> On a weaker computer, use the values from
> [Template B](#template-b-weaker-computer) instead (for example `c = 8192`).

> The `temp`, `top-p` and `top-k` values above are examples.
> Use the recommended settings from each model's Hugging Face page.

### Step 13.4: Rules for models.ini
- **Each setting is a flag without the dashes.**
  `--ctx-size 8192` becomes `ctx-size = 8192`. The short form `c = 8192` also works.
- **`[*]`** holds settings for **every** model.
- **`[any-name]`** starts a model section. The name you pick is the model's short name.
  It is shown in the browser dropdown, and other programs use it too.
- A model section needs **one** of these, to say which model file to use:
  - `hf-repo = uploader/model-GGUF:quant` for a model from Hugging Face.
  - `model = C:\full\path\to\model.gguf` for a `.gguf` file on your PC.
- A setting in a model section **replaces** the same setting in `[*]`.
- Lines starting with `;` are notes. llama.cpp ignores them.
- Flags that are on or off use `true` or `false`. Example: `jinja = true`.

> **What the other lines do:**
> - `version = 1` must be the first line. Leave it as is.
> - `dedup-cache-models = true` hides the long-name copy of each model from
>   the dropdown, so each model is only listed once.

### Step 13.5: Point start-llama.bat at models.ini
1. Right-click `start-llama.bat` → **Edit in Notepad**.
2. Replace everything with this:
   ```bat
   @echo off
   title llama.cpp
   cd /d "%~dp0"

   llama serve ^
       --models-preset models.ini ^
       --models-max 1 ^
       --host 127.0.0.1 --port 9931

   pause
   ```
3. Save.

> **What these flags do:**
> - `--models-preset models.ini` loads your settings file.
> - `--models-max 1` keeps only one model in memory (see [Step 12.2](#step-122-keep-only-one-model-loaded-at-a-time)).

> **Keep model flags out of the `.bat` file.** Flags in `start-llama.bat`
> (like `--temp` or `--ctx-size`) **replace** the same setting in `models.ini`,
> for **every** model. Put them in `models.ini` instead.
> Only `--host`, `--port`, `--models-max` and `--sleep-idle-seconds` belong in the `.bat` file.

### Step 13.6: Use it
1. Double-click `start-llama.bat`.
2. Wait for `listening on`. You should also see a line for each model section, like:
   ```
   srv    operator():   [    preset] gpt-oss
   ```
3. Open **http://127.0.0.1:9931**. Your short names are in the model dropdown.

> **Changed `models.ini`?** Close llama.cpp and start it again.

> **All your models are downloaded?** Add `offline = true` under `[*]`.
> llama.cpp then never goes online to check for model updates.

---

## 14. Managing Models

### Step 14.1: List your downloaded models
Paste this into PowerShell:
```powershell
llama serve --cache-list
```

> **`--cache-list`** shows every model you have downloaded, then exits.

### Step 14.2: Remove a model
Models take a lot of disk space. Delete the ones you don't use.

1. Close llama.cpp.
2. Open File Explorer.
3. Paste this into the address bar and press `Enter`:
   ```
   %USERPROFILE%\.cache\huggingface\hub
   ```
4. Delete the folder of the model you want to remove.
   Folder names look like `models--unsloth--gpt-oss-20b-GGUF`.

---

## 15. Updating llama.cpp
llama.cpp updates very often. Update it every few weeks.

1. Paste this into PowerShell and press `Enter`:
   ```powershell
   llama update
   ```
2. If it says `Already up to date`, you have the latest version.

> Your `start-llama.bat` file and your models are not touched.

> **If `llama update` does not work**, run the install command again:
> ```powershell
> irm https://llama.app/install.ps1 | iex
> ```

---

## 16. Uninstalling llama.cpp
Follow these steps if you want to remove llama.cpp from your PC.

> **Using aider too?** Uninstall aider first. See the
> [aider guide](how-to-setup-aider.md#11-uninstalling-aider).

### Step 16.1: Close llama.cpp
1. Close every llama.cpp window. Or click it and press `Ctrl` + `C`.

### Step 16.2: Remove the llama command
1. Open PowerShell.
2. Paste these commands and press `Enter`:
   ```powershell
   Remove-Item "$env:LOCALAPPDATA\Microsoft\WindowsApps\llama.exe"
   Remove-Item "$env:LOCALAPPDATA\llama-app" -Recurse -Force -ErrorAction SilentlyContinue
   ```

> **What these commands do:**
> - The install command from [Step 5.1](#step-51-install-llamacpp) put **one file**,
>   `llama.exe`, in your `WindowsApps` folder. The first line deletes it.
> - The second line deletes the `llama-app` folder. `llama update` may leave the old
>   version there, as `llama.exe.old`. The folder may not exist. That is fine.
> - `$env:LOCALAPPDATA` is your `C:\Users\<YOURUSER>\AppData\Local` folder.

> **Installed with winget instead?** Use this command:
> ```powershell
> winget uninstall --id ggml.llamacpp -e
> ```

### Step 16.3: Remove your models
Models are the biggest files. They are **not** removed in Step 16.2.

1. Open File Explorer.
2. Paste this into the address bar and press `Enter`:
   ```
   %USERPROFILE%\.cache\huggingface\hub
   ```
3. Delete every folder that starts with `models--`.
4. Empty the **Recycle Bin** to get the disk space back.

> **Other programs can use this folder too.** Only delete models you downloaded
> for llama.cpp. If you have no other Hugging Face programs, you can delete the
> whole `huggingface` folder.

> **Plan to reinstall later?** Skip this step. Keeping the models saves a long download.

### Step 16.4: Remove your own files
Delete the files you made yourself:
- `start-llama.bat`
- `models.ini` (if you made one in [Section 13](#13-optional-model-presets-modelsini))
- The desktop shortcut (if you made one in [Step 9.6](#step-96-use-it))

### Step 16.5: Check that it worked
1. **Close PowerShell and open a new one.**
2. Paste this and press `Enter`:
   ```powershell
   llama --version
   ```
3. You should see an error saying `llama` is not recognized. llama.cpp is gone.

> **Chats in the browser** are saved by the browser itself, not by llama.cpp.
> They are not shown once llama.cpp is gone. To delete them, clear your browser's
> site data for `127.0.0.1`.

---

## 17. Troubleshooting
This section will grow based on feedback.

| Problem | Fix |
|---|---|
| `llama` is not recognized | Reopen PowerShell. Still fails? Redo [Step 5.1][t-51]. |
| `.bat` window closes at once | Make sure `pause` is the last line. Read the error. |
| `.bat` stops after one flag | Missing `^`, or a space after `^`. See [Step 9.5][t-95]. |
| "Address already in use" | llama.cpp is already running. Close the other window. |
| "Out of memory" error | Lower `--ctx-size` or `-ngl`. See [Section 10][t-10]. |
| Replies are very slow | Use a smaller model or quantization. See [Section 11][t-11]. |
| No models in the dropdown | Download one first. See [Section 7][t-7]. |
| Browser page does not load | Wait for `listening on`. Open `http://127.0.0.1:9931`. |
| A `models.ini` model is missing | Check its section has `hf-repo` or `model`. Restart llama.cpp. See [Step 13.4][t-134]. |
| `models.ini` settings are ignored | A flag in `start-llama.bat` replaces them. See [Step 13.5][t-135]. |

[t-51]: #step-51-install-llamacpp
[t-95]: #step-95-rules-for-editing-a-bat-file
[t-134]: #step-134-rules-for-modelsini
[t-135]: #step-135-point-start-llamabat-at-modelsini
[t-10]: #10-tuning-for-weaker-computers
[t-11]: #11-benchmarking
[t-7]: #7-downloading-a-model

---

## 18. Additional Resources
- [llama.cpp GitHub Repository](https://github.com/ggml-org/llama.cpp)
- [llama-server flags (official documentation)](https://github.com/ggml-org/llama.cpp/blob/master/tools/server/README.md)
- [Model presets / models.ini (official documentation)](https://github.com/ggml-org/llama.cpp/blob/master/tools/server/README.md#model-presets)
- [llama-bench (official documentation)](https://github.com/ggml-org/llama.cpp/blob/master/tools/llama-bench/README.md)
- [Hugging Face Model Hub](https://huggingface.co/models)
- [Common llama.cpp flags (this repo)](llama_flags.md)
- **Next step:** [Using Aider with llama.cpp](how-to-setup-aider.md)

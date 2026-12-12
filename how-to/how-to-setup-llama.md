# Setting up llama.cpp

## Disclaimer
This is an informal guide on how to setup llama.cpp. This guide is not in-depth 
and should not be used to troubleshoot issues that involve issues beyond the 
initial setup of llama.cpp. 
> This guide presumes you are using **Windows 11**.

## Prerequisites
- A Windows 11 computer (64-bit).
- An internet connection.
- Free disk space: about **1 GB** for llama.cpp, plus **2 to 25 GB** per model.
- At least **8 GB of RAM** (16 GB or more is much better).
- A graphics card (GPU) is HIGHLY recommended but **not required**.

> You do **not** need Python, pip, CMake, Visual Studio or Git for this section.

---

## Step 0: Before You Start

### 0.1 Find out what hardware you have
You need to know this to pick the right download in Step 2.

1. Press `Ctrl` + `Shift` + `Esc` to open **Task Manager**.
2. Click the **Performance** tab (on Windows 11 it's the second icon on the left, 
it looks like a heart-rate graph).
3. Write down the following:

| Click on | What to write down | Example |
|---|---|---|
| **CPU** | The number next to **Cores** | `8` |
| **Memory** | The total size at the top right | `16.0 GB` |
| **GPU 0** / **GPU 1** | The name at the top right, and **Dedicated GPU memory** | `NVIDIA GeForce RTX 3060`, `12.0 GB` |

> If you only see a GPU named "Intel(R) UHD Graphics" or "AMD Radeon(TM) Graphics" with very little dedicated
> memory, you have built-in graphics. Treat this as **No GPU** in Step 2.

### 0.2 Turn on file extensions
Windows hides the end of file names (like `.txt` or `.bat`) by default. You will 
need to see them to create `.bat` files.

- **Windows 11:** Open any folder → click **View** at the top → **Show** → tick **File name extensions**.

---

## Step 1: Getting llama.cpp
1. Copy-paste the command below into 'Windows Powershell' and press 'Enter'. 
```powershell
irm https://llama.app/install.ps1 | iex
```
This will download llama onto your system. Restart the terminal session by 
closing the Powershell window and opening a new one.

2. Check that it has downloaded correctly. Copy-paste the command below and 
press 'Enter'.
```powershell
llama --version
```
If something like the message below appears, you have successfully downloaded 
llama.cpp. If it does not, try the above command again.
```powershell
version: 1.1.1-dev (build 13112, commit 0a59041a3)
built with Clang 20.1.8 for Windows x86_64
```

## Step 2: Finding Models
A "model" is the AI brain itself. llama.cpp is just the program that runs it. 
llama.cpp uses model files ending in **`.gguf`**, no other file types.

1. Filtering Models
Go to [Hugging Face Model Hub](https://huggingface.co/models). On the left side, 
under 'Apps', select 'llama.cpp'. This will filter out models that llama cannot 
run.

2. **Mixture of Experts**(MoE) Models
A MoE model, in a butchered summary, uses a small portion of the total number 
of parameters per token instead of using the entire network of parameters. 
An easy way to spot MoE models are through their naming convention, for example:
```
Qwen4-35B-A3B-GGUF
35B is the total parameter, being 35 billion
A3B is the parameter used per token, being 3 billion
```

3. Selecting a Model
It is recommended to find a reputable source; unsloth and bartowski are examples. 
Models ending with 'GGUF' can also be trusted. It is recommend to use models with 
the additional '-it' or '-chat' in their names, as those models have been 
tweaked to prevent 'rambling'. 
```
| Your computer | Look for models around... |
|---|---|
| 8 GB RAM, no GPU | 1B to 4B, file size under 3 GB |
| 16 GB RAM, no GPU or a small GPU (4 GB) | up to 8B, or a small MoE, file size under 8 GB |
| 16 GB RAM + 8 GB GPU | up to 14B, or MoE models like `gpt-oss-20b` |
| 32 GB RAM + 12 GB GPU or more | MoE models like `35B-A3B` |

Here are some models I recommend:
| Model  | Purpose |
|-------|-----|
| [unsloth/Qwen4-35B-A3B-GGUF](https://huggingface.co/unsloth/Qwen4-35B-A3B-GGUF) | Coding |
| [unsloth/gpt-oss-20b-GGUF For General](https://huggingface.co/unsloth/gpt-oss-20b-GGUF) | ChatGPT Lite |
| [unsloth/gemma-4-26B-A4B-it-qat-GGUF For General](https://huggingface.co/unsloth/gemma-4-26B-A4B-it-qat-GGUF) | General |
```

4. Selecting the model version
Most model pages offer several versions with names like `Q8_0`, `Q4_K_M` or `Q3_K_S`. These are the same
model shrunk by different amounts:
- **Bigger number** (`Q8`, `Q6`) = better quality, bigger file, slower.
- **Smaller number** (`Q3`, `Q2`) = lower quality, smaller file, faster.
- **`Q4_K_M`** (or Unsloth's `UD-Q4_K_XL`) is the sweet spot for most people. Start there.

> You can give Hugging Face your hardware to help you find a suitable model 
> but you will have to sign in.

## Step 3: Installing the Model
1. Open Powershell if you haven't already.
2. On the model's Hugging Face page, click **Use this model** on the top right, then click **llama.cpp**.
3. Copy the `llama` command it shows you. It will look something like this:
   ```powershell
   llama serve -hf unsloth/gpt-oss-20b-GGUF:Q4_K_M
   ```
4. Copy it and right-click inside the Powershell window to paste it, then press `Enter`.
5. The model will begin downloading. This can take a while for large models.
6. When the download finishes the model will start up. Once you see a line saying `listening on`,
   press `Ctrl` + `C` to stop it.

### Removing models
Models take up a lot of disk space. All Hugging Face models are downloaded to 
`C:\Users\<YOURUSER>\.cache\huggingface\hub` (paste `%USERPROFILE%\.cache\huggingface\hub` 
into the File Explorer address bar to jump straight there).
To remove a model, close llama.cpp and delete that model's folder.

## Step 4: Running llama.cpp for the First Time
Copy and paste the command into Powershell:
```powershell
llama serve --host 127.0.0.1 --port 9931
```
> The '--host' directive tells what IP to host llama on. In this case, we are 
> hosting it locally. You can change this if you plan on accessing llama 
> through the internet; this guide does not cover that.

> The '--port' directive tell what network port to use to access llama. In this 
> case, we are using the default. But it has been explicitly typed out so that 
> this guide can remain consistent for all users.

Lots of text will scroll past. Wait until you see lines like these:
```bat
srv    operator():   [     cache] {YOURMODEL}
srv  server_on_li: listening on http://127.0.0.1:9931
```
1. Open any web browser and go to **http://127.0.0.1:9931**. The llama.cpp WebUI should appear.
2. In the chatbox, click on the dropdown and select your model. This will load up 
the model. Don't worry if your device's fans speed up, this is normal. 
3. Once it has fully loaded, send a message such as "Hello!".
4. Go back to Powershell. You have succeeded if you see something like this:
```
[52053] 1.27.546.608 I slot print_timing: id  0 | task 0 | prompt processing, 
n_tokens =    313, progress = 0.38, t =   4.68 s / 66.90 tokens per second
```
> Since llama.cpp has not been configured, it is likely any prompt you 
> send will take a long time to process and will eat through your computer's
> hardware, slowing down all processes.

5. In Powershell, press 'Ctrl' and 'C' together. This will end the prompt 
processing early. Press 'Ctrl' and 'C' again. This will close llama.


## Step 5: Making a Quickstart bat file
Typing the command every time is tedious. A `.bat` file is a small text file 
that Windows runs for you when you double-click it.

1. Find a folder or directory of your choosing where you'd like the bat file 
to be. Highly recommend for it be somewhere you can easily navigate to.
2. Right-click on an empty space → **New** → **Text Document**.
3. Name it `start-llama.bat` (replace the `.txt` part completely) and press `Enter`.
   When Windows warns you about changing the extension, click **Yes**.
   > If you can't see `.txt` at the end of the name, go back to [Step 0.2](#02-turn-on-file-extensions).
4. Right-click `start-llama.bat` then **Edit in notepad**.
5. Paste in **one** of the templates below, then press `Ctrl` + `S` to save and close Notepad.

### Template A: Recommended baseline (computer with a decent GPU)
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
    --host 127.0.0.1 --port 9931 ^
    --jinja

pause
```

### Template B: Weaker computer (Step 9 explains each line)
```bat
@echo off
title llama.cpp server
cd /d "%~dp0"

llama serve ^
    --ctx-size 8192 ^
    --ctk q4_0 ^
    --ctv q4_0 ^
    --flash-attn on ^
    --parallel 1 ^
    --batch-size 512 ^
    --ubatch-size 256 ^
    -t 4 ^
    --host 127.0.0.1 --port 9931 ^
    --jinja

pause
```

### What the extra lines mean
- `@echo off` hides clutter so the window is easier to read.
- `title llama.cpp` names the window so you can find it on your taskbar.
- `cd /d "%~dp0"` makes the file work even when started from a desktop shortcut.
- `pause` keeps the window open if something goes wrong, so you can read the error.

### Rules for editing .bat file
- Every line of the command **except the last one** ends with a space and a `^`.
- Nothing may come after the `^`, **not even a space**. A stray space after `^` breaks the file.
- The last flag (`--jinja ...` above) does **not** have a `^`.
- Lines starting with `rem` are notes for you. Windows ignores them. Don't put them in the middle of the `^` lines.

### Using it
- **Double-click `start-llama.bat`** whenever you want to run llama.cpp, then open
  **http://127.0.0.1:9931** in your browser.
- **Desktop shortcut:** right-click `start-llama.bat` → (**Show more options** on Windows 11) →
  **Send to** → **Desktop (create shortcut)**.
- **Open the browser automatically:** add this line just above `llama serve ^`. The page may show an
  error for a few seconds while the model loads. Just refresh it.
  ```bat
  start "" http://127.0.0.1:9931
  ```
> You are free to change these templates based on the recommend settings for 
> the model you are using; you can either spend time tweaking the settings 
> yourself or use recommended settings that the hugging face page that you 
> got the model from. You can find the flags here

## Step 6: Important Flags for Weaker Systems
If replies are very slow, your computer freezes, or llama.cpp closes with an "out of memory" error, start from
**Template B** and change these flags in your `.bat` file. **Change one thing at a time**, save, and double-click the
`.bat` again to test.

| Flag | What it does (in plain English) | Suggested value on a weak system |
|---|---|---|
| `--ctx-size` (`-c`) | How much of the conversation the model can "remember". Bigger uses **a lot** more memory. | `4096` or `8192`. This is usually the biggest memory saver. |
| `--n-gpu-layers` (`-ngl`) | How much of the model goes onto the graphics card. | `999` (all) if it fits. Lower it (e.g. `20`) if you get out-of-memory errors on the GPU. Use `0` if you have no GPU. |
| `--n-cpu-moe` (`-ncmoe`) | **MoE models only.** Keeps part of the model in normal RAM instead of the GPU. | Raise it if your GPU runs out of memory, lower it if you have GPU memory to spare. `--cpu-moe` puts all of it in RAM. |
| `--cache-type-k` / `--cache-type-v` (`-ctk` / `-ctv`) | Shrinks the conversation memory. | `q8_0` (almost no quality loss). `q4_0` saves more but can lower quality. |
| `--flash-attn` (`-fa`) | A faster, more memory-efficient way of processing. Needed for `--cache-type-v` to work well. | `on` (default is `auto`). Set to `off` if you see errors after turning it on. |
| `--threads` (`-t`) | How many CPU cores llama.cpp uses. | The number of **Cores** you wrote down in Step 0.1. Use 1 or 2 fewer if your PC becomes unusable while it runs. |
| `--parallel` (`-np`) | How many chats can run at the same time. Each one uses extra memory. | `1` |
| `--batch-size` / `--ubatch-size` (`-b` / `-ub`) | How much text is processed at once when reading your message. Smaller uses less memory but reads long messages slower. | `512` / `256` |
| `--reasoning-budget` | For "thinking" models: limits how long the model thinks before answering. | `512`, or `0` to turn thinking off for fastest replies. |
| `--fit` | Automatically adjusts settings you didn't set so the model fits in your memory. | Already `on` by default. Leave it on. |

> **No GPU at all, 8 GB of RAM?** Use Template B, add `--n-gpu-layers 0 ^`, change `--ctx-size` to `4096`, and
> pick a small 1B to 4B model.

**No flag helps as much as using a smaller model or a smaller quantization** (e.g. `Q3_K_M` instead of `Q4_K_M`).

## Step 7: Saving Computer Resources (Unloading Models)
A loaded model takes up a big chunk of your RAM and GPU memory, **even when you're not chatting with it**.
These tips free that memory up for other programs, or for a different model.

### Unload everything: close llama.cpp
The surest way to free all memory is to **close the llama.cpp window** (or click on it and press `Ctrl` + `C`).
- Closing the **browser tab** does **not** unload the model. Only closing the llama.cpp window does.
- To check, open **Task Manager** → **Performance** → **Memory** / **GPU**. The memory used should drop once
  llama.cpp is closed.
- Never run two llama.cpp windows at once. Each one loads its own model, and the second will fail anyway
  because the port is already in use.

### Keep only one model loaded at a time
If you start llama.cpp **without** a model (picking from the browser dropdown), it can keep **up to 4 models**
loaded at once. Every time you pick a different model, the old one stays in memory. Add this line to your
`start-llama.bat` so that picking a new model unloads the old one first:
```bat
    --models-max 1 ^
```

### Unload automatically when you're not using it
Add this line to your `start-llama.bat` to unload the model after 10 minutes (600 seconds) of not being used.
It reloads by itself when you send your next message (that first reply will be slow while it loads):
```bat
    --sleep-idle-seconds 600 ^
```

### Unload a model without closing llama.cpp (optional)
If you want to keep llama running but want to stop the model, you can click 
into the dropdown and press the '⏏️' icon. This will 'eject' the model from
RAM and unload it. This does not remove the model files. 

### Other tips
- **Use a smaller `--ctx-size`** when you don't need long conversations. You can keep two `.bat` files, one with a
  big context and one with a small one.
- **Close other programs**, especially web browsers with many tabs and games, before running a model.
- **Plug in your laptop.** Many laptops slow down on battery.
- **Delete models you no longer use** to free disk space (see [Removing models](#removing-models)).

## Step 8: Updating llama.cpp
llama.cpp is updated very often. To update:
1. Run the same command used to install llama:
```powershell
irm https://llama.app/install.ps1 | iex
```
Your `start-llama.bat` file and your downloaded models will not be touched.

## Troubleshooting (Section will be exapanded upon feedback)

| Problem | Fix |
|---|---|
|  | |

## Additional Resources

- [llama.cpp GitHub Repository](https://github.com/ggml-org/llama.cpp)
- [llama-server flags (official documentation)](https://github.com/ggml-org/llama.cpp/blob/master/tools/server/README.md)
- [Hugging Face Model Hub](https://huggingface.co/models)

---


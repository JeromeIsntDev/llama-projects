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



## Step 8: Making a Quickstart (.bat) File
Typing the command every time is tedious. A `.bat` file is a small text file that Windows runs for you
when you double-click it.

1. Open your `Llama` folder.
2. Right-click on an empty space → **New** → **Text Document**.
3. Name it `start-llama.bat` (replace the `.txt` part completely) and press `Enter`.
   When Windows warns you about changing the extension, click **Yes**.
   > If you can't see `.txt` at the end of the name, go back to [Step 0.2](#02-turn-on-file-extensions).
4. Right-click `start-llama.bat` → **Edit** (on Windows 11: **Show more options** → **Edit**).
   It will open in Notepad.
5. Paste in **one** of the templates below, then press `Ctrl` + `S` to save and close Notepad.

### Template A: Recommended baseline (computer with a decent GPU)
```bat
@echo off
title llama.cpp server
cd /d "%~dp0"

llama-server.exe ^
    --n-gpu-layers 999 ^
    --n-cpu-moe 28 ^
    --cache-type-k q4_0 ^
    --cache-type-v q4_0 ^
    --ctx-size 65536 ^
    --temp 0.6 ^
    --repeat-penalty 1.0 ^
    -t 4 ^
    --host 127.0.0.1 --port 9931 ^
    --jinja ^
    --reasoning-budget 1024

pause
```

### Template B: Weaker computer (Step 9 explains each line)
```bat
@echo off
title llama.cpp server
cd /d "%~dp0"

llama-server.exe ^
    --ctx-size 8192 ^
    --cache-type-k q8_0 ^
    --cache-type-v q8_0 ^
    --flash-attn on ^
    --parallel 1 ^
    --batch-size 512 ^
    --ubatch-size 256 ^
    -t 4 ^
    --host 127.0.0.1 --port 9931 ^
    --jinja ^
    --reasoning-budget 512

pause
```

### What the extra lines mean
- `@echo off` hides clutter so the window is easier to read.
- `title llama.cpp server` names the window so you can find it on your taskbar.
- `cd /d "%~dp0"` makes the file work even when started from a desktop shortcut.
- `pause` keeps the window open if something goes wrong, so you can read the error.

### Rules for editing any .bat file
- Every line of the command **except the last one** ends with a space and a `^`.
- Nothing may come after the `^`, **not even a space**. A stray space after `^` breaks the file.
- The last flag (`--reasoning-budget ...` above) does **not** have a `^`.
- Lines starting with `rem` are notes for you. Windows ignores them. Don't put them in the middle of the `^` lines.

### Choosing which model to load (optional)
Without changes, the templates start llama.cpp **without** a model, and you pick one from the dropdown in the browser.
If you always use the same model, add these two lines right after `llama-server.exe ^`:
```bat
    -hf unsloth/gpt-oss-20b-GGUF:Q4_K_M ^
    --alias gpt-oss ^
```
- `-hf` is the model name you wrote down in Step 6. The model loads as soon as you start the `.bat`.
- `--alias` gives it a short nickname. You'll need this nickname if you set up Aider in Section 2.
  Keep it short, lowercase, and with no spaces.

### Using it
- **Double-click `start-llama.bat`** whenever you want to run llama.cpp, then open
  **http://127.0.0.1:9931** in your browser.
- **Desktop shortcut:** right-click `start-llama.bat` → (**Show more options** on Windows 11) →
  **Send to** → **Desktop (create shortcut)**.
- **Open the browser automatically:** add this line just above `llama-server.exe ^`. The page may show an
  error for a few seconds while the model loads. Just refresh it.
  ```bat
  start "" http://127.0.0.1:9931
  ```

There are many [flags](https://computingforgeeks.com/llama-cpp-cheat-sheet/) that can be used to configure
llama.cpp. You should spend the time to configure flags to your system as results may vary. The templates
above are the baselines that I believe most systems should be able to run.

## Step 9: Important Flags for Weaker Systems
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

## Step 10: Saving Computer Resources (Unloading Models)
A loaded model takes up a big chunk of your RAM and GPU memory, **even when you're not chatting with it**.
These tips free that memory up for other programs, or for a different model.

### Unload everything: close llama.cpp
The surest way to free all memory is to **close the llama.cpp window** (or click on it and press `Ctrl` + `C`).
- Closing the **browser tab** does **not** unload the model. Neither does closing Aider (Section 2).
  Only closing the llama.cpp window does.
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
If you started llama.cpp without a model, you can unload one specific model while leaving llama.cpp running.
In any Command Prompt, run this, replacing `MODEL-NAME` with the model's name (the `"id"` shown at
http://127.0.0.1:9931/models):
```bat
curl -X POST http://127.0.0.1:9931/models/unload -H "Content-Type: application/json" -d "{\"model\": \"MODEL-NAME\"}"
```

### Other tips
- **Use a smaller `--ctx-size`** when you don't need long conversations. You can keep two `.bat` files, one with a
  big context and one with a small one.
- **Close other programs**, especially web browsers with many tabs and games, before running a model.
- **Plug in your laptop.** Many laptops slow down on battery.
- **Delete models you no longer use** to free disk space (see [Removing models](#removing-models)).

## Step 11: Updating llama.cpp
llama.cpp is updated very often. To update:
1. Download the newest zip again (Steps 1 and 2).
2. Extract it into your `Llama` folder. When Windows asks, choose **Replace the files in the destination**.

Your `start-llama.bat` file and your downloaded models will not be touched.

## Troubleshooting

| Problem | Fix |
|---|---|
| `'llama-server.exe' is not recognized...` | The Command Prompt is not in the right folder. Open it from the folder that contains `llama-server.exe` ([Step 0.3](#03-how-to-open-a-command-prompt-in-a-folder)). |
| An error about a missing `cudart64_...dll` or `cublas64_...dll` | You are using the CUDA version but didn't extract the `cudart-...zip` file into the same folder (Step 2 and Step 3). |
| An error about a missing `VCRUNTIME140.dll` or `MSVCP140.dll` | Install the **Microsoft Visual C++ Redistributable (x64)** from [Microsoft's website](https://learn.microsoft.com/en-us/cpp/windows/latest-supported-vc-redist). |
| Your GPU doesn't show up in `--list-devices` | Update your graphics driver from NVIDIA, AMD or Intel's website. Or try the Vulkan version instead of CUDA. |
| Double-clicking the `.bat` opens Notepad instead of running | The file is actually called `start-llama.bat.txt`. Turn on file extensions (Step 0.2) and rename it. |
| The `.bat` window flashes and closes immediately | Make sure the last line of the file is `pause`, then run it again and read the error. |
| `out of memory` or `failed to allocate` | Follow Step 9: lower `--ctx-size` first, then `--n-gpu-layers`, or use a smaller model. Also check no other model is still loaded (Step 10). |
| `couldn't bind to server socket` or "address already in use" | llama.cpp is already running in another window, or another program uses port 9931. Close the other window, or change `--port 9931` to something like `--port 9932`. |
| The browser says "This site can't be reached" | Wait until the black window says `listening on`, then refresh the page. Make sure you typed `http://` not `https://`. |
| Replies are extremely slow | See Step 9. Make sure you downloaded the GPU version (Vulkan or CUDA) if you have a graphics card. |
| Your antivirus deletes or blocks `llama-server.exe` | Only if you downloaded it from the official GitHub page: add your `Llama` folder as an exception in your antivirus. |

## Additional Resources

- [llama.cpp GitHub Repository](https://github.com/ggml-org/llama.cpp)
- [llama-server flags (official documentation)](https://github.com/ggml-org/llama.cpp/blob/master/tools/server/README.md)
- [Hugging Face Model Hub](https://huggingface.co/models)

---
---

# Section 2 - Adding Harnessing with Aider

## What is Aider?
In Section 1 you set up llama.cpp, which lets you **chat** with a model in your browser. [Aider](https://aider.chat)
is a program that lets that same model **read and edit the files in your project**. You type a request like
"add a function that adds two numbers to main.cpp", and Aider has the model make the change for you.

Aider is a "harness": it connects the model to your project. It runs in a Command Prompt window
and talks to the llama.cpp server you started in Section 1.

```
 You  ->  Aider (Command Prompt)  ->  llama.cpp server (Section 1)  ->  your model
                    |
                    +-> reads and edits your project files
```

## Prerequisites
- Section 1 completed, and your `start-llama.bat` working.
- An internet connection (only for installing).
- About **1 GB** of free disk space.

You will install **Python** (needed to install Aider) and **Git** (lets Aider save and undo its changes) in this section.

> **One rule for this whole section:** after you install anything, **close every Command Prompt window and open a
> new one** before using it. Windows only finds newly installed programs in new windows.

---

## Step 1: Installing Python

### 1.1 Check if you already have Python
1. Press the `Windows` key, type `cmd`, and press `Enter` to open a Command Prompt.
2. Type the following and press `Enter`:
   ```bat
   python --version
   ```
3. What you see tells you what to do next:

| What you see | What it means |
|---|---|
| `Python 3.9` up to `3.12` | You're good. Skip to [Step 1.4](#14-check-that-pip-exists). |
| `Python 3.13` or higher | Too new for installing Aider with plain pip. Skip to Step 1.4, then use **Option A** in [Step 3](#step-3-installing-aider), which handles this for you. |
| `'python' is not recognized...` | Python is not installed. Continue to Step 1.2. |
| The **Microsoft Store** opens, or nothing is printed | Python is not installed. Close the Store and continue to Step 1.2. |

### 1.2 Download Python 3.12
Aider works best with **Python 3.12**. Newer versions are not supported by every install method, so don't
just click the big "Download" button on the Python website, which gives you the newest version.

1. Go to [python.org/downloads/windows](https://www.python.org/downloads/windows/).
2. Scroll down until you find a release named **Python 3.12.x** (for example `Python 3.12.10`) that has a
   **Windows installer (64-bit)** link under it. Use the highest 3.12 number that has that link.
3. Click **Windows installer (64-bit)** to download it.

> Have a Snapdragon (ARM) laptop? Pick **Windows installer (ARM64)** instead.

### 1.3 Install Python
1. Double-click the file you downloaded (something like `python-3.12.10-amd64.exe`).
2. **Important:** at the bottom of the first screen, **tick the box "Add python.exe to PATH"**.
   If you skip this, Command Prompt won't be able to find Python.
3. Click **Install Now** and wait for it to finish.
4. If you see **"Disable path length limit"**, click it (this avoids errors with long folder names). Then click **Close**.
5. In a **new** Command Prompt, type `python --version` again. You should now see `Python 3.12.x`.

> Still opens the Microsoft Store? Press the `Windows` key, search for **Manage app execution aliases**, and turn
> **off** the two entries named **App Installer python.exe** and **python3.exe**. Then open a new Command Prompt and try again.

### 1.4 Check that pip exists
`pip` is the tool Python uses to download and install programs like Aider. It normally comes with Python.

In Command Prompt, type:
```bat
python -m pip --version
```
- If you see something like `pip 24.x from ... (python 3.12)`, pip is installed.
- If you see `No module named pip`, install it with the command below, then check again:
  ```bat
  python -m ensurepip --upgrade
  ```

Finally, update pip to the newest version:
```bat
python -m pip install --upgrade pip
```

> Notice we always type `python -m pip` instead of just `pip`. This makes sure you're using the pip that belongs
> to the Python you just installed, and it works even when `pip` on its own is "not recognized".

## Step 2: Installing Git
Aider uses **Git** to keep a history of every change it makes, so you can undo anything it gets wrong.
Aider works without Git, but you lose the undo feature, so it is strongly recommended.

1. Check if you already have it: in Command Prompt type `git --version`. If you see a version number, skip to step 4.
2. Go to [git-scm.com/downloads/win](https://git-scm.com/downloads/win) and click
   **Click here to download** (the 64-bit version).
3. Run the installer. There are many screens. **Just keep clicking Next** and leave every setting as it is, then click
   **Install**. Check it worked by typing `git --version` in a **new** Command Prompt.
4. Tell Git your name and email (Git labels each saved change with them). Run these two commands, using your own details:
   ```bat
   git config --global user.name "Your Name"
   ```
   ```bat
   git config --global user.email "you@example.com"
   ```

## Step 3: Installing Aider
Pick **one** option. Option A is the method the Aider team recommends.

### Option A: Using aider-install (recommended)
`aider-install` is a small helper you get with pip. It installs Aider into its own separate space, so it can't
clash with anything else on your computer. It works with Python 3.8 to 3.13.

1. In Command Prompt, run:
   ```bat
   python -m pip install aider-install
   ```
2. Then run:
   ```bat
   aider-install
   ```
   This takes a few minutes. It may download its own copy of Python 3.12 just for Aider. That's normal.

### Option B: Using pip directly
This installs Aider straight into your Python. It only works with **Python 3.9 to 3.12**.

In Command Prompt, run:
```bat
python -m pip install -U --upgrade-strategy only-if-needed aider-chat
```

### Check that Aider is installed
In a **new** Command Prompt, run:
```bat
aider --version
```
You should see something like `aider 0.86.2`. If it says `'aider' is not recognized`, see [Troubleshooting](#troubleshooting-1).

## Step 4: Finding Your Model's Name
Aider needs to know the **exact name** of the model that llama.cpp is serving. If the name is even slightly wrong,
you'll get an error like `model 'qwen3.6' not found`.

### If your start-llama.bat loads a model (has `-hf` and `--alias` lines)
Your model's name is the nickname you gave it with `--alias` (see Section 1,
[Choosing which model to load](#choosing-which-model-to-load-optional)). This is the easiest option.

### If you pick models from the browser dropdown instead
1. Start llama.cpp with your `start-llama.bat`.
2. In your browser, go to **http://127.0.0.1:9931/v1/models**.
3. You'll see some text. Look for `"id":` and copy what's in the quotes after it, for example
   `unsloth/gpt-oss-20b-GGUF:Q4_K_M`. That's your model's name. Each model you've downloaded has its own `"id"`.

### The name Aider needs
Either way, Aider needs **`openai/`** in front of the name. This tells Aider "the model is on a server
that speaks the same language as OpenAI's", which llama.cpp does. **Nothing is sent to OpenAI.**

| Model name from llama.cpp | Name you give Aider |
|---|---|
| `gpt-oss` | `openai/gpt-oss` |
| `unsloth/gpt-oss-20b-GGUF:Q4_K_M` | `openai/unsloth/gpt-oss-20b-GGUF:Q4_K_M` |

## Step 5: Setting Up a Project for Aider
A "project" is just a folder with your files in it (code, notes, anything). In this example the project folder is
`Documents\MyProject`.

### 5.1 Turn the folder into a Git repository
Aider works best when the folder is a Git repository (a folder whose history Git keeps track of).
Open a Command Prompt in your project folder ([Section 1, Step 0.3](#03-how-to-open-a-command-prompt-in-a-folder)) and run:
```bat
git init
```
You only ever need to do this once per project. If the folder is already a Git repository (for example, you
cloned it from GitHub), skip this.

### 5.2 Files that teach the model about your project
Aider can read a few special files you place in the **top folder** of your project. They tell the model what the
project is and how you want it to behave. **None of them are required**, but they make a big difference to the
quality of the answers.

| File | What it's for | Do I need it? |
|---|---|---|
| `CONVENTIONS.md` | Plain-English rules the model must follow (coding style, things to avoid). | Recommended |
| `.aider.conf.yml` | Aider's own settings for this project (which files to always read, auto-commit on/off, etc.). | Recommended |
| `.aider.model.settings.yml` | Settings for each model: its role/use case, how it edits files, temperature, thinking. | Recommended |
| `.aider.model.metadata.json` | Tells Aider how much text each model can handle (its context size). Stops the "Unknown context window" warning. | Optional |
| `.aiderignore` | A list of files and folders Aider should **never** look at (same format as `.gitignore`). | Optional |

To create any of them, make a new text file in your project folder and rename it to the exact name in the table
(including the dot at the start, and removing `.txt`), the same way as in Section 1, Step 8.

> **YAML files (`.yml`) are fussy about spaces.** Use spaces, never the `Tab` key, and keep the indentation exactly as
> shown in the examples below.

### 5.3 CONVENTIONS.md: The rules for your model
Write the rules you want the model to follow, one per line, in plain English. Be specific. Example for a C++ project:
```markdown
- C++11 minimum.
- Follow existing naming: PascalCase types, camelCase functions, m_ member prefix.
- Keep headers lightweight; forward-declare where possible.
- Do NOT output any thinking, reasoning, or explanation steps.
- If you are unsure, state that directly without reasoning.
- Do NOT do any git actions without asking.
```
Not coding? It works for anything:
```markdown
- This folder contains my short stories. Write in British English.
- Keep the tone light and humorous.
- Never change a character's name unless I ask.
```

### 5.4 .aider.conf.yml: Aider's settings for this project
```yaml
# Always give the model these files to read (it can read them, but won't edit them)
read: CONVENTIONS.md

# Don't save a Git commit after every change automatically. You decide when to commit.
auto-commits: false

# Use colours that are readable on a dark Command Prompt background
dark-mode: true
```
To make the model read more than one file, use a list: `read: [CONVENTIONS.md, docs/notes.md]`.

### 5.5 .aider.model.settings.yml: The model's role and behaviour
This is where you describe the model's **use case**. Each model gets its own block starting with `- name:`, and the
`name` must exactly match the name you give Aider (with `openai/` in front).
```yaml
- name: openai/qwen3.6
  edit_format: diff
  use_temperature: 0.6
  reasoning_tag: think
  system_prompt_prefix: "You are an expert in C++ (from C++11 to C++23) and a game engine developer. Be concise."
  extra_params:
    extra_body:
      chat_template_kwargs: { enable_thinking: false }

- name: openai/gpt-oss
  edit_format: diff
  use_temperature: 0.6
  system_prompt_prefix: "You are an expert C++ developer. Be concise."
```
What each line means:
- `name`: which model these settings are for.
- `edit_format`: how the model sends changes. `diff` sends only the changed lines (faster). If the model keeps
  making broken edits, change it to `whole`, which rewrites the whole file each time (slower, but simpler for small models).
- `use_temperature`: creativity. Lower (`0.2`) = more careful and predictable. Higher (`0.8`) = more creative.
- `reasoning_tag`: hides the model's "thinking" text if it produces any. Leave as `think`.
- `system_prompt_prefix`: **the model's job description.** Describe who it should be and what the project is.
  Examples: `"You are a Python tutor. Explain changes simply."` or `"You are an editor for my novel. Keep my writing style."`
- `extra_params`: special switches passed to the model. The `enable_thinking: false` line turns off "thinking" for Qwen
  models, which makes replies much faster. Leave these three lines out for models that don't support it (like the
  `gpt-oss` block above).

### 5.6 .aider.model.metadata.json: How much the model can handle
```json
{
  "openai/qwen3.6": {
    "max_input_tokens": 65536,
    "max_output_tokens": 8192,
    "input_cost_per_token": 0,
    "output_cost_per_token": 0,
    "litellm_provider": "openai",
    "mode": "chat"
  }
}
```
- Set `max_input_tokens` to the **same number** as `--ctx-size` in your `start-llama.bat`.
- The costs are `0` because your model runs on your own computer for free.
- For more models, add another block. Separate the blocks with a comma `,` and keep all of them inside the outer `{ }`.

### 5.7 .aiderignore: Files the model should never see (optional)
One file or folder per line. Useful for big folders the model doesn't need, or private files:
```
build/
*.log
secrets.txt
```

### 5.8 About the .gitignore
The first time you run Aider in a project, it asks: **"Add .aider\* to .gitignore (recommended)?"** Say **Yes**.
Aider creates a few files of its own (`.aider.chat.history.md`, `.aider.input.history`, `.aider.tags.cache.v4`) that
you don't want saved in Git.

> Note: this also stops Git from saving the settings files you made above. If you want to keep those in Git (for example,
> to share them with others), open `.gitignore` in Notepad and replace the `.aider*` line with:
> ```
> .aider.chat.history.md
> .aider.input.history
> .aider.tags.cache.v4/
> ```

## Step 6: Making a Quickstart (.bat) File for Aider
This `.bat` file starts Aider in your project and points it at the model llama.cpp is serving.

In your **project folder**, create a file called `start-aider.bat` (the same way as Section 1, Step 8), and paste in:
```bat
@echo off
title Aider
cd /d "%~dp0"

rem ---- Change these two lines to match your setup ----
set "LLAMA_PORT=9931"
set "LLAMA_MODEL=gpt-oss"
rem -----------------------------------------------------

rem If you start this file with a model name after it, use that model instead
if not "%~1"=="" set "LLAMA_MODEL=%~1"

aider --model openai/%LLAMA_MODEL% ^
    --openai-api-base http://127.0.0.1:%LLAMA_PORT%/v1 ^
    --openai-api-key local

pause
```
What it does:
- `cd /d "%~dp0"` makes Aider open in the folder the `.bat` file is in, which is your project.
- `LLAMA_PORT` must match `--port` in your `start-llama.bat` (`9931` if you followed Section 1).
- `LLAMA_MODEL` is your model's name **without** `openai/` (from Step 4).
- `--openai-api-base` tells Aider where your llama.cpp server is.
- `--openai-api-key local` is a dummy password. llama.cpp doesn't need one, but Aider won't start without *something* here.

### Using it
1. **First**, double-click `start-llama.bat` (from Section 1) and wait until it says `listening on`.
   Leave that window open.
2. **Then**, double-click `start-aider.bat` in your project folder.
3. Aider will open. Type a request and press `Enter`. When Aider asks `(Y)es/(N)o`, type `y` or `n` and press `Enter`.

### Useful things to type in Aider

| Type this | What it does |
|---|---|
| `/add main.cpp` | Lets the model **edit** a file. Add only the files you want changed. |
| `/read notes.md` | Lets the model **read** a file without changing it. |
| `/drop main.cpp` | Removes a file from the chat. |
| `/ask How does this work?` | Ask a question without the model changing any files. |
| `/undo` | Undoes the last change Aider made (needs Git). |
| `/clear` | Clears the conversation history so the model starts fresh. |
| `/commit` | Saves the current changes in Git. |
| `/model ...` | Switches to a different model (see Step 7). |
| `/help` | Shows all commands. |
| `/exit` | Closes Aider. |

## Step 7: Switching Between Models
If you have more than one model downloaded, there are two ways to swap between them. Whichever you use, make sure each
model has its own block in `.aider.model.settings.yml` and `.aider.model.metadata.json` (Step 5.5 and 5.6).

### Way 1: One llama.cpp .bat file per model (simplest)
1. In your `Llama` folder, make a copy of `start-llama.bat` for each model, and give each one a clear name, for example
   `start-llama-qwen.bat` and `start-llama-gptoss.bat`.
2. In each copy, change the `-hf` and `--alias` lines to that model:
   ```bat
   rem In start-llama-qwen.bat
       -hf unsloth/Qwen3.6-35B-A3B-GGUF:UD-Q4_K_XL ^
       --alias qwen3.6 ^
   ```
   ```bat
   rem In start-llama-gptoss.bat
       -hf unsloth/gpt-oss-20b-GGUF:Q4_K_M ^
       --alias gpt-oss ^
   ```
   Each model may also need different flags (for example a smaller `--ctx-size` for a bigger model).
3. **Only run one at a time.** Close the old llama.cpp window before starting another. This also unloads the old model,
   freeing its memory for the new one.
4. Tell Aider which one you're using. Either:
   - **Make an Aider .bat per model:** copy `start-aider.bat` to `start-aider-qwen.bat` and change
     `set "LLAMA_MODEL=gpt-oss"` to `set "LLAMA_MODEL=qwen3.6"`. Or:
   - **Pass the name in:** open a Command Prompt in your project folder and type:
     ```bat
     start-aider.bat qwen3.6
     ```

### Way 2: Switch inside Aider (llama.cpp started without a model)
If your `start-llama.bat` has **no** `-hf` line, llama.cpp makes all your downloaded models available and loads
whichever one is asked for.
1. Find each model's full name at **http://127.0.0.1:9931/v1/models** (see Step 4).
2. While Aider is running, type `/model` followed by `openai/` and the name:
   ```
   /model openai/unsloth/gpt-oss-20b-GGUF:Q4_K_M
   ```
3. The first message after switching will be slow while llama.cpp loads the new model.

> **Save memory:** in this mode llama.cpp keeps old models loaded after you switch. Add `--models-max 1` to your
> `start-llama.bat` so only one model is in memory at a time (Section 1, [Step 10](#step-10-saving-computer-resources-unloading-models)).

> If the switch doesn't seem to work, open http://127.0.0.1:9931 in your browser, select the model in the dropdown so it
> loads, then try again in Aider.

## Step 8: Tips for Saving Computer Resources with Aider
Everything in [Section 1, Step 10](#step-10-saving-computer-resources-unloading-models) still applies. On top of that:
- **Closing Aider does not unload the model.** When you're done for the day, close the llama.cpp window too.
- **Only `/add` the files you need**, and `/drop` them when you're finished with them. Every added file is sent to
  the model with every message, which uses up context and makes replies slower.
- **Use `/clear` when you start a new, unrelated task.** A long conversation is re-sent with every message too.
- **Shrink the repo map on big projects.** Aider sends the model a summary of your whole project (the "repo map").
  On a weak computer, add this line to `.aider.conf.yml` to make it smaller (or `0` to turn it off):
  ```yaml
  map-tokens: 1024
  ```

## Troubleshooting

| Problem | Fix |
|---|---|
| `'python' is not recognized` | Reinstall Python and tick **Add python.exe to PATH** (Step 1.3). Open a new Command Prompt afterwards. |
| `'aider' is not recognized` | Close all Command Prompt windows and open a new one. With Option B, you can use `python -m aider` instead of `aider` (also in your `.bat` file). |
| `No LLM model was specified and no API keys were provided` / asks you to log in to OpenRouter | Aider wasn't told about your model. Start it with `start-aider.bat`, not by typing `aider` on its own. Answer `n` to the OpenRouter question. |
| `LLM Provider NOT provided` | You forgot `openai/` in front of the model name (Step 4). |
| `model '...' not found` | The model name doesn't match what llama.cpp is serving. Check http://127.0.0.1:9931/v1/models, or use `--alias` (Step 4). Names are case-sensitive: `Qwen3.6` is not `qwen3.6`. |
| `Connection error` / `Connection refused` | llama.cpp isn't running, or the port is wrong. Start `start-llama.bat` first and check `LLAMA_PORT` matches `--port`. |
| `Unknown context window size and costs` warning | Harmless. Add the model to `.aider.model.metadata.json` (Step 5.6), or add `show-model-warnings: false` to `.aider.conf.yml`. |
| The model keeps making broken edits / "SEARCH/REPLACE block failed" | Change `edit_format` to `whole` for that model (Step 5.5), add fewer files with `/add`, or try a bigger model. |
| Replies get slower and slower, or the model "forgets" things | See Step 8. If your PC can handle it, raise `--ctx-size` in `start-llama.bat`. |
| A `.yml` file causes an error when Aider starts | Check the indentation uses spaces, not tabs, and that every `:` has a space after it. |

## Additional Resources

- [Aider Documentation](https://aider.chat)
- [Aider: Installation](https://aider.chat/docs/install.html)
- [Aider: Connecting to OpenAI-compatible servers (like llama.cpp)](https://aider.chat/docs/llms/openai-compat.html)
- [Aider: All settings for .aider.conf.yml](https://aider.chat/docs/config/aider_conf.html)
- [Aider: Model settings](https://aider.chat/docs/config/adv-model-settings.html)
- [Aider: Specifying coding conventions](https://aider.chat/docs/usage/conventions.html)
- [Aider: In-chat commands](https://aider.chat/docs/usage/commands.html)
- [Python Downloads for Windows](https://www.python.org/downloads/windows/)
- [Git for Windows](https://git-scm.com/downloads/win)

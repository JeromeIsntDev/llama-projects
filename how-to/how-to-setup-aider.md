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

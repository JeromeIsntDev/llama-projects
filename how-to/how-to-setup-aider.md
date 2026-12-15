# Using Aider with llama.cpp

A step-by-step guide to coding with a local AI model on your own Windows PC.

## Contents
1. [About This Guide](#1-about-this-guide)
2. [Words to Know](#2-words-to-know)
3. [Prerequisites](#3-prerequisites)
4. [Before You Start](#4-before-you-start)
5. [Installation](#5-installation)
6. [Setting Up a Project](#6-setting-up-a-project)
7. [Configuration Files](#7-configuration-files)
8. [First Run](#8-first-run)
9. [Aider Commands](#9-aider-commands)
10. [Updating Aider](#10-updating-aider)
11. [Troubleshooting](#11-troubleshooting)
12. [Additional Resources](#12-additional-resources)

---

## 1. About This Guide
- This is an informal guide for **first-time setup** only.
- It continues from the [llama.cpp setup guide](how-to-setup-llama.md).
  Finish that guide first.
- Follow the sections **in order**.
- When you are done, you start aider by typing `aider` in a terminal.

---

## 2. Words to Know

| Word | Meaning |
|---|---|
| **Aider** | A program that lets an AI model read and edit the code in your project. |
| **Git** | A program that saves versions of your files. Aider needs it. |
| **Repository (repo)** | A project folder that Git is tracking. |
| **Commit** | A saved version of your files in Git. |
| **API** | The way one program talks to another. Aider talks to llama.cpp through its API. |
| **Model name** | The exact name llama.cpp uses for a model, like `gpt-oss`. |
| **YAML / JSON** | Simple text formats for settings files. Files end in `.yml` or `.json`. |

---

## 3. Prerequisites
- Everything from the [llama.cpp guide](how-to-setup-llama.md#3-prerequisites).
- llama.cpp working, and `start-llama.bat` made
  ([Section 9](how-to-setup-llama.md#9-configuration-the-quickstart-file) of that guide).
- At least one model downloaded.
- **Git.** See [Step 5.1](#step-51-install-git).

> **Recommended:** set up `models.ini`
> ([Section 13](how-to-setup-llama.md#13-optional-model-presets-modelsini) of the llama.cpp guide).
> It gives your models short names, which are much easier to type in aider.

> You do **not** need to install Python yourself.
> The aider installer gets its own copy if needed.

> **Pick a model that is good at coding.** Aider works best with bigger models.
> Very small models (1B to 4B) often fail to edit files correctly.

---

## 4. Before You Start

### Step 4.1: Start llama.cpp
1. Double-click `start-llama.bat`.
2. Wait for `listening on` to appear.
3. Leave this window open the whole time you use aider.

### Step 4.2: Find your model name
Aider needs the **exact** name of your model.

1. Open any web browser.
2. Go to **http://127.0.0.1:9931/v1/models**.
3. Find the `"id"` lines. They look like one of these:

   | Your setup | What the `"id"` looks like |
   |---|---|
   | With `models.ini` | `"id": "gpt-oss"` (the name in `[ ]`) |
   | Without `models.ini` | `"id": "unsloth/gpt-oss-20b-GGUF:Q4_K_M"` |

4. Write down the name of each model you want to use in aider.

> **Your browser may show a "Pretty-print" box.** Tick it to make the page easier to read.

> **This guide uses the short names `gpt-oss` and `qwen4`** from the
> llama.cpp guide's [models.ini template](how-to-setup-llama.md#step-133-paste-the-template).
> Replace them with your own names everywhere below.

---

## 5. Installation

### Step 5.1: Install Git
1. Open PowerShell.
2. Paste this command and press `Enter`:
   ```powershell
   winget install --id Git.Git -e
   ```
3. Wait for it to finish.
4. **Close PowerShell and open a new one.**

> **Already have Git?** Type `git --version`. If it shows a version, skip this step.

### Step 5.2: Tell Git who you are
Git puts a name and email on every commit. Use your own:
```powershell
git config --global user.name "Your Name"
git config --global user.email "you@example.com"
```

> You only need to do this once per computer.

### Step 5.3: Install aider
1. Paste this command into PowerShell and press `Enter`:
   ```powershell
   powershell -ExecutionPolicy ByPass -c "irm https://aider.chat/install.ps1 | iex"
   ```
2. Wait for it to finish.
3. **Close PowerShell and open a new one.** The new window can now find `aider`.

> **What this command does:**
> - `irm` (Invoke-RestMethod) downloads the official install script.
> - `| iex` (Invoke-Expression) runs that script.
> - `-ExecutionPolicy ByPass` lets the script run in this window only.
> - The script installs aider, and Python 3.12 if needed, for your user.

> **Other ways to install** (not needed if the command above worked):
> - With Python 3.8 to 3.13 installed:
>   `python -m pip install aider-install` then `aider-install`
> - See the [aider installation guide](https://aider.chat/docs/install.html).

### Step 5.4: Check that it worked
1. In the **new** PowerShell window, paste this and press `Enter`:
   ```powershell
   aider --version
   ```
2. You should see a version number, like `aider 0.86.2`.
3. If you see an error instead, see [Troubleshooting](#11-troubleshooting).

---

## 6. Setting Up a Project
Aider works inside **one project folder** at a time.
It works on the folder your terminal is in.

### Step 6.1: Make a project folder
1. Make a new folder for your project, like `Documents\my-project`.
2. Open it in File Explorer.

### Step 6.2: Open a terminal in the project folder
Use either way:
- Right-click on an empty space in the folder → **Open in Terminal**.
- Or click the address bar at the top, type `powershell` and press `Enter`.

The terminal opens **inside** that folder. You will start aider from here.

> **Check you are in the right folder.** The line before your cursor shows it:
> ```
> PS C:\Users\<YOURUSER>\Documents\my-project>
> ```

> **Use VS Code?** Open the project folder, then open its built-in terminal
> (**Terminal** → **New Terminal**). It starts in the project folder too.

### Step 6.3: Turn the folder into a Git repository
Paste this into the terminal and press `Enter`:
```powershell
git init
```

> **What this command does:**
> - `git init` tells Git to start tracking this folder.
> - It creates a hidden `.git` folder. Do not delete it.

> **Already have a project in Git?** Skip this step. Use that folder instead.

---

## 7. Configuration Files
These files tell aider how to reach llama.cpp, which model to use, and how to behave.
Put **all of them** in your project folder.
Aider reads them every time it starts, so you only type `aider`.

> **Make each file the same way as `start-llama.bat`:**
> right-click → **New** → **Text Document**, then rename it.
> Replace the `.txt` part completely.
> Can't see `.txt`? See [Step 4.2](how-to-setup-llama.md#step-42-turn-on-file-extensions)
> of the llama.cpp guide.

> Files that start with a dot (like `.aider.conf.yml`) are normal files.
> Windows may ask you to confirm the name. Click **Yes**.

### Step 7.1: CONVENTIONS.md
Rules for the AI to follow in this project. Write them in plain English.

**Example** (for a C++ project, change it to suit yours):
```markdown
- C++11 minimum
- Follow existing naming: PascalCase types, camelCase functions, m_ member prefix
- Keep headers lightweight; forward-declare where possible
- Do NOT output any thinking, reasoning, or explanation steps
- If you are unsure, state that directly without reasoning
- Do NOT do any git actions without asking
```

> Short, clear rules work best. Local models forget long lists.

### Step 7.2: .aider.conf.yml
The main settings file. It connects aider to llama.cpp.
```yaml
openai-api-base: http://127.0.0.1:9931/v1
openai-api-key: sk-local
model: openai/gpt-oss

alias:
  - "gpt:openai/gpt-oss"
  - "qwen:openai/qwen4"

read: CONVENTIONS.md
auto-commits: false
dark-mode: true
```

> **What these lines do:**
> - `openai-api-base` tells aider where llama.cpp is.
>   The port `9931` must match `--port` in your `start-llama.bat`.
> - `openai-api-key` is required by aider, but llama.cpp does not check it.
>   Any text works. If you use `--api-key` in `start-llama.bat`, put the same key here.
> - `model` is the model aider uses when it starts.
>   It is `openai/` followed by your model name from [Step 4.2](#step-42-find-your-model-name).
>   `openai/` means "talk to an OpenAI-style API", which llama.cpp provides.
> - `alias` gives each model a nickname, so you can switch models quickly
>   (see [Step 8.4](#step-84-switch-models)). The format is `"nickname:model"`.
> - `read: CONVENTIONS.md` loads your rules every time. The AI can read them but not change them.
> - `auto-commits: false` stops aider from making Git commits on its own.
>   You decide when to save a version.
> - `dark-mode: true` uses colors that are easy to read in a dark terminal.

> **Not using `models.ini`?** Use the full name, like
> `model: openai/unsloth/gpt-oss-20b-GGUF:Q4_K_M`.

> **YAML is picky about spaces.** Use spaces, not `Tab`.
> The `- ` lines under `alias:` start with two spaces.

### Step 7.3: .aider.model.settings.yml
How aider should use each model. Add one block per model.
The `name` must match the names in `.aider.conf.yml` **exactly**, including `openai/`.
```yaml
- name: openai/gpt-oss
  edit_format: diff
  use_repo_map: true
  use_temperature: 1.0
  system_prompt_prefix: "You are an expert C++ developer. Be concise."

- name: openai/qwen4
  edit_format: diff
  use_repo_map: true
  use_temperature: 0.6
  system_prompt_prefix: "You are an expert C++ developer. Be concise."
```

> **What these lines do:**
> - `edit_format: diff` makes the AI send only the changed lines. This is faster.
>   If edits keep failing, change it to `whole` (sends the whole file).
> - `use_repo_map: true` gives the AI a short map of your whole project.
>   This helps it find the right files and functions.
> - `use_temperature` sets the temperature. Higher = more random.
>   This **replaces** `temp` from your `models.ini` or `--temp` from `start-llama.bat`.
>   Use the same value, so both agree.
> - `system_prompt_prefix` is added to the start of every request.
>   Describe the expert you want the AI to be.

### Step 7.4: .aider.model.metadata.json
Tells aider how much text each model can handle.
Use the same names as in [Step 7.3](#step-73-aidermodelsettingsyml).
```json
{
  "openai/gpt-oss": {
    "max_input_tokens": 65536,
    "max_output_tokens": 8192,
    "input_cost_per_token": 0,
    "output_cost_per_token": 0,
    "litellm_provider": "openai",
    "mode": "chat"
  },
  "openai/qwen4": {
    "max_input_tokens": 65536,
    "max_output_tokens": 8192,
    "input_cost_per_token": 0,
    "output_cost_per_token": 0,
    "litellm_provider": "openai",
    "mode": "chat"
  }
}
```

> **What these lines do:**
> - `max_input_tokens` must match the context size in llama.cpp:
>   `c` in `models.ini`, or `--ctx-size` in `start-llama.bat`.
>   The templates use `65536` (Template A) or `8192` (Template B).
> - `max_output_tokens` is the longest reply aider expects.
>   Keep it well below `max_input_tokens` (for `8192`, try `2048`).
> - The cost lines are `0`, because your local model is free.
> - Leave `litellm_provider` and `mode` as they are.

> **JSON is strict.** Every `"` and `,` matters.
> There is a comma **between** model blocks, but **not** after the last one.

### Step 7.5: Check your project folder
Your project folder should now look like this:
```
my-project\
    .git\
    .aider.conf.yml
    .aider.model.metadata.json
    .aider.model.settings.yml
    CONVENTIONS.md
```

> **Want these settings in every project?** Put the three `.aider` files in your home
> folder (`C:\Users\<YOURUSER>`) instead. Aider checks there too.
> Settings in a project folder win over the home folder.

---

## 8. First Run

### Step 8.1: Start aider
1. Make sure `start-llama.bat` is running ([Step 4.1](#step-41-start-llamacpp)).
2. Open a terminal in your project folder ([Step 6.2](#step-62-open-a-terminal-in-the-project-folder)).
3. Type this and press `Enter`:
   ```powershell
   aider
   ```
4. Aider may ask a few yes/no questions the first time.
   Read each one. Type `y` or `n` and press `Enter`.
5. Wait until you see a prompt like this:
   ```
   >
   ```

> **Aider asks to add `.aider*` to `.gitignore`?** Say `y`.
> This stops Git from saving aider's chat history and settings with your code.

### Step 8.2: Ask your first question
1. Type this and press `Enter`:
   ```
   /ask What can you help me with?
   ```
2. The model loads. The first reply can take a while.
3. Go to the llama.cpp window. You should see lines like:
   ```
   slot print_timing: id  0 | task 0 | prompt processing, n_tokens = 313, ...
   ```
4. If you see them, aider is talking to llama.cpp.

### Step 8.3: Make your first edit
1. Add a file to the chat:
   ```
   /add main.cpp
   ```
   If the file does not exist, aider offers to create it.
2. Type what you want, in plain English. Example:
   ```
   Write a program that prints Hello, World!
   ```
3. Aider shows the changes and saves them to the file.
4. Check the changes. You can see them with:
   ```
   /diff
   ```

### Step 8.4: Switch models
Use the nicknames from `alias` in [Step 7.2](#step-72-aiderconfyml).

- **While aider is running**, type:
  ```
  /model qwen
  ```
- **When starting aider**, type:
  ```powershell
  aider --model qwen
  ```

> If you set `--models-max 1` in llama.cpp, switching unloads the old model
> and loads the new one. The next reply is slower while it loads.

### Step 8.5: Stop aider
1. Type `/exit` and press `Enter`.
2. Close the llama.cpp window when you are done, to free memory.

---

## 9. Aider Commands
Type these at the aider prompt.

| Command | What it does |
|---|---|
| `/add main.cpp` | Add a file the AI may **edit**. |
| `/read-only notes.md` | Add a file the AI may **read but not edit**. |
| `/drop main.cpp` | Remove a file from the chat. |
| `/ask How does this work?` | Ask a question. No files are changed. |
| `/diff` | Show the changes since the last message. |
| `/commit` | Save all changes as a Git commit. |
| `/undo` | Undo the last commit **made by aider**. |
| `/clear` | Forget the chat so far. Files stay added. |
| `/tokens` | Show how much of the context is used. |
| `/model qwen` | Switch to another model (a nickname or a full name). |
| `/help` | Show all commands. |
| `/exit` | Close aider. |

> **Add only the files you need.** Every added file uses context.
> Too many files fill the model's memory and make replies slow or wrong.

> **`/undo` and `auto-commits: false`:** `/undo` only undoes commits aider made.
> With `auto-commits: false`, aider makes no commits, so `/undo` does nothing.
> To throw away changes to a file, run `git restore main.cpp` in the terminal.
> Run `/commit` after each change you want to keep.

---

## 10. Updating Aider
1. Paste the install command into PowerShell again and press `Enter`:
   ```powershell
   powershell -ExecutionPolicy ByPass -c "irm https://aider.chat/install.ps1 | iex"
   ```
2. Check the version with `aider --version`.

> Your project and configuration files are not touched.

---

## 11. Troubleshooting

| Problem | Fix |
|---|---|
| `aider` is not recognized | Reopen the terminal. Still fails? Redo [Step 5.3][t-53]. |
| `git` is not recognized | Reopen the terminal. Still fails? Redo [Step 5.1][t-51]. |
| Aider asks which model or API key to use | It cannot find `.aider.conf.yml`. Start aider in the project folder. See [Step 6.2][t-62]. |
| Connection refused / connection error | `start-llama.bat` is not running, or the port is wrong. See [Step 4.1][t-41]. |
| Model not found | The name is wrong. Copy it again from [Step 4.2][t-42]. Remember `openai/`. |
| "Unknown context window size" warning | The name in `.aider.model.metadata.json` does not match. See [Step 7.4][t-74]. |
| Edits fail to apply ("SEARCH/REPLACE" errors) | Change to `edit_format: whole`. See [Step 7.3][t-73]. Or use a bigger model. |
| `<think>` text shows up in replies | Add `reasoning_tag: think` to that model in [Step 7.3][t-73]. |
| Replies cut off or "context window" errors | Drop files with `/drop`, or `/clear`. Or raise the context size. |
| Replies are very slow | See [Section 10][t-l10] and [Section 11][t-l11] of the llama.cpp guide. |
| "Not a git repository" | Run `git init` in the project folder. See [Step 6.3][t-63]. |
| YAML or JSON error when starting | Check spaces (YAML) or commas and quotes (JSON). See [Section 7][t-7]. |

[t-53]: #step-53-install-aider
[t-51]: #step-51-install-git
[t-62]: #step-62-open-a-terminal-in-the-project-folder
[t-41]: #step-41-start-llamacpp
[t-42]: #step-42-find-your-model-name
[t-74]: #step-74-aidermodelmetadatajson
[t-73]: #step-73-aidermodelsettingsyml
[t-63]: #step-63-turn-the-folder-into-a-git-repository
[t-7]: #7-configuration-files
[t-l10]: how-to-setup-llama.md#10-tuning-for-weaker-computers
[t-l11]: how-to-setup-llama.md#11-benchmarking

---

## 12. Additional Resources
- [Aider Documentation](https://aider.chat/docs/)
- [Aider Installation Guide](https://aider.chat/docs/install.html)
- [Aider with OpenAI-compatible APIs](https://aider.chat/docs/llms/openai-compat.html)
- [Aider configuration file (.aider.conf.yml)](https://aider.chat/docs/config/aider_conf.html)
- [Aider in-chat commands](https://aider.chat/docs/usage/commands.html)
- [Aider advanced model settings](https://aider.chat/docs/config/adv-model-settings.html)
- [llama.cpp setup guide (this repo)](how-to-setup-llama.md)
- [Common llama.cpp flags (this repo)](llama_flags.md)

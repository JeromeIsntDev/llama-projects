# Using Aider with Llama.cpp

This guide explains how to use Aider with your llama.cpp setup. It covers installation, configuration and usage.

## Prerequisites
- Completed Section 1 (llama.cpp setup)
- `start-llama.bat` working properly
- Python 3.9 to 3.12 installed
- Git installed

## Installation

### Installing Aider
Aider can be installed using either:
1. **Option A** (`aider-install`): Recommended for most users (works with Python 3.8-3.13)
   ```bat
   python -m pip install aider-install
   aider-install
   ```

2. **Option B** (direct pip): For Python 3.9-3.12 only
   ```bat
   python -m pip install -U --upgrade-strategy only-if-needed aider-chat
   ```

Verify installation:
```bat
aider --version
```

## Configuration

### Project Setup
Create a Git repository for your project:
```bat
git init
```

### Required Files

#### CONVENTIONS.md
Define coding conventions:
```markdown
- C++11 minimum
- Follow existing naming: PascalCase types, camelCase functions, m_ member prefix
- Keep headers lightweight; forward-declare where possible
- Do NOT output any thinking, reasoning, or explanation steps
- If you are unsure, state that directly without reasoning
- Do NOT do any git actions without asking
```

#### .aider.conf.yml
```yaml
read: CONVENTIONS.md
auto-commits: false
dark-mode: true
```

#### .aider.model.settings.yml
```yaml
- name: openai/gpt-oss
  edit_format: diff
  use_temperature: 0.6
  system_prompt_prefix: "You are an expert in C++ (from C++11 to C++23) and a game engine developer. Be concise."
```

#### .aider.model.metadata.json
```json
{
  "openai/gpt-oss": {
    "max_input_tokens": 65536,
    "max_output_tokens": 8192,
    "input_cost_per_token": 0,
    "output_cost_per_token": 0,
    "litellm_provider": "openai",
    "mode": "chat"
  }
}
```

## Usage

### Start Aider
Run the Aider quickstart script:
```bat
start-aider.bat
```

Or specify a model:
```bat
start-aider.bat qwen3.6
```

### Aider Commands
- `/add main.cpp` - Add file for editing
- `/read notes.md` - Read file without editing
- `/drop main.cpp` - Remove file from session
- `/ask How does this work?` - Ask question without editing
- `/undo` - Undo last change
- `/clear` - Clear conversation history
- `/commit` - Save changes to Git
- `/model openai/gpt-oss` - Switch models
- `/help` - Show all commands

## Troubleshooting

| Issue | Solution |
|---|---|
| `python` not recognized | Reinstall Python with PATH added |
| `aider` not recognized | Restart Command Prompt |
| `model '...' not found` | Check model name from http://127.0.0.1:9931/v1/models |
| Connection refused | Ensure `start-llama.bat` is running |
| "SEARCH/REPLACE block failed" | Change to `edit_format: whole` in settings |

## Additional Resources
- [Aider Documentation](https://aider.chat)
- [Aider Installation Guide](https://aider.chat/docs/install.html)

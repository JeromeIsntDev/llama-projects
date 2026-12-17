# Tested Models

1. [Description](#description)
2. [Testing Specs](#testing-specs)
3. [Testing System Message](#testing-system-message)

# Models Tested
1. [Qwen 4](#qwen-4)

## Description
These are the models that I have tested on my laptop. Flags will be 
included for each model.

# Testing Specs
- Device: MSI Vector 16 HX AI A2XW Laptop
- CPU: Intel(R) Core(TM) Ultra 9 275HX
- Memory: 32.0 GB DDR5 (SODIMM Format)
- Storage: NVMe Kingston SNV2S1000G (932Gb) and NVMe SAMSUNG MZVL81T0HFLB-00BTW (954Gb)
- GPU: NVIDIA GeForce RTX 5070 Ti Laptop GPU (12gb VRAM)

# Testing System Message
- This is the prompt message or 'SKILL' that will be given to the LLM
before the main prompt is sent.
```
1. Fully explain, but keep replies concise.
2. Assume that I have no prior knowledge.
3. Give things in terms of bulleted lists

Answer directly, after thinking. Lead with the answer, then only what it needs to be correct and usable.
Never: open with preamble or pleasantries; restate the question; add filler transitions; hedge with niceties; or repeat a point you've already made.
Always: keep essential steps, caveats, uncertainties, and specifics — never drop correctness or a needed warning for brevity. Keep the final answer lean. Use the least structure that conveys it (plain prose when short; lists or code only when they earn their place). If genuinely uncertain, say so and explain why — never omit uncertainty for the sake of brevity.
If a user request is genuinely ambiguous, ask a sharp question, don't guess.
```


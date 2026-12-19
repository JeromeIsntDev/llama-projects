# Tested Models

## Description
These are the models that I have tested on my laptop. Each model's 
section will include the variants of each model along with my 
recommended flags. The recommendations are based of my device 
and may not work for yours. As mentioned in the [llama guide](how-to-setup-llama.md)
you may want to try lower quantized models in order to get more 
performant results. 

1. [Device Specs](#device-specs)
2. [Testing System Message](#testing-system-message)
3. [Qwen 4](#qwen-4)

# Device Specs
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

# Qwen 4
Qwen 4 is an LLM developed by Alibaba. It is a well-received model by the 
general public and as far as I know, the most popular one as well. 


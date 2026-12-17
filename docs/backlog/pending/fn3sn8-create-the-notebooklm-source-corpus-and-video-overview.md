---
title: Create the NotebookLM source corpus and video overview
priority: p3
section: stylekit
topics:
    - docs
    - video
    - notebooklm
---
Build a grounded source corpus for Gemini Notebook (NotebookLM) with `notebook-source-writer`, then generate the video overview.

Planned corpus under `docs/learning/stylekit/`:
- `00-overview.md`: house Go style as a build gate and the ideas worth a video.
- `01-stylekit-checks.md`: the anonymous-struct and const-declaration checks and how a consumer runs the gate.
- `PROMPTS.md`: upload order, video/audio prompts, study questions and verification checks.

Video ideas:
- "Style as a build gate: how stylekit enforces house conventions"

Acceptance: `scripts/check_corpus.py docs/learning/stylekit --repo .` passes, `PROMPTS.md` has video and audio prompts, and the generated video overview is reviewed for citations, grounded numbers and code references.
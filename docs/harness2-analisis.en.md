[Español](harness2-analisis.md) · **English**

# Harness² — analysis and harvested ideas

Source: https://github.com/google-research/harness2 (Apache 2.0; not an officially supported Google product). Observation fork; nothing installed or run.

Harness² improves the system around the model — system prompt, guardrails, memory, tool guidance, subagents, skills, scripts, and plugins — without touching weights, through a Propose–Probe–Compose cycle: propose edits, probe them on the same task, and compose from behavioral contrasts, keeping evidence-supported lessons for future tasks.

Applicable ideas with our own code: probe every method improvement against the previous form before adopting it; an evidence-backed lessons registry separate from current rules; an 8-component checklist for diagnosing failures; an explicit iteration budget by mission size; parallel to explore and sequential to refine; and guardrails never self-edited without a distinct verifier. Main risk: every probe costs quota, so the budget is declared up front.

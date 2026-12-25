# Idea Pocket · AICOLLABORATION-233

2026-12-17 · Spec rev 2 · disposable tests only. No user chats, existing Ideas or production grants were imported. This is a same-day cold-session test, not a longitudinal study.

## Reproduce

On Windows with Go 1.26.8, Docker Linux containers and Node 26, use a temporary directory with node-llama-cpp 3.22.4 and CPU bindings. Place the official Qwen3-4B-Q4_K_M.gguf there as qwen.gguf. The tested SHA-256 was 7485fe6f11af29433bc51cab58009521f205840f5b4ae3a32fa7f92e8534fdf5. In a separate local Ollama 0.40.23 instance bound to 127.0.0.1:18673 create ip233 using a Modelfile with FROM ./qwen.gguf. No cloud inference is required.

Set WITCHUP_TEST_REMOTE=1, WITCHUP_TEST_HUB_ROOT to this checkout, and WITCHUP_IDEA_TRIAL to the absolute temporary directory. Set WITCHUP_IDEA_SAVE_SUGGESTION=1 to explicitly exercise test write-back. Run `go test ./cmd/witchup -run '^TestRemoteWindows$' -v -count=1` in Witchup-Client. The test builds Witchup CLI and the Hub fixture, provisions a disposable Windows profile and PostgreSQL 17 container and invokes Witchup-Client `scripts/idea-trial.mjs`. Never run the script against a personal profile. Without the trial directory the ordinary suite does not infer a live model pass.

## Results

- T1. TestOwnerSessions and the Windows CLI exercise capture, rename, search, archive and recovery. The Hub browser journey creates a record at 390 and 1280 px, adds a resume point, compares history and downloads v2. Both entries use one workspace ID. Migration 57 retained a sample row through a separate PostgreSQL restart and refused a destructive downgrade.
- T2. Fixture A saved one anonymized initial question and six attributed notes via CLI. B had no A chat. The only user message was “继续聊 Idea Pocket”. A generic system instruction described how to recover a discussion, without the case facts. Ollama chose find_idea, whose adapter called idea_search and idea_brief through the real CLI. The test driver explicitly saved the response as an AI suggestion in v8, verified the contribution, v7 decision source and eight events. A separate node-llama-cpp session read only the v7 Markdown plus the same task and generic guidance. No offline write-back occurred. Both tools used the same weights and CPU, so this does not establish cross-model reliability.
- T3. TestNoDistortion checks three summary corrections and withdrawal. Unsupported decisions remain candidates. TestOwnerSessions exercises stale versions, rollback on event failure and historical reads. The browser fixture checks retained drafts and safe Markdown.
- T4. TestOwnerSessions uses an A-only read grant while the owner adds B, adds a B-only source and unlinks B. It checks projectless, B, A+B, A, archived history, project search, exports and hidden references. Other-workspace lookup fails. TestRemoteWindows drops the first committed capture response, reconciles the event ID, retries the original key, checks stale version rejection and verifies revocation.
- T5. Run npm run check and then WITCHUP_IDEA_TEST=1 with node apps/web/test/home.browser.mjs for the simulated error paths. Chrome CI uses the isolated Hub for the primary mobile-width and desktop flows. These are browser viewports, not physical phones.

## Fidelity and baseline

The first, loosely prompted run took 9.825 s online and 9.965 s offline. Both omitted the website case. Online also confused the MVP decision with starting experiments. These outputs failed the human review of content despite a working transport. The Skill now asks for an explicit pass over all six sections before suggesting anything. Two fresh runs then preserved the facts. Automated keyword checks supplement semantic review.

In the final run the online response recovered the zero-ticket website, the change in direction after iteration, the unresolved Experiment question, the decision to start with MVP, the risk of drift and the question of how to measure recovery. It proposed measuring accuracy and relevance alongside user feedback. The offline answer kept the same distinctions and proposed comparing repeated summaries against the original. It phrased motivation as the original question.

Final measured times were 19.951 s online including search and 16.385 s offline including local model loading. Fixture capture took 226 ms for seven writes. The final session needed zero additional background messages and zero user corrections. One recovery-instruction revision followed the initial failure. Human drafting effort and long-term maintenance cost remain unmeasured. Manual work in this fixture is selecting six short excerpts and reviewing one suggested addition. No improvement percentage is inferred.

Residual risks include variation by model, ambiguity between same-name records and private prose that automatic marker filtering cannot recognize. Review exports before sharing. Neither this run nor a merge changes an installed client or deploys the Hub.

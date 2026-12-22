# 000_2 — PUTATIVE standard protocol for LLM feeding

This folder defines the shared protocol for the LLM runs `002`–`004`. The protocol makes those runs comparable with each other and with the code baseline `001`. The parent benchmark is `000_1-BENCHMARKING-THE-FOUR`.

Status: **putative**. No protocol version is fixed. The current draft is [`PROTOCOLS/v0.1-draft/Protocol-for-LLM-Feed-v0.1.6.md`](PROTOCOLS/v0.1-draft/Protocol-for-LLM-Feed-v0.1.6.md) (2026-12-17).

## Layout

```
000_2-PUTATIVE--standard-protocol-for-LLM-Feeding/
├── README.md                              (this file)
├── REFERENCES-of-LLM-based-pdf-parser/    prior research and program survey
├── PROTOCOLS/                             one directory per protocol version
│   └── v0.1-draft/                        protocol texts v0.1.1–v0.1.6 and the decision record
├── PROMPT-LOOP/                           p001–p009 evaluated; p010 and p011 run on 1–2 papers (loop paused)
├── OUTPUT-FORMAT/                         examples of the output forms (form B chosen, D16)
└── SCRIPTS-without-LLM/                   crop and check scripts that call no model (issue #33)
```

## Order of work

```
REFERENCES survey ──► PROTOCOLS/v0.1 fixed ──► 002 / 003 / 004 runs ──► 000_1 comparison
   (prerequisite)        (input, prompt,          (two arms each)          (rubric, verdict)
                          output schema, arms)
```

## Decision record

| Date | Decision | Status |
|---|---|---|
| 2026-12-14 | Benchmark scope is limited to `000_1`–`004`. | Confirmed (user) |
| 2026-12-14 | The prior research and program survey must precede the protocol definition. Its output goes in `REFERENCES-of-LLM-based-pdf-parser/`. | Confirmed (user) |
| 2026-12-14 | Each LLM is run in two arms: **native-only** (the model reads the PDF directly; code-based extractors are forbidden) and **tool-allowed** (the agent selects its own tools). | Provisionally accepted (user). The user stated that the arm design still needs consideration. Arm definitions and enforcement are open. |
| 2026-12-14 | Protocols are versioned as separate directories under `PROTOCOLS/`. | Confirmed (user) |

## Current evidence

The [survey](REFERENCES-of-LLM-based-pdf-parser/README.md) contains 87 entries across five categories. The reported claims remain unverified. The [prompt loop](PROMPT-LOOP/STATUS-2026-12-15.md) remains paused. [p009](PROMPT-LOOP/FINAL-PROMPT-p009.md) was evaluated against v0.1.5 with additional rules. [p010](PROMPT-LOOP/prompts/p010-base.md) and [p011](PROMPT-LOOP/prompts/p011-base.md) embed v0.1.6. They were run on one and two papers, not on all six. The [history of decisions and experiments](../LLM-parser-decisions-and-experiments-history.md) gives the sequence, the results and their limits. Keep papers, inputs and outputs local.

## Open items

- The arm definitions: how to enforce and audit native-only runs in each CLI (Codex, Claude Code, Antigravity).
- The input set: whether to use the same 7 PDFs as `001`.
- The relationship between D16 and the app’s result and export layouts remains open in [#18](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/18).
- The evaluation rubric (owned by `000_1`).

## Session snapshot — 2026-12-14 (Korean, preserved as given)

The user asked to keep this status note in this README. The pasted copy had truncated fragments. These fragments were restored from the original session message. The content is otherwise unchanged. Some statements are now out of date; for example, the `000_2` folder now exists. The decision record above takes precedence.

> Scope를 `000_1`–`004` benchmark folder 안으로 한정합니다. Design handoff 작업은 이번 session에서 진행하지 않습니다.
>
> **현재 상태**
>
> ```
> testdata/local/inbox (7 PDFs, 221 p, read-only)
>         │
>         ├─► 001 code baseline ........ DONE  (opendataloader-pdf, 7/7 "PASS")
>         ├─► 000_2 feeding protocol ... EMPTY (folder 없음)
>         ├─► 002 Codex / gpt-6.1-terra ── ┐
>         ├─► 003 Claude / sonnet-5-5 ──── ┼─ NOT STARTED (000_2에 의존)
>         └─► 004 Agy / gemini-4-neon ──── ┘
>                          │
>                          ▼
>         000_1 총괄: rubric + 결론 ...... hypotheses만 있음
> ```
>
> **`001` baseline에서 확인한 점** (`out/test_report.md` 기준)
> - 여기서 `PASS`는 extraction이 완료되었다는 뜻이고 품질을 보장하지 않습니다. 7개 PDF 모두 Tier 1에서 성공했습니다.
> - Heading level이 semantic hierarchy가 아니라 layout 기준으로 붙습니다. 예를 들어 Nat Genet review에서 "Check for updates"가 `######`로 나옵니다.
> - bioRxiv preprint(`2026.11.19.767919v1`)에서는 line number가 `- 1`, `- 2` 형태의 list item으로 섞여 들어갔습니다.
> - Figure 1 caption을 pattern으로 찾지 못했습니다(`no match found`).
> - 이 결과는 `000_1`에 적어 두신 관찰("위계 없음")과 일치합니다. 다만 아직 1개 tool, 7개 PDF의 excerpt 수준 관찰입니다.
>
> **다음 단계 제안**
>
> `002`–`004`를 비교 가능하게 하려면 `000_2` protocol을 먼저 고정해야 합니다. Protocol에는 input, prompt, output tar schema, run condition이 들어갑니다. 그중 결과 해석을 가장 크게 좌우하는 결정이 하나 있습니다.
>
> Codex, Claude Code, Antigravity는 agentic CLI입니다. 막지 않으면 이 도구들은 스스로 `pdftotext`나 `pypdf`를 실행할 수 있습니다. 그렇게 되면 hypothesis 1("LLM 내장 PDF parser + OCR이 java + python 방식보다 낫다")을 검증할 수 없게 됩니다.
>
> **Question:** `000_2` protocol에서 LLM의 code-based extractor 사용을 어떻게 다룰까요?
>
> 1. **금지 (Recommended):** PDF를 model에 직접 attach해서 native PDF/vision으로만 읽게 합니다. Shell extraction tool은 금지하고 run log로 위반 여부를 확인합니다. Hypothesis 1을 가장 직접적으로 검증하는 설정입니다.
> 2. **허용:** Agent가 도구를 자유롭게 선택합니다. 실제 사용 조건에는 가깝지만, 결과를 "LLM 자체 성능"으로 해석할 수 없습니다.
> 3. **두 arm으로 분리:** 각 model을 native-only와 tool-allowed 조건으로 모두 실행합니다. 정보량은 가장 많지만 token cost가 약 2배입니다.
>
> **User response (2026-12-14):** 이 문제도 더 고민해야 하지만, option 3(두 arm 분리)은 실행해 보아야 한다. 그보다 선행 연구와 program 조사가 먼저다.

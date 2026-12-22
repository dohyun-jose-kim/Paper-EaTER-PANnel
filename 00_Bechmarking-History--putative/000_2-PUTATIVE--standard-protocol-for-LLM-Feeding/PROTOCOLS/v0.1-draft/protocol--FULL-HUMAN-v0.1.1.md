# Semantic-First Scientific PDF Parsing Framework

## 1. Project Objective

### 설명
**이 프로젝트의 목적**은 scientific paper의 PDF를 **Semantically Structured Markdown Format**으로 변환하는 framework를 설계하고 구현하는 것이다.

이를 위해서, 원문 논문의 편집된 physical layout에 의한 업치락 뒤치락 거리는 정보 순서가 아니라, 의미단위의 덩어리를 하나로 유지 하는것이 중요하다 

기존의 단순한 PDF-to-Markdown conversion과 차이점: 이 framework는 아래를 보존하는데에 그 역할이 있다.


- semantic structure
- hierarchical structure of information
- referential relationship


최종 output은 인간과 LLM 모두가 읽고 분석하기 쉬워야 하며, 원본 논문의 information integrity를 최대한 보존해야 한다.

이를 위해 다음 두 가지를 구분하여 정의한다.
### 구조 
- **What to Produce:** 최종 Markdown의 구조, format, specification
### 방법론
- **How to Achieve:** LLM, physical parser, OCR 등을 활용한 parsing 및 reconstruction methodology

설계 방법론의 측면에서는 
- 우선적으로 Output Specification **(구조)을 정의** 하고,
- 이후 이를 충족하기 위한 parsing **architecture와** implementation을 설계한다.

---

## 2. Core Design Philosophy (Putative)

**Fixed Global Structure + Flexible Local Structure**

모든 논문에 대해 동일한 global structure를 적용하되, 저자가 구성한 section order, subsection hierarchy, paragraph structure 및 logical flow를 유지한다.

이 framework의 목적은 출판과정에서 생긴  physical representation에 의한 constraint(page break, column break, figure placement)를 제거하고, 논문의 logical structure를 복원하는 것이다.

---

## 3. Output Structure (Putative)

최종 Markdown은 다음의 일곱 가지 top-level section으로 구성한다. 이 순서는 모든 논문에 대해 고정한다.

```
Semantically Structured Markdown
│
├── 01. Bibliographic Metadata
├── 02. Abstract
├── 03. Figures & Tables
├── 04. Main Text
├── 05. Conclusion
├── 06. References
└── 07. Supplementary Materials
```

### 3.1. Bibliographic Metadata 

논문의 identification 및 citation에 필요한 bibliographic information을 문서 최상단에 배치한다.

Metadata는 machine-readable JSON format으로 구성한다.

주요 field는 다음과 같이 제안된다 (Putative)

- Title
- Authors
- Affiliations
- Corresponding Authors
- Journal
- Publisher
- Publication Date
- Volume
- Issue
- Pages / Article Number
- DOI
- Keywords
- Article Type
- Language

원본에서 확인할 수 없는 metadata는 임의로 생성하지 않는다.

### 3.2. Abstract 

논문 전체를 대표하는 abstract를 독립적인 section으로 구성한다.

**Abstract, Summary 등 동일하거나 유사한 semantic role을 가진 다양한 heading을 인식하기 위한 Semantic Vocabulary를 정의한다.**

Structured Abstract의 경우 내부 hierarchy를 보존한다.

Semantic classification은 normalize하되 original heading과 original content는 유지한다.

### 3.2.1 Vocabulary

리뷰논문이나 다양한 논문 형식을데서 옆이나 사이에 나 본문 위 등에 vocabulary, keywords, 등등을 명시하기도한다. 없을 수도 있다.

### 3.3. Figures & Tables

논문 전체에 분산된 figure와 table을 추출하여 하나의 독립적인 top-level section으로 구성한다. 가장 중요한 것은 CAPTION 이다

각 figure와 table은 개별 subsection으로 구성한다.

```
Figures & Tables
│
├── Figure 1
│   ├── Original Figure
│   ├── Subfigure A
│   ├── Subfigure B
│   ├── Subfigure C
│   └── Original Caption
│
├── Figure 2
│   ├── Original Figure
│   └── Original Caption
│
└── Table 1
    ├── Original Table
    ├── Original Caption
    └── Footnotes
```

#### Figure Parsing (Putative)

Figure parsing에서는 다음 사항을 중요하게 고려한다.

- **전체 original figure를 이미지로 보존한다.**
- Composite figure에 포함된 개별 subfigure 를 독립적으로 extract 할 수 있는지는 테스트 한다.
- Panel identifier와 panel hierarchy를 보존한다.
- **Original caption 및 legend를 생략하거나 요약하지 않고 정확하게 extract한다.**
- 각 subfigure와 caption 내 해당 description의 mapping relationship을 보존한다.
- 본문 내 figure reference와 실제 figure의 연결 관계를 유지한다.

전체 figure와 개별 subfigure를 모두 보존하는 것이 중요하다. 전체 figure는 composite structure를 제공하며, 개별 subfigure는 독립적인 downstream analysis를 가능하게 한다.

Subfigure boundary가 불명확하거나 panel 간 관계를 확정할 수 없는 경우에는 임의로 분리하지 않고 verification 대상으로 지정한다.

#### Table Parsing (Putative)

Table은 가능한 한 structured representation으로 변환한다.

Row, column, header hierarchy, merged cell, numerical value, unit, footnote 등의 정보를 보존한다.

복잡한 table의 경우 structured representation과 original visual representation을 함께 보존할 수 있도록 설계한다.

가끔 가로 방향 Table 도 있다.

### 3.4. Main Text (Putative)

Main Text는 논문의 textual content를 중심으로 구성한다.

Introduction, Methods, Results, Discussion 등은 고정된 순서나 형식을 강제하지 않는다.

각 논문의 original section order와 subsection hierarchy를 그대로 유지한다.

```
Main Text
│
├── Introduction
├── Results
│   ├── Original Subsection 1
│   ├── Original Subsection 2
│   └── Original Subsection 3
├── Discussion
└── Materials and Methods
    ├── Original Subsection 1
    └── Original Subsection 2
```

위 hierarchy는 하나의 예시이며, 실제 structure는 원본 논문에 따라 달라진다.

#### Paragraph Integrity

Main Text reconstruction에서 가장 중요한 원칙 중 하나는 Paragraph Integrity이다.

**Figure와 table을 독립적인 section으로 이동시키면 원본 PDF에서 해당 요소가 위치했던 부분에 physical gap이 발생한다.**

**또한 page break, column break 및 기타 layout constraint에 의해 하나의 paragraph가 여러 text block으로 분리될 수 있다.**

```
Original PDF

Text Block A
     │
  Figure 1
     │
Text Block B
     │
 Page Break
     │
Text Block C

        ↓ Semantic Reconstruction

Figures & Tables
└── Figure 1

Main Text
└── Paragraph [A + B + C]
```

이러한 physical discontinuity를 제거하고, 원래 하나였던 paragraph를 하나의 완전한 Markdown paragraph로 reconstruct한다.

단순히 인접한 text block을 concatenate하는 것이 아니라, 실제 구조의 정황에 상당한 근거 기반 조립을 한다. 추가 근거로서 semantic continuity와 reading order를 고려할 수 있다. **다만 절대 금지 할 것은 내용을 reconstruct 하거나 amend 하는 것. 이것은 금지 해야 한다. 이웃(거의 이웃)한 block 전체의 조립을 위한 논거로만 쓸 수 있다.**

Paragraph reconstruction은 rewriting 또는 summarization을 의미하지 않는다. Original wording, sentence order, citation, mathematical expression 및 numerical information을 보존한다.

서로 다른 paragraph를 임의로 merge하거나 누락된 content를 추론하여 생성하지 않는다.
일부 누락보다 halucination 이 취약점이다.

### 3.5.1 Conclusion Type A  and others.

상황에 따라 

- github
- Zendo 
- hugingface
- official IDs with NCBI or GeneBank or others
- website link
- 기타 등등

### 3.5.2 Conclusion Type B
원본 논문에서 Discussion 외에 명시적으로 식별되는 conclusion이 만약 있다면, 독립적인 section으로 구성한다.

독립적인 conclusion이 존재하지 않는 경우 엄다고 해라 LLM이 논문을 요약하여 새로운 conclusion을 생성하지 않는다.

아마 Funding 이나 conflict 같은 메타정보들 이 포함된다.


### 3.6. References

논문의 bibliographic references를 독립적인 section으로 구성한다.

각 reference에 unique identifier를 부여하고, Main Text에 존재하는 in-text citation과 reference entry의 mapping relationship을 보존한다.(NOT MENDATORY SINCE IT IS A DIFFICULT TASK)

Original citation information을 임의로 수정하거나 누락된 bibliographic information을 생성하지 않는다. 없으면 없는거다. 억지 생성 금지. 

### 3.7. Supplementary Materials

Supplementary Materials 역시 독립적인 hierarchical structure로 구성한다.

이 부분은 일정 부분 형식에서의 자유도를 준다.  아래는 단순 예시 이다.
단지 유념 할 점은 별도의 pdf 로 들어올 수 있는데, 게다가 여러 pdf 가 들어올 수도 있다. 이 경우 사용자와 많이 조율 해야 한다.

혹시나 Peer review file 도 들어올 수 있는데 일단 이번 버전에선 그건 무시 한다 

```
Supplementary Materials
│
├── Supplementary Text
├── Supplementary Methods
├── Supplementary Results
├── Supplementary Figures
│   ├── Figure S1
│   └── Figure S2
├── Supplementary Tables
│   ├── Table S1
│   └── Table S2
├── Supplementary References
└── Supplementary Data
```

Supplementary Materials 내부에서도 Main Text와 Figures & Tables에 적용한 parsing principle을 동일하게 적용한다.

원본 PDF에 포함된 supplementary content와 별도의 external file로 제공되는 supplementary content를 구분한다.

접근할 수 없는 external material을 임의로 생성하지 않는다.

---

## 4. Core Design Principles (putative)

| Principle | Specification |
|---|---|
| Structural Consistency | 모든 논문에 동일한 global structure를 적용한다. |
| Semantic Normalization | 동일한 semantic role을 가진 요소를 일관되게 classify한다. |
| Hierarchical Integrity | Original section 및 subsection hierarchy를 보존한다. |
| Paragraph Integrity | Physical discontinuity에 의해 분리된 paragraph를 복원한다. |
| Object Integrity | Figure, subfigure, table 및 caption의 완전성을 보존한다. |
| Referential Integrity | Citation, reference, figure 및 table 사이의 연결 관계를 보존한다. |
| Content Fidelity | Original text, numerical value, unit, equation을 보존한다. |
| Order Preservation | 논문의 original logical order를 유지한다. |
| Source Traceability | 추출된 content와 original PDF location을 연결한다. |
| Non-hallucination | 원본에 존재하지 않는 content를 생성하지 않는다. |
| Machine Readability | LLM 및 program이 각 요소에 구조적으로 접근할 수 있도록 한다. |

---

## 5. Parsing Architecture (putative)

### Semantic-First Hybrid Architecture (putative)

이 framework 의 초기 아이디어는  순수한 LLM-based parsing이나 conventional parser-first architecture를 사용하지 않는다.

LLM의 semantic reasoning capability와 mechanical parser의 extraction capability를 결합하는 3-stage hybrid architecture를 추천한다.

특히 최초 semantic analysis를 physical parsing으로부터 독립시키는 것이 핵심이다.

```
                 Original PDF
                      │
                      ▼
      STAGE 1. Independent Semantic Analysis
                    [LLM]
                      │
                      ▼
          Semantic JSON Specification -- No content -- Only structure
                      │
              Checkpoint & Save
                      │
                      ▼
          STAGE 2. Mechanical Parsing
               [Code-based Parsers]
                      │
                      ▼
              Physical Parsed Data
                      │
                      ▼
    STAGE 3. Reconstruction & Verification
                    [LLM]
                      │
              ┌───────┴────────┐
              │ Error / Missing│
              │    Content     │
              └───────┬────────┘
                      │
          Selective Re-parsing / OCR
                      │
              Verification Loop
                      │
                      ▼
           Structured Markdown
                      │
                      ▼
         Human Verification Interface
                      │
                      ▼
              Verified Output
```

### 5.1. Stage 1 — Independent Semantic Analysis

**Role: Semantic Architect**

첫 번째 단계에서는 LLM이 original PDF를 직접 분석한다.

Conventional physical parser가 생성한 text block, layout classification, reading order 등의 결과를 사전에 제공하지 않는다.

Physical parser의 오류나 structural bias가 LLM의 최초 semantic interpretation에 영향을 주는 것을 최소화하기 위해서 이 과정을 먼저 한다.

이 단계에서 LLM이 수행하는 주요 작업은 content extraction이 아니라 **semantic planning & Structure Recognition**이다.


#### Stage 1 Output

모든 논문에 공통으로 적용되는 Global JSON Schema 가 사전에 정의되어야 좋다.

LLM은 이 schema에 따라 개별 논문에 특화된 Semantic JSON Specification을 생성한다.

Semantic JSON Specification에는 예상되는 section, subsection, figure, table, paragraph structure 및 source location 등의 정보가 포함된다.

Source location을 정확하게 식별할 수 없는 경우 uncertainty를 함께 기록한다.

Stage 1이 완료되면 결과를 저장하고 LLM execution을 종료한다.

이 결과는 Stage 2 및 Stage 3에서 활용할 독립적인 semantic blueprint가 된다.

### 5.2. Stage 2 — Mechanical Parsing (putative)

**Role: Physical Extractor**

두 번째 단계에서는 code-based PDF parser를 실행한다.

이 단계에서는 LLM이 엔진으로 기동 하지 않는다.

Stage 1에서 정의한 Semantic JSON Specification을 참고하여 필요한 extraction task를 구성할 수 있지만, physical extraction의 coverage를 불필요하게 제한하지 않는다.

주요 extraction target은 다음과 같다.

- Raw text 및 text block
- Page number 및 bounding box
- Font 및 typography information
- Raster image 및 vector graphics
- Figure region
- Table structure
- Mathematical expression
- Caption 및 footnote
- Bibliographic information
- Physical reading order

각 요소에 unique identifier를 부여하고 original source location을 보존한다.

Mechanical parser의 결과는 최종 Markdown으로 확정하지 않는다. 이후 reconstruction에 필요한 physical information을 보존하는 Intermediate Representation으로 저장한다.

특정 parser에 종속되지 않도록 modular architecture를 적용한다.

PyMuPDF, GROBID, Docling 등의 도구를 기능별 parser 후보로 고려할 수 있으며, 최종 tool selection은 별도의 evaluation을 통해 결정한다.

### 5.3. Stage 3 — Semantic Reconstruction & Verification (putative)

**Role: Semantic Assembler & Validator**

세 번째 단계에서는 LLM이 다시 개입한다.

LLM에는 세 가지 input을 제공한다.

```
Original PDF ────────────────┐
                             │
Semantic JSON Specification ─┼──► Semantic Reconstruction
                             │
Physical Parsed Data ────────┘
```

LLM은 original PDF를 다시 검토하면서 Stage 1의 semantic blueprint와 Stage 2의 physical extraction 결과를 대조한다.

이 과정에서 다음 작업을 수행한다.

- Extracted content를 semantic structure에 mapping한다.
- Section 및 subsection hierarchy를 reconstruct한다.
- Fragmented paragraph를 reconstruct한다.
- Figure, subfigure, table 및 caption을 연결한다.
- Citation 및 reference mapping을 검증한다.
- Missing content 및 duplicated content를 탐지한다.
- Reading order error를 수정한다.
- Original PDF와 reconstruction 결과를 대조한다.

#### Adaptive Re-parsing (putative)

Physical parser의 extraction 결과가 불완전한 경우 LLM은 필요한 영역에 대해서만 추가적인 tool execution을 요청한다.

```
Verification
     │
     ├── Missing Text ───────► Selective OCR
     ├── Incorrect Layout ───► Region Re-parsing
     ├── Missing Figure ─────► Image Extraction
     ├── Complex Table ──────► Table Re-parsing
     └── Panel Error ────────► Visual Analysis
                                    │
                                    ▼
                              Re-verification
```

전체 PDF를 반복적으로 parsing하는 것이 아니라, 오류가 발견된 특정 page, region 또는 object를 대상으로 재처리한다.

Stage 1의 Semantic JSON Specification 역시 절대적인 ground truth로 간주하지 않는다.

Original PDF와 대조하여 최초 semantic analysis의 오류가 확인되는 경우 specification을 수정할 수 있도록 한다. 이때 modification history를 보존한다.

최종 Markdown rendering은 가능한 한 deterministic code가 수행하도록 한다. LLM은 원문 전체를 재생성하기보다 content의 mapping, ordering, grouping 및 structural correction을 담당한다.

---

## 6. Rationale for Semantic-First Architecture (putative)

Conventional parser-first architecture에서는 LLM이 이미 physical parser에 의해 해석된 결과를 입력받는다.

이 경우 physical parser의 classification error, reading order error, missing content 등이 downstream semantic analysis에 영향을 줄 수 있다.

반면 순수한 LLM-based parsing은 전체 document의 semantic interpretation에 유리할 수 있지만, exact transcription, image extraction, numerical fidelity 및 processing cost 측면에서 한계가 발생할 수 있다.

Semantic-First Hybrid Architecture는 semantic analysis와 physical extraction의 역할을 분리한다.

| Component | Primary Responsibility |
|---|---|
| Stage 1 LLM | Independent semantic interpretation |
| Stage 2 Parsers | Mechanical content extraction |
| Stage 3 LLM | Semantic reconstruction and verification |
| Deterministic Code | Content assembly and Markdown rendering |
| Human Reviewer | Final verification and correction |

핵심은 LLM을 단순한 text generator로 사용하는 것이 아니라 **Semantic Architect, Semantic Assembler 및 Validator**로 사용하는 것이다.

---

## 7. Cost Optimization Strategy (putative)

LLM-based document processing에서 processing cost는 중요한 design constraint이다.

이 framework는 LLM이 최초 semantic planning과 최종 reconstruction에 집중하도록 설계한다.

- Stage 1에서는 전체 content를 transcription하지 않고 semantic structure를 정의한다.
- Stage 2에서는 code-based parser를 통해 bulk extraction을 수행한다.
- Stage 3에서는 가능한 한 extracted content의 identifier와 mapping information을 활용한다.
- Additional OCR 및 visual analysis는 필요한 region에 한해서 수행한다.
- Intermediate Representation과 tool execution 결과를 cache한다.
- Re-parsing 및 verification loop에 execution limit을 설정한다.
- 최종 content assembly 및 Markdown rendering은 code가 수행한다.

이러한 방식으로 LLM의 semantic reasoning capability를 활용하면서 불필요한 input/output token consumption을 줄이는 것을 목표로 한다.

실제 cost efficiency는 implementation 이후 benchmark를 통해 검증해야 한다.

---

## 8. Human-in-the-Loop Verification UI (putative)

자동 parsing 결과의 정확성을 검증하고 수정할 수 있는 Human-in-the-Loop Verification Interface를 함께 설계한다.

단순한 Markdown viewer가 아니라 original PDF와 reconstructed document 사이의 Source Traceability를 제공하는 interface를 목표로 한다.

```
┌─────────────────────────────────────────┐
│         Verification Interface          │
├───────────┬─────────────┬───────────────┤
│ Document  │ Original    │ Structured    │
│ Hierarchy │ PDF Viewer  │ Markdown      │
│           │             │               │
│ Metadata  │ Source      │ Paragraph     │
│ Abstract  │ Highlight   │ Editor        │
│ Figures   │             │               │
│ Main Text │ Bounding    │ Figure / Table│
│ References│ Box         │ Inspector     │
├───────────┴─────────────┴───────────────┤
│ Error Report | Re-parse | OCR | Validate │
└─────────────────────────────────────────┘
```

주요 기능은 다음과 같다.

- Original PDF와 Markdown의 side-by-side comparison
- Document hierarchy navigation
- Markdown element와 original PDF region의 bidirectional navigation
- Figure 및 subfigure inspection
- Caption 및 table verification
- Paragraph boundary correction
- Missing content 및 extraction error 표시
- Region-specific re-parsing
- Selective OCR execution
- Manual editing
- Modification history 및 verification status 관리

사용자가 특정 오류를 발견한 경우 전체 document를 다시 처리하지 않고 해당 region 또는 object만 수정하거나 재처리할 수 있도록 한다.

UI의 최종 목표는 parsing result를 보여주는 것이 아니라, 사용자가 parsing result의 correctness를 효율적으로 검증할 수 있도록 하는 것이다.

---
---

## 9. Final Project Definition

**A semantic-first, LLM-assisted, human-verifiable hybrid framework for reconstructing scientific PDFs into semantically structured Markdown.**

이 프로젝트는 단순한 PDF-to-Markdown converter가 아니다.

Original scientific paper의 semantic structure, hierarchical relationship, paragraph integrity, visual content 및 referential relationship을 복원하는 Semantic Document Reconstruction Framework이다.

핵심적인 설계 방향은 다음과 같다.

**LLM independently understands the document.**

**Mechanical parsers extract the content.**

**LLM reconstructs and verifies the semantic structure.**

**Humans retain the ability to inspect and correct the final output.**

이를 통해 original document의 information integrity를 보존하면서 인간과 LLM 모두가 효율적으로 활용할 수 있는 structured document representation을 구축하는 것을 최종 목표로 한다.
# 2026-12-14

## 결국 Full text Centric LLM Navifator 에 불과하지 않는가? 
결국 AI 가 pdf 를 매번 읽는다? -> 한번 읽을 때 잘 읽지 그래? --> 사람이 읽는 data 와 llm 이 읽는 data 가 같았으면 하는데? 

## 기존 방식의 약점은 당연하고, 이를 해결 하던 기존의 방법.

- 옆에 readme 에서 내 의도를 짚었다.
- Code-centric  input 의 단점도 그대로이다. 
- JoonAn의 LLM-Wiki도 실제로는 단순 txt 이상을 필요로 해요. 다만 (gist 참고) 그 필요를 package로 해결하지 않아요. Agent가 매번 PDF로 돌아가서 해결하도록 되어 있어요.
- 핵심 rule: web search를 쓰지 않아요. Wiki만 source of truth예요. 부족하면 원본 PDF를 다시 읽어요. Placeholder는 만들지 않아요. Abstract만 보고 note를 쓰지 않아요.
Note는 paper마다 하나예요. Raw text dump는 저장하지 않아요. Full text의 기준은 PDF예요.
---
## An의 방식은 txt의 결함을 알고 있어요. 그 결함을 agent의 judgment와 PDF 재방문으로 메워요. 이 비용과 오류 위험은 ingest할 때마다, query할 때마다 반복돼요.
## 사용자의 000_1 구상(한 번 충실히 읽어서 구조화된 package로 만들기)은 바로 이 workaround들을 체계화하는 위치에 있어요. 그래서 PETER-PAN package를 "Step 1 output(cleaned.txt)을 대체하는 Step 2 input"으로 정의하면 An의 pipeline과 자연스럽게 맞물려요. Benchmark에서는 앞의 표의 왼쪽 열이 그대로 package requirement가 돼요.
## 충돌하는 지점이 하나 있어요. Gist는 extraction 결과를 저장하지 말라고 해요(temporary로 ~/tmp에 두고, canonical은 PDF). Package를 보관하려면 wiki/ 밖, 예를 들어 papers/ 옆에 derived artifact로 두어야 해요. 이 위치는 나중에 정하면 되고, 지금 benchmark 정의에는 영향이 없어요.
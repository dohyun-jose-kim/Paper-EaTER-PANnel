# 일단 벤치마킹에 의해 이 PETER-PAN 의 존폐가 달려있다


# 결론

>>
> 000_1-BENCHMARKING-THE-FOUR  // 총괄한다
>
> 000_2-PUTATIVE--standard-protocol-for-LLM-Feeding
>
> 001-Brief-Test-JoonAn30-ingester // baseline for code based pdf ingester
>
> 002-Codex__gpt-6.1-terra__Medium
>
> 003-Claude__claude-sonnet-5-5__Medium
>
> 004-Agy__gemini-4-neon-medium__Medium
>
>




# 세부사항

## 초기 감상
1. 내 개인적으로 python 기반 pdf to md 가 잘 안되던데?
2. 근데 pdf 에 LLM 먹이면 잘 읽던데?
3. 내장된 OCR 이 더 나은거같은데?

## 구상
1. 그러면 한번만 llm 에게 찬찬히 먹여서 text based file 로 만든 다음에,
2. 한개의 tar (w. txt md json yaml png ..... etc )를 formatted 하게 만드는게 어떤가?
3. Format 이라는건 일반적인 서지정보랑, 논문의 figure caption 같은 것을 완전하게 보관하면서, 단락간의 이음새나 RESULTS section 내의 Section Titles 의 위계를 보전하는 md 파일같은 것이 포함된다.
4. 신뢰도 있게 한번에 하면 어떤가? 

## 발전
1. GUI 혹은 User interface 를 만드는게 어떤가? -- 대신 AI 구독은 해야하고. 예전엔 API 가 있긴 했는데, 요즘은 터미널 에다가 날리기 있으니까. APP만들고 진행 하면 되지 않나?
2. 사실 LLM-Wiki 의 Ingester(pdf input)부분도 취약해qhdlsek -- 동일한 painpoint 를 겪고 있는 것 같다.
3. 안준용 교수의 Standard pipeline 을 구했다. --> 한번 시험 해보긴 했다. Chunk 는 생각보다 잘 보존하는 것 같은데 중간중간 단락ㄱ구분이라던지, 마크다운의 '''# & ## & ### & #### ''' 같은 위계는 없다. 

## 가설 및 의견
1. LLM 내장하는 pdf parser + OCR 를 열심히 돌리면 기존에 제안된 java + python 방식보다 논문을 잘 정리할 것이다.
2. 비용-per-paper 는 더 많이 들거다. 그치만 난 어차피 내 개인이 진짜 읽은 혹은 읽을만한 논문만 넣긴 한다. // 근데 사실 weekly token 남는 날에 갱신 전날에 병렬로 돌려서 토큰 싹 녹이면 된다
3. 작은 오류가 누적되면 치명적일 수 있는데, llm 이 성능 더 좋으면 장기적으론 좋다. Garbage data in , Garbage out
4. LLM 자체는 계속해서 업데이트 되고ㅗ 성능도 나랑 관계 없이 올라갈거다. 내가 선택한 java + python 방식은 성능이 어디까지 올라가는지 업데이트가 어떤지 사실 난 잘 모른다.


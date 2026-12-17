<p align="center"><img src="assets/readme-hero.svg" alt="공공 Muse 두뇌 - Lucas Mateo Tabares Franco" width="100%"></p>

<div align="center">

# 🧠 Muse 공개 브레인

### 통제를 잃지 않고 AI 에이전트에 작업을 위임하는 검증 가능한 방법

**Lucas Mateo Tabares Franco** · Agronomist · 저자 · 검증 가능한 에이전트의 빌더

[![Licencia MIT](https://img.shields.io/badge/licencia-MIT-2ea44f?style=for-the-badge)](LICENSE)
[![Estado](https://img.shields.io/badge/estado-útil_en_observación-f59e0b?style=for-the-badge)](#veredicto-revisión-2026-12-13)
[![Método](https://img.shields.io/badge/método-productor_≠_verificador-2563eb?style=for-the-badge)](#las-10-reglas)
[![Web](https://img.shields.io/badge/web-lucasmateo.cloud-111827?style=for-the-badge)](https://lucasmateo.cloud)

<p align="center"><a href="README.md">Español</a> · <a href="README.en.md">English</a> · <a href="README.zh-CN.md">中文简体</a> · <a href="README.pt.md">Português</a> · <a href="README.fr.md">Français</a> · <a href="README.de.md">Deutsch</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.ru.md">Русский</a> · <a href="README.hi.md">हिन्दी</a></p>

[이 첫 번째 읽기](OBEDECE-PRIMERO.md) · [이름 *](#verdict-review-2026-12-13) · [어떻게 작동합니까?](#how-it-works) · [오류 및 수정](docs/errores-exitos-soluciones.md) · [제품 및 PR s](docs/productos-y-pr.md) · [동기화](SINCRONIZACION.md)

</div>

---

## 자신의 기억으로 Muse 복원하기

이 repos itory는 입니다 **아이디어 companion** 관찰 포크의 [iglm/MEIS](https://github.com/iglm/MEIS): 포크는 깨끗하고 시계를 유지; 여기에 우리 자신의 방법을 생활 그래서 누군가는 자신의 메모리를 사용하여 Muse를 복구 할 수 있습니다 계정, 기계, 또는 에이전트를 전환 할 때. 의 방법 [recuperacion/METODO-RECUPERAR-TU-MUSE.md](recuperacion/METODO-RECUPERAR-TU-MUSE.md), 분석 [recuperacion/ANALISIS-MEIS-2026-12-14.md](recuperacion/ANALISIS-MEIS-2026-12-14.md), 그리고 우리의 자신의 도구에 `recuperacion/recuperar_muse.py` (hash는, 비밀 검사 및 건조 실행 복원 계획).

---
## 이것은 무엇인가

이것은 **공공 쌍둥이 뇌** AI 대리인과 일하기를 위한 진짜 체계의. 그것은 개인 뇌와 함께 업데이트되지만, 방법, 증거, 그리고 공유 할 수있는 교훈은 여기에 게시됩니다.

| 개인 뇌 | 공개 뇌 |
|---|---|
| 전체 메모리, 내부 결정, 개인 상황 | 방법, 오류, 성공, 수정, 검증 결과 |
| 자주 묻는 질문 | MIT 라이센스 아래 읽기 |
| 진실의 조작상 근원 | Sanitized 공개 쇼케이스 및 아카이브 |

> **Go lden 규칙:** 어떤 개인, 예약, 제3자, 또는 어떤
> 여기에 입력 할 수 있습니다. 수업이 만료되지 않고도 말할 수 없는 경우
> 개인 데이터, 우리는 패턴을 말해, 데이터가 아닙니다.

> **Canonical 문:** 새로운 AI 읽기 [`OBEDECE-PRIMERO.en.md`](OBEDECE-PRIMERO.md)
> 전체에서 첫 번째, 그때 단지 화제 규칙 그것의 임무 필요; 그것은하지 않습니다
> 모든 repo를 읽으십시오. 이 repo의 또 다른 문서가 게이트를 피할 경우,
> 문과 저자의 가장 최근의 순서 승리.

## 판정 (2026-12-13 검토)

**위임 시스템은 일했습니다. 실패가 없었습니다. 아직 완전히 자동적이지 않습니다.**

2026-12-13의 공식 상태: **관측의 밑에 유용한** (이 페이지의 미터 및 결과는 날짜를 나타낸다; 그들은 재 검증 없이 서 있는 약속이 아닙니다).

- ✅ 몇몇 대리인은 평행한에 있는 제품과 검증을 배달했습니다.
- ✅ 메신저 에이전트는 우선적으로 주장하는 작업을 주장하지 않고 갔다.
- ✅ 독립적 인 verifiers는 실제 복제 및 결함을 잡았습니다.
- ⚠️ 일부 에이전트는 여전히 워커 설치 및 깨끗한 프로브가 필요합니다.
- ⚠️ Peer 검증은 역할 기반 웨이크 업이 없을 때 지연 할 수 있습니다.

## 작동 방식

전체 여행은 아래 세 가지 다이어그램에 있습니다 [작업 흐름](#-workflows); 여기에 평범한 말에 부엌입니다.

### 쉬운 말로 풀어낸 주방

| (주) | 그것은 무엇을 의미 |
|---|---|
| 🕐 **뚱 베어** | 요리에 대한 주문 대기 |
| 🔥 **난로에** | 심장부와 함께 일하는 에이전트 |
| 🔔 **인증 및 인증** | 종 아래 준비; 다른 사람은 그것을 맛 |
| ✅ **이름 *** | 완료 및 증거로 닫힘 |
| ⛔ **이름 *** | 뭔가 그것을 멈추고, 우리는 무슨 말을 |

## 10가지 규칙

1. **누구든지 approve하지 않습니다.** verifier는 항상 다른 사람입니다.
2. **Claiming은 제공되지 않습니다.** 전달 = repo rt 서버에서, 다시 읽기, 지문.
3. **연령 전의 우선** 돈 또는 기한이 지분에있을 때; 각 우선 FIFO.
4. **150 초마다 시청자** worker와 verifier를 위해.
5. **클린 프로브** 자동 대리인에게 부르기 전에: 인간적인 개입 없음.
6. **같은 날의 실시간 검증** 외부 PR를 열기 전에.
7. **쇼케이스는 실제 소스를 반영합니다.**; 그것은 결코 approves 또는 그것의 자신의 가까이에.
8. **Idle 리소스가 작업에 넣습니다.**, 또는 우리는 왜 아닙니다.
9. **외부는 당신의 자신의 이름의 밑에 행동합니다** 급행 승인, 조각을 위해 기다리십시오.
10. **모든 수업은 문서화** 오류, 루트 원인, 수정 및 증거로.

## 4가지 영구 규칙 (2026-12-13)

1. **Ubuntu에서 가장 효율적인 언어 선택.** 코딩하기 전에, 그 콘크리트 작업 (Go, Rust, Java, Java, C/C ++, Node/TypeScript, Bash/awk/jq, Python, 또 다른), 무게를 다는 속도, memory/concurrency, 배포 및 repo 생태계. 관성에 의해 Python 없음: CLIs를 위한 Go, 큰 files/JSON/CSV,queues 및 binaries; 중요한 성과를 위한 Rust; 프로젝트가 이미 그것의 생태계에 살고 있을 때 Python 또는 짧은 스크립트에는 목이 없습니다. 선택은 1 ~ 2 라인에서 정하고 동일한 사이클에서 실행됩니다. 상세 정보: [언어 선택 규칙](docs/regla-seleccion-lenguaje-ubuntu.md).
2. **아이디어 이니셔티브 + 완전한 실행.** 파일을 검토 할 때, 백업, 스크립트, 또는 진행, 제안 개선 unprompted 및, 단계가 명확하고 역동적 인 경우, 실행하고 작업을 수행하지 않고 같은 사이클에서 완료, 작업을 다시 채우거나 미성년자 세부 사항에 넣지 않고 (소비). 상세 정보: [proactivity 아이디어→action→persistence](docs/regla-proactividad-ideas-accion.md).
3. **영원한 README 기준.** 생성되거나 수정된 모든 repo는 우리의 자신의 이니셔티브에 명확하고, 완전한 README를 나릅니다: 그것은 2 3 선, 구체적인 특징, structure/flow, 청결한 보기, 날짜 상태 및 열쇠 또는 개인적인 자료 없이 개인 정보 보호에서 해결하는 무슨. 상세 정보: [README 표준](docs/regla-estandar-readme.md).
4. **뇌의 지속적 지속성.** Valuable 아이디어, 기술 또는 언어 결정, 및 완성 된 실행은 memory/brain 및 큐에 기록되며, 개인 데이터 또는 자격이 없으므로 세션과 체크를 통해 연속성을 유지하십시오.

## 이 방법이 이미 낸 결과 (2026-12-11 기준, 2026-12-13 검토)

| (주) | 제품정보 |
|---|---|
| 판매 제품 | 5 제품 검증에 전달; 가격 및 테스트로 순위 |
| (주) | 시장 연구, comparables, 가격, 국제 지불 |
| 큰 임무 | 두 연구 임무 25/25 인증 |
| 크로스버팅 | 두 개의 로컬 에이전트는 중복 및 형태 결함을 잡았습니다. |
| GemBridge | 4 PR는 co-authorship로 채택된 신용 + 1 디자인과 합병했습니다 |
| 호텔 & 료칸 | 실제 큐에 유선 된 비주얼 보드, 매 5 분 동기화 |
| PR 기여 | 수정된 사용–improve– PR 방법: 실제 사용 및 재생 마찰 없음, PR; 목록 hunting 취소 |

## 저장소 지도

### 1. 시작 및 기본 규칙

| (주)태원 | 이름 * |
|---|---|
| [이 첫 번째 읽기](OBEDECE-PRIMERO.md) | Canonical 시작 문: 이전 문서에 승리 |
| [철 규칙](docs/reglas-hierro-cerebro.md) | 증거 없음, 완료되지 않음; 실행 없음, 성공 없음; 파일에 비밀 없음 |
| [미러링 없음 / 첫 번째 읽기](docs/regla-cero-espejo-leer-primero.md) | 의견을주기 전에 실제 소스를 읽으십시오; 계획으로 순서를 paraphrase하지 마십시오 |
| [Warn, 차단하지 마십시오](docs/regla-advertir-no-bloquear-barreras.md) | 뒤집을 수 있는 회색 장벽: 자료로 경고하고, 통보된, 단단한 한계를 결정하십시오 |
| [Start-up 규정식 및 깨끗한 문서](docs/regla-dieta-inicio-documentacion-limpia.md) | Light start-up 및 컴팩트 두뇌, 수요에 대한 세부 사항 |
| [Idea 봉합 필터](docs/regla-filtro-contencion-ideas.md) | 앞을 열지 않고 1 라인에 병렬한 아이디어가 우선적으로 됨 |
| [Proactivity 아이디어→action→persistence](docs/regla-proactividad-ideas-accion.md) | 같은 주기에서 실행된 proactively를 제안하는 아이디어 및 기록 |
| [주요 대리인은 혼자 해결합니다](docs/regla-agente-principal-resuelve-solo.md) | 분할없이 매일 작업; 긴 경우 분할, 병렬 또는 두 번째 검토가 필요합니다 |
| [작동 조정](docs/regla-ajustes-operacion.md) | 첫째로, 톤, 노동자 및 증거로 결산하십시오 |
| [Go 오글 정책](docs/regla-politicas-google.md) | 공식적인 API, 자전 계정 없이 또는 증발 필터 |
| [생활 공간](docs/regla-espacios-vivos.md) | 공간은 죽어있다: 실제 소스, 볼 수 날짜 및 확인 |

### 2. 위임, 대기열, 검증 및 할당량

| (주)태원 | 이름 * |
|---|---|
| [Delegation 방법](docs/metodo-delegacion.md) | 역할, 큐, 종, 심박수, 깨끗한 프로브 및 게이트 |
| [미션 퀘어 규칙](docs/regla-cola-misiones.md) | S/M/L queue, 자체 스타트 및 재 보행에 의해 검증된 자기 균형 |
| [큰 노동자 체계](docs/sistema-muses-grandes-trabajadores.md) | 큰 작업, 연속 큐 및 아무도 idle |
| [Nobody 아이들 규칙](docs/reglas-nadie-ocioso.md) | 마무리에 즉시 reassignment 및 하루의 대부분을 만들기 |
| [Nobody idle: 생산하는 회사](docs/nadie-ocioso-empresa-que-produce.md) | 연속 생산 규칙의 전체 개발 |
| [Prompt 및 루프 엔지니어링](docs/ingenieria-prompts-y-loops.md) | 객관적인 정지와 다른 verifier로 루프 |
| [자기 부족한 프롬프트](docs/regla-prompts-autosuficientes.md) | 저자에 대한 질문에 의존하지 않는 완벽한 프롬프트 |
| [블록 프롬프트](docs/regla-prompts-en-bloque.md) | 대리인 당 1개의 copyable 구획, 구획 밖에 묘사 |
| [Ecosystem 지도와 continuity](docs/mapa-ecosistema-continuidad.md) | 새로운 account/session에서 시스템 조각 및 시작 프로토콜 |
| [GemBridge 및 레스토랑](docs/gembridge-y-restaurante.md) | 업스트림 기여 및 시각표 |
| [GemBridge 안정화: 정직한 디자인](docs/estabilizacion-gembridge-diseno-honesto.md) | Wake-up, hung 검증, 포함, 소음 및 가벼운 기억 |
| [GemBridge 강화](docs/fortalecimiento-gembridge.md) | 질 추적성, companion 질 및 활동적인 고시 |
| [GemBridge v0.11.3: 통합 및 중복](docs/gembridge-v0113-integracion-redespliegue.md) | CI 및 페어링 intact (2026-12-13)와의 통합 검증 |
| [Go companion: 전체 패리스](docs/gembridge-companion-go-paridad.md) | Go의 Python companion의 Parity, 46 MCP 도구 |
| [Go companion: 생태계 개선](docs/gembridge-companion-go-ecosistema.md) | 정직한 점화, reassignment, containment, 반대로 소음 및 가벼운 기억 |

### 3. 읽기, 검색, 도구 및 PR

| (주)태원 | 이름 * |
|---|---|
| [Ubuntu의 언어 선택](docs/regla-seleccion-lenguaje-ubuntu.md) | Inertia에 의해 Python없이 작업 당 가장 효율적인 언어 |
| [muse-xkit로 X를 읽으십시오](docs/regla-lectura-x-muse-xkit.md) | 읽는 X 연결을 위한 공식 노선, 청결한 포크 + 매일 companion |
| [Facebook를 companion로 읽으십시오](docs/regla-lectura-facebook-companion.md) | 계정없이 공개 메타데이터; 로그인 벽 = 읽지 않음 |
| [Turbovec: 사용](docs/uso-turbovec.md) | 공식 로컬 검색, corpus 및 개인 정보의 색인 |
| [Turbovec는 어디에나](docs/turbovec-en-todo.md) | 개인 인덱스 및 일요일 검토를위한 하드 가드 |
| [사용, 개선, PR](docs/sistema-repo-usar-mejorar-pr.md) | 사용된 repo, 진짜 마찰, 최소한도 헝겊 조각, insisting 없이 PR를 선택하십시오 |
| [미션 120 PR 보정](docs/correccion-mision-120-pr.md) | 왜 list-hunting 실패하고 어떤 방법은 그것을 대체합니다. |
| [업스트림 및 연결](docs/regla-upstream-consolidacion.md) | 깨끗한 거울 포크, 매일 companion 및 리뷰없이 아무것도 혼합 |
| [README 표준](docs/regla-estandar-readme.md) | 모든 집 repo의 자체 이니셔티브에 대한 완전한 README |
| [그래픽 흐름을 가진 README](docs/regla-readme-flujos-graficos.md) | 모든 repo의 아키텍처, 사용 및 검증 다이어그램 |
| [제품 및 PR s](docs/productos-y-pr.md) | 상업 순위 및 올바른 방법의 기여 |

### 4. 후속 조치 및 연속성

| (주)태원 | 이름 * |
|---|---|
| [오류, 성공 및 솔루션](docs/errores-exitos-soluciones.md) | 모든 진짜 실패를 위한 뿌리 원인 그리고 고침 |
| [한국어 (Korean)](docs/aprendizaje.md) | 통합된 수업과 남아있는 규칙 |
| [Chase에서 학습](docs/aprender-de-chase.md) | 뇌에 적용 된 경량제의 수업: 로컬 손, 질화 된 컨텍스트, 솔직한 상태 및 건설에 의한 개인 정보 |
| [동기화](SINCRONIZACION.md) | 개인 측을 누출하지 않고 단계에 머무는 방법 |
| [2026-12-11 업데이트](docs/actualizacion-2026-12-11.md) | PR s, 제품, 레스토랑 및 시계 |
| [대기 및 결정 상태 2026-12-12](docs/estado-cola-decisiones-2026-12-12.md) | queue 및 결정의 날짜 스냅 샷 |
| [Repo 국가 및 위생 2026-12-12](docs/estado-higiene-repos-2026-12-12.md) | repos 이리 위생의 날짜 스냅 샷 |
| [시작: 주문형 인덱스](docs/arranque-indice-bajo-demanda.md) | 고정 시작 밖에서 인덱스, 수요에 상담 |
| [5개의 포크의 삭제는 2026-12-12를 허가했습니다](docs/borrado-5-forks-autorizado-2026-12-12.md) | 백업과 원오프 예외, 일반 규칙 |
| [gestion-sica 및 OpenMAIC 2026-12-13의 삭제](docs/borrado-gestion-sica-openmaic-2026-12-13.md) | 오래된 repo 백업 및 포크로 삭제 |

## 🔀 워크플로

이 방법은 세 가지 다이어그램에서 말했다: 그것을 만드는 조각, 도착부터 서빙까지의 순서의 여행, 그리고 아무도 체크하지 않는 것을 호출에서 누군가를 중지 문.

### 1. 아키텍처

```mermaid
flowchart TB
  A["인간적인 순서"] --> B["우선권 및 티켓"]
  B --> C["올바른 역할을 하는 벨"]
  C --> D["회사 소개"]
  D --> E["서버의 증거와 보고"]
  E --> F["Verifier는 제작자에서 다릅니다."]
  F --> G["폐쇄 또는 보정 기록"]
  G --> H["이 공개 뇌에서 Sanitized 수업"]
```

### 2. 워크플로 / 단계별 사용

```mermaid
flowchart LR
  A["1. 명세 우선순위로 주문하기"] --> B["2. 명세 lane 당 한 임무를 주장"]
  B --> C["3. 명세 실행하고 검증 가능한 repo rt를 남겨"]
  C --> D["4. 명세 정류기, 결코 자기 찬성하지 마십시오"]
  D --> E["5. 명세 verdict를 수신: 그것은 작동 또는 그것은 고정"]
  E --> F["6. 명세 queue에서 다음 임무를 취하십시오."]
```

### 3. 검증 및 품질

```mermaid
flowchart TB
  A["Producer 납품"] --> B{"프로듀서와 verifier가 다른가요?"}
  B -->|이름 *| C["잘못된 verdict: 리뷰는 재 할당됩니다."]
  C --> A
  B -->|이름 *| D["소스에 대한 리뷰는 요약이 아닙니다."]
  D --> E{"완전한, 재현성 증거?"}
  E -->|이름 *| F["자주 묻는 질문"]
  E -->|이름 *| G["수정할 수 있는 특정 관측"]
  G --> A
```

## 생태계

- [agent-ops-verification](https://github.com/iglm/agent-ops-verification) — watchdog, leases, 서명된 verdicts
- [cola-restaurante-misiones](https://github.com/iglm/cola-restaurante-misiones) — 시각적인 임무 널
- [gembridge-companion](https://github.com/iglm/gembridge-companion) — queue, 우선, 검증
- [gembridge-companion-go](https://github.com/iglm/gembridge-companion-go) — Go의 동일한 companion, 단일 바이너리
- [GemBridge (포크)](https://github.com/iglm/GemBridge) - MCP 게이트웨이
- [책 카탈로그](https://github.com/iglm/lucas-mateo-books-catalog) - DOI s (컷 2026-12-11)와 115 권의 책
- [agro-field-tools](https://github.com/iglm/agro-field-tools) - 필드 도구
- [finca-bean-ledger](https://github.com/iglm/finca-bean-ledger) — 커피팜 회계

## 저자

**Lucas Mateo Tabares Franco** - Sevilla, Valle del Cauca, Colombia.. Agronomist, DOI s 및 verifiable 대리인 체계의 건축업자와 기술 책의 저자.

웹: https://lucasmateo.cloud · GitHub: https://github.com/iglm

<!-- donaciones-lucas-mateo -->
## 이 프로젝트 지원하기

이 프로젝트는 라이센스에 따라 무료 및 오픈 소스이며, 그 방법을 유지할 것입니다. 당신이 유용하고 Lucas Mateo Tabares Franco의 작업을 지원하려는 경우, 당신은 배운 기부를 만들 수 있습니다. 기부는 그것을 사용할 필요가 없습니다, 기능을 구입하지 않습니다 또는 지원, 그리고 라이센스를 변경하지 않습니다.

- **Binance Pay ID (Binance UID):** `73300140`

<details>
<summary>암호화폐 기부</summary>

- **USDT (BEP20/BNB Smart Chain 네트워크):** `0x21a82b85832c9bd69f09481ade36322aff25d125`
- **BTC (Bitcoin 네트워크):** `16QGQmpUQBnkSLtwcQQk8oYvLP9Er6EJQT`
- **TRX (Tron/TRC20 네트워크; 최소한도 예금 > 0.99 TRX):** `TT3zts896npdPcZgv8wTtJRQV7TJzSxaxv`

각 자산에 표시된 네트워크만 사용; 다른 네트워크에 전송은 자금의 손실을 일으킬 수 있습니다.
</details>

## 라이선스

모델 번호: MIT 그것을 사용하여, 그것을 적응시키고, 근원을 구합니다. 이 방법은 공유; 개인 데이터는 아닙니다.

---

*폐쇄 (review 2026-12-13): 집에서 활성 유지. 사용: 시작 `OBEDECE-PRIMERO.en.md` 그리고 당신의 임무 필요만 따르십시오. 열쇠 없음, tokens, 또는 이 README에 있는 개인적인 자료; 비밀은 안전한 vault에서 repos 여정외에 살고 있습니다. 저자: Lucas Mateo Tabares Franco.*

## 출처 크레딧 및 라이선스

이름 * **Armorys** 그리고 기여자들의 [MEIS](https://github.com/Armorys/MEIS), MIT -이 companion에 대한 수확 된 아이디어가있는 프로젝트. MEIS 코드가 복사되거나 실행되지 않았습니다. 여기에 구현은 우리 자신입니다. 근원 고시: `Copyright (c) 2026 MEIS contributors`, MIT 라이센스.

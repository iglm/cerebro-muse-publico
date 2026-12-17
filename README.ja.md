<p align="center"><img src="assets/readme-hero.svg" alt="パブリックMuse脳 — Lucas Mateo Tabares Franco" width="100%"></p>

<div align="center">

# 🧠 Muse 公開ブレイン

### 制御を失わずに AI エージェントへ作業を委任する検証可能な方法

**Lucas Mateo Tabares Franco** · Agronomist · 著者 · 検証可能なエージェントのビルダー

[![Licencia MIT](https://img.shields.io/badge/licencia-MIT-2ea44f?style=for-the-badge)](LICENSE)
[![Estado](https://img.shields.io/badge/estado-útil_en_observación-f59e0b?style=for-the-badge)](#veredicto-revisión-2026-12-13)
[![Método](https://img.shields.io/badge/método-productor_≠_verificador-2563eb?style=for-the-badge)](#las-10-reglas)
[![Web](https://img.shields.io/badge/web-lucasmateo.cloud-111827?style=for-the-badge)](https://lucasmateo.cloud)

<p align="center"><a href="README.md">Español</a> · <a href="README.en.md">English</a> · <a href="README.zh-CN.md">中文简体</a> · <a href="README.pt.md">Português</a> · <a href="README.fr.md">Français</a> · <a href="README.de.md">Deutsch</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.ru.md">Русский</a> · <a href="README.hi.md">हिन्दी</a></p>

[最初にこれを読んで下さい](OBEDECE-PRIMERO.md) · [ヴェルディクト](#verdict-review-2026-12-13) · [作品の使い方](#how-it-works) · [エラーと修正](docs/errores-exitos-soluciones.md) · [プロダクトおよびPR s](docs/productos-y-pr.md) · [同期](SINCRONIZACION.md)

</div>

---

## 自分の記憶で Muse を復元する

このreposの理論はあります **アイデア companion** 観察フォークの [iglm/MEIS](https://github.com/iglm/MEIS): フォークは清潔で見守られます。ここでは、誰もが自分のMuseを、アカウント、機械、またはエージェントを切り替えるときに、自分の思い出で回復できるように、独自の方法があります。 メソッド [recuperacion/METODO-RECUPERAR-TU-MUSE.md](recuperacion/METODO-RECUPERAR-TU-MUSE.md)の分析 [recuperacion/ANALISIS-MEIS-2026-12-14.md](recuperacion/ANALISIS-MEIS-2026-12-14.md)、および私達の自身の用具で `recuperacion/recuperar_muse.py` (ハッシュマニフェスト、シークレットスキャン、ドライラン復元計画)

---
## これは何か

これは、 **パブリックツイン脳** AIエージェントと連携するためのシステムです。 プライベート・ブレインとともに更新されますが、メソッド、エビデンス、共有できるレッスンのみがここに公開されます。

| プライベート脳 | パブリック脳 |
|---|---|
| 完全な記憶、内部決定、個人的な文脈 | 方法、エラー、成功、修正、検証可能な結果 |
| アクセス制限 | MIT ライセンスに基づくオープン読書 |
| 真実の運用ソース | 公衆のショーケースおよびアーカイブをSanitized |

> **Goのldenの規則:** 個人的な、予約済み、第三者、または
> ここに入る資格があります。 レッスンを行なうことなく話せない場合
> 個人データは、データではなくパターンを伝えます。

> **キャニオニカルゲート:** 新しいAIが読み込まれる [`OBEDECE-PRIMERO.en.md`](OBEDECE-PRIMERO.md)
> 最初は、局所ルールのみのミッションニーズ; それはない
> すべての repo を読んで下さい。 このrepoの別の文書がゲートを矛盾させるならば、
> ゲートと著者の最新の注文が勝ちます。

## 判定（2026-12-13 見直し）

**委任システムが機能しました。それは失敗ではありませんでした。 完全自動ではありません。**

2026-12-13の公式の状態: **観察中の有用** (このページのメトリックと結果は、その日付を運びます。彼らは再検証なしで永続的な約束ではありません)。

- ✅ 複数のエージェントが製品や検証を並行して配信しました。
- ✅ メッセンジャーエージェントは、優先的に主張する作業を主張しないから行きました。
- ✅ 独立した修飾子は実質の重複および欠陥をつかみました。
- ⚠️ 一部のエージェントは、監視装置がインストールされ、きれいなプローブが必要です。
- ⚠️ ピア検証は、ロールベースのウェイクアップがない場合に遅れることができます。

## 仕組み

完全な旅は、以下の3つの図にあります。 [ワークフロー](#-workflows); ここは単なる言葉のキッチンです。

### 分かりやすい言葉で言う厨房

| ステータス | それが意味するもの |
|---|---|
| 🕐 **キューイング** | 料理を待っている注文 |
| 🔥 **ストーブの上に** | ハートビートで働くエージェント |
| 🔔 **検証中** | 鐘の下に準備が整いました。他の人がそれを味わう |
| ✅ **サーブ** | 証拠に寄付し、閉じる |
| ⛔ **開催概要** | 何かが止まり、何を言っても |

## 10 のルール

1. **誰が生産しても承認しません。** 頂点は、常に他の誰かです。
2. **クレムスは提供していません。** 配信 = サーバーの repo rt, 再読み込み, 指紋で.
3. **年齢前の優先順位** 送金または期限がかかる場合、FIFOは優先されます。
4. **毎150秒毎のWatcher** 作業者および検証者のため。
5. **クリーンプローブ** エージェントの自動呼び出しの前に: 人間の介入なし。
6. **当日のライブ検証** 外的な PR を開ける前に。
7. **ショーケースは実際のソースを反映します**;それ自身で承認するか、または閉まりません。
8. **アイドルリソースは、作業に組み込まれる**または、なぜそうでないかを述べます。
9. **氏名に基づく外部の行為** 特急承認を待ちます, ピースバイピース.
10. **各レッスンの文書化** エラー、根本原因、修正、および証拠で。

## 4 つの恒久ルール（2026-12-13）

1. **Ubuntuの最も有効な言語の開いた選択。** コーディングの前に、その具体的なタスク(Go、Rust、Java、C/C ++、Node/TypeScript、Bash/awk/jq、Python、または別の)、速度、memory/concurrency、デプロイ、およびrepo のエコシステムの重量を量る言語またはツールを選択します。 慣性によるPythonなし:CLIのGo、大きめのfiles/JSON/CSV、キュー、およびバイナリ;Rust重要なパフォーマンス;プロジェクトが既にその生態系に住んでいるか、ショートスクリプトはボトルネックを持っていません。 選択は1〜2行で正当化され、同じサイクルで実行されます。 詳細: [言語選択ルール](docs/regla-seleccion-lenguaje-ubuntu.md).
2. **アイデアイニシアチブ+完全な実行。** ファイル、バックアップ、スクリプト、または進捗状況を見直し、改善の未完成を提案し、ステップが明確でリバーシブルな場合は、タスクを振り返り、マイナーな詳細(仮定通知)を押さえずに、同じサイクルで完了し、それを実行し、それを配信します。 詳細: [活動的な考え→action→persistence](docs/regla-proactividad-ideas-accion.md).
3. **永久的なREADMEの標準。** repo が作成または変更したすべての は、独自の取り組みで明確で完全な README を実行します。2～3行、具体的な機能、structure/flow 、クリーンな例、日付のステータス、およびキーやプライベートなデータなしでプライバシーを解決します。 詳細: [READMEの標準](docs/regla-estandar-readme.md).
4. **脳内の持続的な持続性。** memory/brain とキューで実行された実行は、プライベートなデータや資格情報なしで録画され、セッションとチェックを継続的に保つことができます。

## この方法がすでに生んだ成果（2026-12-11 時点、2026-12-13 見直し）

| フロント | 結果発表 |
|---|---|
| 販売可能な製品 | 検証に納入された5製品、価格とテストでランク付け |
| マーケット | 市場調査、比較可能、価格、国際支払い |
| 大規模なミッション | 検証における25/25の2つの研究ミッション |
| クロス検証 | 重複し、欠陥を形成する2つのローカルエージェント |
| GemBridge | 4 PR s は信用と結合しました + 1 設計は共著者と採用しました |
| お食事処 | 実際の行列に配線されたビジュアルボード、5分ごとに同期 |
| PRの貢献 | 修正された使用 - 改善– PR 方法: 実際の使用および再現された摩擦無し、PR; リストハンティングはキャンセルされました |

## リポジトリマップ

### 1. 起動と基本ルール

| ドキュメント | コンテンツ |
|---|---|
| [最初にこれを読んで下さい](OBEDECE-PRIMERO.md) | キャニシニカルスタートゲート:以前の文書に勝つ |
| [アイロンルール](docs/reglas-hierro-cerebro.md) | 証拠なし、完了しない;実行なし、成功なし;ファイル内の秘密なし |
| [ミラーリングなし / 最初に読む](docs/regla-cero-espejo-leer-primero.md) | 意見を与える前に、実際のソースを読んでください。 注文を計画としてパラファラーゼしないでください |
| [警告、ブロックしないでください](docs/regla-advertir-no-bloquear-barreras.md) | リバーシブルグレーの障壁:データと警告し、通知、ハードリミットを決定します。 |
| [スタートアップダイエットときれいなドキュメント](docs/regla-dieta-inicio-documentacion-limpia.md) | 軽いスタートアップおよび密集した脳、要求の細部 |
| [アイデア封入フィルター](docs/regla-filtro-contencion-ideas.md) | 優先されるまで、フロントを開かずに1行の並列アイデア |
| [活動的な考え→action→persistence](docs/regla-proactividad-ideas-accion.md) | アイデアは、同じサイクルで実行され、記録された、積極的に提供 |
| [主要な代理店は単独で解決します](docs/regla-agente-principal-resuelve-solo.md) | 分割せずに毎日の仕事; 長い場合だけ分割, 並列化または第二の見直しが必要 |
| [操作調整](docs/regla-ajustes-operacion.md) | 最初に、トーン、ワーカー、エビデンスとクローズ |
| [Go Ogleのポリシー](docs/regla-politicas-google.md) | 公式 API は、アカウントを回転させるか、またはフィルタを蒸すことなく、 |
| [リビングスペース](docs/regla-espacios-vivos.md) | スペースが生まれない:実際のソース、可視日付、確認 |

### 2. 委任、キュー、検証、クォータ

| ドキュメント | コンテンツ |
|---|---|
| [委任方法](docs/metodo-delegacion.md) | ロール、キュー、ベル、ハートビート、きれいなプローブとゲート |
| [ミッションキュールール](docs/regla-cola-misiones.md) | S/M/L の列、自動開始および自己前進は再読まることによって確認しました |
| [大きい労働者システム](docs/sistema-muses-grandes-trabajadores.md) | 大規模なタスク、連続キュー、誰もアイドルしません |
| [誰もアイドルルールをしない](docs/reglas-nadie-ocioso.md) | 仕上げの即時再割り当てと一日のほとんどを作る |
| [Nobody idle: 生成する会社](docs/nadie-ocioso-empresa-que-produce.md) | 連続生産ルールの完全開発 |
| [プロンプトとループエンジニアリング](docs/ingenieria-prompts-y-loops.md) | 客観的な停止と異なる増幅器でループ |
| [自己十分なプロンプト](docs/regla-prompts-autosuficientes.md) | 著者への質問に依存しない完全なプロンプト |
| [ブロックプロンプト](docs/regla-prompts-en-bloque.md) | エージェントごとの1つのコピー可能なブロック、ブロックの外側の説明 |
| [エコシステムマップと継続](docs/mapa-ecosistema-continuidad.md) | 新しいaccount/sessionのシステムピースとスタートアッププロトコル |
| [GemBridgeとレストラン](docs/gembridge-y-restaurante.md) | アップストリームの貢献とビジュアルボード |
| [GemBridgeの安定化:正直な設計](docs/estabilizacion-gembridge-diseno-honesto.md) | ウェイクアップ、空中検証、封入、騒音、光メモリ |
| [GemBridge強化](docs/fortalecimiento-gembridge.md) | キュートなトレーサビリティ、companionの品質と実用的な通知 |
| [GemBridge v0.11.3: 統合と再採用](docs/gembridge-v0113-integracion-redespliegue.md) | CI とペアリングの intact で検証された統合 (2026-12-13) |
| [Go companion:フルパシティ](docs/gembridge-companion-go-paridad.md) | GoのPython companion、46 MCP用具のparity |
| [Go companion: 生態系改善](docs/gembridge-companion-go-ecosistema.md) | 正直な点火、再割り当て、原子格納容器、反騒音および軽い記憶 |

### 3. 読み取り、検索、ツール、PR

| ドキュメント | コンテンツ |
|---|---|
| [Ubuntuの言語選択](docs/regla-seleccion-lenguaje-ubuntu.md) | 慣性によるPythonなしで、タスクごとの最も効率的な言語 |
| [muse-xkitでXを読み込む](docs/regla-lectura-x-muse-xkit.md) | Xのリンク、きれいなフォーク+毎日のcompanionを読むための公式ルート |
| [Facebook を companion で読み込む](docs/regla-lectura-facebook-companion.md) | アカウントなしのパブリックメタデータ; ログインウォール = 読みません |
| [Turbovec:使用して下さい](docs/uso-turbovec.md) | コルパスとプライバシーによる公式のローカル検索、インデックス |
| [どこでもTurbovec](docs/turbovec-en-todo.md) | プライベートインデックスと日曜日のレビューのためのハードガード |
| [使用し、改善して下さい、PR](docs/sistema-repo-usar-mejorar-pr.md) | 使用されるrepo、実質の摩擦、最低のパッチ、主張しないPRを選んで下さい |
| [ミッション120 PR補正](docs/correccion-mision-120-pr.md) | なぜlist-huntingが失敗し、どのメソッドがそれを置き換えるのか |
| [アップストリームと統合](docs/regla-upstream-consolidacion.md) | きれいな鏡のフォーク、毎日companionおよびレビューなしで混合される何も |
| [READMEの標準](docs/regla-estandar-readme.md) | すべての家 repo の私達の自身の取り組みの完全な README |
| [グラフィックフローでREADME](docs/regla-readme-flujos-graficos.md) | すべてのrepoのアーキテクチャ、使用および検証図 |
| [プロダクトおよびPR s](docs/productos-y-pr.md) | 特定商取引法に基づく表示 |

### 4. フォローアップと継続性

| ドキュメント | コンテンツ |
|---|---|
| [エラー、成功、ソリューション](docs/errores-exitos-soluciones.md) | すべての実質の失敗のための根の原因そして苦境 |
| [学習プログラム](docs/aprendizaje.md) | 連結レッスンと残存するルール |
| [Chaseから学ぶ](docs/aprender-de-chase.md) | 脳に応用した軽量剤からレッスン:地手、発祥の文脈、正直な状態、プライバシー |
| [同期](SINCRONIZACION.md) | 秘密の側面を漏らさずに一歩を踏み入れる方法 |
| [2026-12-11の更新](docs/actualizacion-2026-12-11.md) | PR s、製品、レストラン、およびその日付の視聴者 |
| [キューと決定状態 2026-12-12](docs/estado-cola-decisiones-2026-12-12.md) | キューと決定のスナップショット |
| [Repo の状態および衛生 2026-12-12](docs/estado-higiene-repos-2026-12-12.md) | repos理論衛生の日付スナップショット |
| [スタートアップ:オンデマンドインデックス](docs/arranque-indice-bajo-demanda.md) | 固定起動の外側のインデックス, 要求に応じて相談 |
| [5フォーク認可2026-12-12の削除](docs/borrado-5-forks-autorizado-2026-12-12.md) | 一般的なルールではなく、バックアップによる一次例外 |
| [gestion-sicaとOpenMAIC 2026-12-13の削除](docs/borrado-gestion-sica-openmaic-2026-12-13.md) | 古いrepoは、バックアップとフォークの更新で削除 |

## 🔀 ワークフロー

3つの図で述べた方法:それを構成する部分、到着からサービングまでの注文の旅、誰が誰もチェックしないものを呼び出しから停止するゲート。

### 1. アーキテクチャ

```mermaid
flowchart TB
  A["ヒューマンオーダー"] --> B["優先券と優先券"]
  B --> C["正しい役割を目覚めるベル"]
  C --> D["プロデューサーエージェント"]
  D --> E["サーバ上のエビデンスとの報告"]
  E --> F["生産者とは異なる修飾語"]
  F --> G["閉鎖または修正記録"]
  G --> H["このパブリック・ブレインの聖化レッスン"]
```

### 2. ワークフロー / ステップごとの使い方

```mermaid
flowchart LR
  A["1。 1。 注文を優先的にキャプチャする"] --> B["2。 レーンごとの1つの使命を主張する"]
  B --> C["3。 検証可能なrepo rtを実行し、残します"]
  C --> D["4。 修飾語を通知し、決して自己承認しません"]
  D --> E["5。 5。 評論者を受け取る: それは働くか、またはそれが固定される"]
  E --> F["6。 。 キューから次のミッションを取る"]
```

### 3. 検証と品質

```mermaid
flowchart TB
  A["プロデューサー・デリバリー"] --> B{"プロデューサーやベディファイアーは異なりますか?"}
  B -->|ナンバーなし| C["無効な評論:レビューは再割り当てされます"]
  C --> A
  B -->|はい はい| D["ソースに対するレビュー、要約ではなく"]
  D --> E{"完全で再現可能な証拠?"}
  E -->|はい はい| F["ルーリングで記録された閉鎖"]
  E -->|ナンバーなし| G["固定する特定の観察"]
  G --> A
```

## エコシステム

- [agent-ops-verification](https://github.com/iglm/agent-ops-verification) — watchdog、leases、署名された頂点
- [cola-restaurante-misiones](https://github.com/iglm/cola-restaurante-misiones) — ビジュアルミッションボード
- [gembridge-companion](https://github.com/iglm/gembridge-companion) — キュー、優先、検証
- [gembridge-companion-go](https://github.com/iglm/gembridge-companion-go) — Go の同じ companion の単一のバイナリ
- [GemBridge (フォーク)](https://github.com/iglm/GemBridge) — MCPゲートウェイ
- [書籍カタログ](https://github.com/iglm/lucas-mateo-books-catalog) — DOI s の 115 本の本(カット 2026-12-11)
- [agro-field-tools](https://github.com/iglm/agro-field-tools) — フィールドツール
- [finca-bean-ledger](https://github.com/iglm/finca-bean-ledger) — コーヒーファームの会計

## 著者

**Lucas Mateo Tabares Franco** — Sevilla, Valle del Cauca, Colombia 。 Agronomist、DOI s、および検証可能なエージェントシステムのビルダーと技術的な本の著者。

https://lucasmateo.cloud・GitHub: https://github.com/iglm

<!-- donaciones-lucas-mateo -->
## このプロジェクトを支援する

このプロジェクトは、そのライセンスの下で無料でオープンソースであり、その方法にとどまります。 Lucas Mateo Tabares Francoの作業をサポートしたいと便利だとしたら、自発的な寄付をするかもしれません。 寄付は使用する必要はありません。, 機能やサポートを購入せず、ライセンスを変更しません。.

- **Binance Pay ID (Binance UID):** `73300140`

<details>
<summary>仮想通貨の寄付</summary>

- **USDT (BEP20/BNB Smart Chainネットワーク):** `0x21a82b85832c9bd69f09481ade36322aff25d125`
- **BTC (Bitcoinネットワーク):** `16QGQmpUQBnkSLtwcQQk8oYvLP9Er6EJQT`
- **TRX (Tron/TRC20ネットワーク;最低の沈殿物> 0.99 TRX):** `TT3zts896npdPcZgv8wTtJRQV7TJzSxaxv`

各アセットのネットワークのみを使用して、別のネットワークに送信すると、資金の損失が発生する可能性があります。
</details>

## ライセンス

MIT 。 それを使用し、それを合わせ、そして源をciteして下さい。 メソッドは共有され、プライベートなデータは共有されません。

---

*閉鎖(レビュー2026-12-13):家によって活動的、維持される。 使用: 始めて下さい `OBEDECE-PRIMERO.en.md` ミッションが必要とするリンクだけに従う。 このREADMEのキー、tokens、またはプライベートデータはありません。 秘密は、安全なボルトで、reposの理論外に住んでいます。 著者: Lucas Mateo Tabares Franco 。*

## 出典クレジットとライセンス

ありがとうございます。 **Armorys** そして、コントリビューターの [MEIS](https://github.com/Armorys/MEIS)MIT - このcompanionのために収穫されたアイデアからライセンスされたプロジェクト。 MEISコードのコピーや実行は行いません。ここでの実装は私たち自身です。 起源の通知: `Copyright (c) 2026 MEIS contributors`、MIT免許証。

<p align="center"><img src="assets/readme-hero.svg" alt="Cérebro público Muse — Lucas Mateo Tabares Franco" width="100%"></p>

<div align="center">

# 🧠 Cérebro Público Muse

### Um método verificável para delegar trabalho a agentes de IA sem perder o controle

**Lucas Mateo Tabares Franco** · Agronomista · Autor · Construtor de agentes verificáveis

[![Licencia MIT](https://img.shields.io/badge/licencia-MIT-2ea44f?style=for-the-badge)](LICENSE)
[![Estado](https://img.shields.io/badge/estado-útil_en_observación-f59e0b?style=for-the-badge)](#veredicto-revisión-2026-12-13)
[![Método](https://img.shields.io/badge/método-productor_≠_verificador-2563eb?style=for-the-badge)](#las-10-reglas)
[![Web](https://img.shields.io/badge/web-lucasmateo.cloud-111827?style=for-the-badge)](https://lucasmateo.cloud)

<p align="center"><a href="README.md">Español</a> · <a href="README.en.md">English</a> · <a href="README.zh-CN.md">中文简体</a> · <a href="README.pt.md">Português</a> · <a href="README.fr.md">Français</a> · <a href="README.de.md">Deutsch</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.ru.md">Русский</a> · <a href="README.hi.md">हिन्दी</a></p>

[Leia isto primeiro](OBEDECE-PRIMERO.md) · [Veredito](#verdict-review-2026-12-13) · [Como funciona](#how-it-works) · [Erros e correções](docs/errores-exitos-soluciones.md) · [Produtos e PR s](docs/productos-y-pr.md) · [Sincronização](SINCRONIZACION.md)

</div>

---

## Recupere seu Muse com suas próprias memórias

Este repos itory é o **ideias companion** do garfo de observação [iglm/MEIS](https://github.com/iglm/MEIS): o garfo permanece limpo e vigiado; aqui vive o nosso próprio método para que qualquer pessoa possa recuperar o seu Muse com as suas próprias memórias ao mudar contas, máquinas ou agentes. Método em [recuperacion/METODO-RECUPERAR-TU-MUSE.md](recuperacion/METODO-RECUPERAR-TU-MUSE.md), análise em [recuperacion/ANALISIS-MEIS-2026-12-14.md](recuperacion/ANALISIS-MEIS-2026-12-14.md), e nossa própria ferramenta em `recuperacion/recuperar_muse.py` (manifesto hash, varredura secreta, e plano de restauração de corrida a seco).

---
## O que é isto

Este é o **cérebro duplo público** de um sistema real para trabalhar com agentes de IA. Ela é atualizada ao lado do cérebro privado, mas apenas o método, as evidências e as lições que podem ser compartilhadas são publicadas aqui.

| Cérebro privado | Cérebro público |
|---|---|
| Memória completa, decisões internas, contexto pessoal | Método, erros, sucessos, correções, resultados verificáveis |
| Acesso restrito | Abra a leitura sob a licença MIT |
| Fonte operacional da verdade | Vitrine e arquivo público higienizado |

> **Regra do lden do Go:** nada pessoal, reservado, terceiros, ou qualquer
> A credencial sempre entra aqui. Se uma lição não pode ser dita sem expor
> Dados privados, nós dizemos o padrão, não os dados.

> **Porta canónica:** uma nova IA lê [`OBEDECE-PRIMERO.en.md`](OBEDECE-PRIMERO.md)
> em primeiro lugar, em seguida, apenas a regra actual a sua missão precisa; não
> ler todos os repo. Se outro documento neste repo contradiz o portal,
> O portão e a ordem mais recente do autor ganham.

## Veredito (revisão 2026-12-13)

**O sistema de delegação funcionou; não foi um fracasso. Ainda não é totalmente automático.**

Estado oficial de 2026-12-13: **útil sob observação** (as métricas e resultados nesta página carregam sua data; eles não são uma promessa permanente sem re-verificação).

- Vários agentes entregaram produtos e verificações em paralelo.
- Um agente mensageiro passou de não reivindicar trabalho para reivindicar por si mesmo, por prioridade.
- Os verificadores independentes capturaram duplicatas e defeitos reais.
- Alguns agentes ainda precisam de um observador instalado e uma sonda limpa.
- As verificações dos pares podem desfasar quando não existe um despertar baseado em funções.

## Como funciona

A viagem completa está nos três diagramas abaixo [Fluxos de trabalho](#-workflows); aqui é apenas a cozinha em palavras simples.

### A cozinha em palavras simples

| Estado | O que significa |
|---|---|
| 🕐 **Em fila** | Ordem à espera de um cozinheiro |
| 🔥 **No fogão.** | Agente a trabalhar, com um batimento cardíaco. |
| 🔔 **Na verificação** | Prato pronto sob o sino; outra pessoa prova |
| ✅ **Servido** | Feito e encerrado com elementos de prova |
| ⛔ **Realizado** | Alguma coisa o impede, e nós dizemos o que |

## As 10 regras

1. **Quem produz não aprova.** O verificador é sempre outra pessoa.
2. **Alegar não é entregar.** Entrega = repo rt no servidor, re-ler, com uma impressão digital.
3. **Prioridade antes da idade** quando o dinheiro ou um prazo está em jogo; FIFO dentro de cada prioridade.
4. **Observador a cada 150 segundos** para o trabalhador e verificador.
5. **Sonda limpa** antes de chamar um agente automático: nenhuma intervenção humana.
6. **Verificação ao vivo no mesmo dia** antes de abrir um PR externo.
7. **A vitrine reflete a fonte real**; nunca aprova ou fecha por conta própria.
8. **Recursos ociosos são colocados para trabalhar**, ou dizemos porque não.
9. **Actos externos sob o seu próprio nome** esperar pela aprovação expressa, peça por peça.
10. **Cada lição está documentada** com erro, causa raiz, correção e evidência.

## As 4 regras permanentes (2026-12-13)

1. **Escolha aberta da linguagem mais eficiente em Ubuntu.** Antes de codificar, escolha a linguagem ou ferramenta que melhor executa para essa tarefa de concreto (Go, Rust, Java, C/C ++, Node/TypeScript, Bash/awk/jq, Python, ou outro), velocidade de pesagem, memory/concurrency, implantação e o ecossistema do repo. Sem Python por inércia: Go para CLIs, files/JSON/CSV grandes, filas e binários; Rust para desempenho crítico; Python quando o projeto já vive em seu ecossistema ou o script curto não tem gargalo. A escolha é justificada em 1-2 linhas e executada no mesmo ciclo. Detalhe: [regra de seleção de idioma](docs/regla-seleccion-lenguaje-ubuntu.md).
2. **Idéia de iniciativa + execução completa.** Ao rever um arquivo, backup, script ou progresso, propor melhorias não prompted e, se o passo é claro e reversível, executá-lo e entregá-lo terminou no mesmo ciclo, sem entregar a tarefa de volta ou empatar em detalhes menores (assunção anotada). Detalhe: [ideias de proactividade→acção→persistência](docs/regla-proactividad-ideas-accion.md).
3. **Norma README permanente.** Cada repo criado ou modificado carrega um README claro e completo por nossa própria iniciativa: o que ele resolve em 2-3 linhas, características de concreto, structure/flow, instalação ou uso com exemplos limpos, status datado e privacidade sem chaves ou dados privados. Detalhe: [Norma README](docs/regla-estandar-readme.md).
4. **Persistência contínua no cérebro.** Idéias valiosas, decisões técnicas ou de linguagem e execuções concluídas são gravadas no memory/brain e na fila, sem dados ou credenciais privadas, para manter a continuidade entre sessões e verificações.

## Resultados que este método já produziu (corte 2026-12-11, revisto 2026-12-13)

| Frente | Resultado |
|---|---|
| Produtos à venda | 5 produtos entregues para verificação; classificação com preços e testes |
| Mercado | Investigação de mercado, comparáveis, preços, pagamentos internacionais |
| Grandes missões | Duas missões de investigação 25/25 em verificação |
| Verificação cruzada | Dois agentes locais capturaram duplicatas e formaram defeitos |
| GemBridge | 4 PR s fundiram-se com crédito + 1 design adotado com coautoria |
| Restaurante | Placa visual ligada à fila real, sincronizada a cada 5 minutos |
| Contribuições PR | Uso corrigido–melhorar– método PR: nenhum uso real e atrito reproduzido, nenhum PR; lista-caça foi cancelada |

## Mapa do repositório

### 1. Arranque e regras base

| Documento | Sumário |
|---|---|
| [Leia isto primeiro](OBEDECE-PRIMERO.md) | Start gate canônico: ganha sobre documentos anteriores |
| [Regras de ferro](docs/reglas-hierro-cerebro.md) | Nenhuma prova, não concluída; nenhuma execução, nenhum sucesso; nunca segredos em arquivos |
| [Sem espelhamento / ler primeiro](docs/regla-cero-espejo-leer-primero.md) | Leia as fontes reais antes de dar uma opinião; não parafraseie a ordem como um plano |
| [Avisar, não bloquear](docs/regla-advertir-no-bloquear-barreras.md) | Barreiras cinzentas reversíveis: alertar com dados, decidir informados, limites duros |
| [Dieta de arranque e documentação limpa](docs/regla-dieta-inicio-documentacion-limpia.md) | Iniciação de luz e cérebro compacto, detalhe sob demanda |
| [Filtro de contenção de ideias](docs/regla-filtro-contencion-ideas.md) | Idéia paralela em 1 linha sem abrir uma frente até ser priorizada |
| [Idéias de proactividade→acção→persistência](docs/regla-proactividad-ideas-accion.md) | Ideias oferecidas proactivamente, executadas no mesmo ciclo e gravadas |
| [O agente principal resolve sozinho](docs/regla-agente-principal-resuelve-solo.md) | Trabalho diário sem divisão; divisão apenas se longo, paralelizável ou uma segunda revisão é necessária |
| [Ajustamentos de exploração](docs/regla-ajustes-operacion.md) | Fila em primeiro lugar, tom, trabalhadores e fechamento com evidências |
| [Go ogle policys](docs/regla-politicas-google.md) | API oficial, sem rodar contas ou evitar filtros |
| [Espaços de habitação](docs/regla-espacios-vivos.md) | Nenhum espaço nasce morto: fonte real, data visível e confirmação |

### 2. Delegação, filas, verificação e quotas

| Documento | Sumário |
|---|---|
| [Método de delegação](docs/metodo-delegacion.md) | Funções, fila, sino, batimentos cardíacos, sonda limpa e portões |
| [Regra da fila da missão](docs/regla-cola-misiones.md) | Fila S/M/L, auto- arranque e auto- avanço verificados através da re- leitura |
| [Sistema de trabalhadores de grande porte](docs/sistema-muses-grandes-trabajadores.md) | Grandes tarefas, fila contínua e ninguém parado |
| [Ninguém regras ociosas.](docs/reglas-nadie-ocioso.md) | Reatribuição imediata para terminar e aproveitar ao máximo o dia |
| [Ninguém ocioso: uma empresa que produz](docs/nadie-ocioso-empresa-que-produce.md) | Desenvolvimento total da regra de produção contínua |
| [Engenharia de prompt e loop](docs/ingenieria-prompts-y-loops.md) | Loops com uma parada objetiva e um verificador diferente |
| [Avisos auto-suficientes](docs/regla-prompts-autosuficientes.md) | Um prompt completo que não depende de perguntas ao autor |
| [Bloquear as instruções](docs/regla-prompts-en-bloque.md) | Um bloco copiável por agente, explicação fora do bloco |
| [Mapa do ecossistema e continuidade](docs/mapa-ecosistema-continuidad.md) | Peças do sistema e protocolo de inicialização em um novo account/session |
| [GemBridge e restaurante](docs/gembridge-y-restaurante.md) | Contribuições a montante e quadro visual |
| [Estabilização do GemBridge: design honesto](docs/estabilizacion-gembridge-diseno-honesto.md) | Acordar, pendurar verificações, contenção, ruído e memória de luz |
| [Reforço do GemBridge](docs/fortalecimiento-gembridge.md) | Rastreabilidade da fila, qualidade companion e avisos acionáveis |
| [GemBridge v0.11.3: integração e reafectação](docs/gembridge-v0113-integracion-redespliegue.md) | Integração verificada com CI e pareamentos intactos (2026-12-13) |
| [Go companion: paridade total](docs/gembridge-companion-go-paridad.md) | Paridade da Python companion em Go, 46 ferramentas MCP |
| [Go companion: melhorias do ecossistema](docs/gembridge-companion-go-ecosistema.md) | Ignição, reatribuição, contenção, anti-ruído e memória de luz honesta |

### 3. Leitura, busca, ferramentas e PRs

| Documento | Sumário |
|---|---|
| [Seleção de idiomas no Ubuntu](docs/regla-seleccion-lenguaje-ubuntu.md) | A linguagem mais eficiente por tarefa, sem Python por inércia |
| [Lendo X com muse-xkit](docs/regla-lectura-x-muse-xkit.md) | Rota oficial para leitura de links X, garfo limpo + companion diário |
| [Lendo Facebook com um companion](docs/regla-lectura-facebook-companion.md) | Metadados públicos sem conta; parede de login = não lidos |
| [Turbovec: utilizar](docs/uso-turbovec.md) | Pesquisa oficial local, índices por corpus e privacidade |
| [Turbovec em todo o lado](docs/turbovec-en-todo.md) | Guardas duras para índices privados e revisão de domingo |
| [Usar, melhorar, PR](docs/sistema-repo-usar-mejorar-pr.md) | Escolha um repo usado, fricção real, patch mínimo, PR sem insistir |
| [Missão 120 correção PR](docs/correccion-mision-120-pr.md) | Por que a caça à lista falhou e qual método a substitui |
| [A montante e consolidação](docs/regla-upstream-consolidacion.md) | Garfo de espelho limpo, companion diário e nada é misturado sem revisão |
| [Norma README](docs/regla-estandar-readme.md) | Um README completo por nossa própria iniciativa em cada casa repo |
| [README com fluxos gráficos](docs/regla-readme-flujos-graficos.md) | Diagramas de arquitetura, uso e verificação em cada repo |
| [Produtos e PR s](docs/productos-y-pr.md) | Classificação comercial e contribuições com o método corrigido |

### 4. Acompanhamento e continuidade

| Documento | Sumário |
|---|---|
| [Erros, sucessos e soluções](docs/errores-exitos-soluciones.md) | Causa raiz e correção para cada falha real |
| [Aprendizagem](docs/aprendizaje.md) | Lições consolidadas e as regras que subsistem |
| [Aprender com o Chase](docs/aprender-de-chase.md) | Lições do agente leve aplicado ao cérebro: mãos locais, contexto paginado, estado honesto e privacidade por construção |
| [Sincronização](SINCRONIZACION.md) | Como fica em passo sem vazar o lado privado |
| [Atualizar 2026-12-11](docs/actualizacion-2026-12-11.md) | PR s, produtos, restaurante e observadores nessa data |
| [Fila e decisões do estado 2026-12-12](docs/estado-cola-decisiones-2026-12-12.md) | Snapshot datado da fila e decisões |
| [Estado de recuperação e higiene 2026-12-12](docs/estado-higiene-repos-2026-12-12.md) | Imagem datada da higiene itory repos |
| [Inicialização: índice sob demanda](docs/arranque-indice-bajo-demanda.md) | Índice fora do start-up fixo, consultado a pedido |
| [Supressão de 5 garfos autorizados 2026-12-12](docs/borrado-5-forks-autorizado-2026-12-12.md) | Exceção única com um backup, não uma regra geral |
| [Supressão de gestion-sica e OpenMAIC 2026-12-13](docs/borrado-gestion-sica-openmaic-2026-12-13.md) | repo antigo excluído com um backup e garfo atualizado |

## 🔀 Fluxos de trabalho

O método contado em três diagramas: as peças que o compõem, a viagem de uma ordem da chegada ao serviço, e o portão que impede qualquer um de chamar bem o que ninguém verificou.

### 1. Arquitetura

```mermaid
flowchart TB
  A["Ordem humana"] --> B["Fila com prioridade e ticket"]
  B --> C["Bell que acorda o papel certo"]
  C --> D["Produtor agente"]
  D --> E["Reportar com evidência no servidor"]
  E --> F["Verificador diferente do produtor"]
  F --> G["Registo de encerramento ou correcção"]
  G --> H["Lição higienizada neste cérebro público"]
```

### 2. Fluxo de trabalho / uso passo a passo

```mermaid
flowchart LR
  A["1. Capturar a ordem com prioridade"] --> B["2. Reivindicar uma missão por faixa"]
  B --> C["3. Executar e deixar um repo rt verificável"]
  C --> D["4. Notificar o verificador, nunca auto-aprovar"]
  D --> E["5. Receba o veredito: funciona ou fica corrigido"]
  E --> F["6. Pegue a próxima missão da fila"]
```

### 3. Verificação e qualidade

```mermaid
flowchart TB
  A["Entrega do produtor"] --> B{"O produtor e o verificador são diferentes?"}
  B -->|Não| C["Veredito inválido: revisão é reatribuída"]
  C --> A
  B -->|Sim.| D["Revisão contra a fonte, não o resumo"]
  D --> E{"Provas completas e reprodutíveis?"}
  E -->|Sim.| F["Encerramento registado com decisão"]
  E -->|Não| G["Observações específicas a fixar"]
  G --> A
```

## Ecossistema

- [agent-ops-verification](https://github.com/iglm/agent-ops-verification) — watchdog, leases, assinou veredictos
- [cola-restaurante-misiones](https://github.com/iglm/cola-restaurante-misiones) — Conselho de missão visual
- [gembridge-companion](https://github.com/iglm/gembridge-companion) — fila, prioridade, verificação
- [gembridge-companion-go](https://github.com/iglm/gembridge-companion-go) — o mesmo companion em Go, binário único
- [GemBridge (forcado)](https://github.com/iglm/GemBridge) — Gateway MCP
- [Catálogo de livros](https://github.com/iglm/lucas-mateo-books-catalog) — 115 livros com DOI s (corte 2026-12-11)
- [agro-field-tools](https://github.com/iglm/agro-field-tools) — ferramentas de campo
- [finca-bean-ledger](https://github.com/iglm/finca-bean-ledger) — contabilidade café-exploração

## Autor

**Lucas Mateo Tabares Franco** — Sevilla, Valle del Cauca, Colombia. Agronomista, autor de livros técnicos com DOI s, e construtor de sistemas de agentes verificáveis.

Web: https://lucasmateo.cloud · GitHub: https://github.com/iglm

<!-- donaciones-lucas-mateo -->
## Apoie este projeto

Este projeto é livre e de código aberto sob sua licença, e continuará assim. Se você achar útil e quiser apoiar o trabalho do Lucas Mateo Tabares Franco, você pode fazer uma doação voluntária. Doar não é necessário para usá-lo, não compra recursos ou suporte, e não altera a licença.

- **ID Binance Pay (UID Binance):** `73300140`

<details>
<summary>Doação de criptomoedas</summary>

- **USDT (rede BEP20 / BNB Smart Chain):** `0x21a82b85832c9bd69f09481ade36322aff25d125`
- **BTC (rede Bitcoin):** `16QGQmpUQBnkSLtwcQQk8oYvLP9Er6EJQT`
- **TRX (rede Tron / TRC20; depósito mínimo > 0.99 TRX):** `TT3zts896npdPcZgv8wTtJRQV7TJzSxaxv`

Use apenas a rede mostrada para cada ativo; o envio em outra rede pode causar perda de fundos.
</details>

## Licença

MIT. Use-o, adapte-o e cite a fonte. O método é compartilhado; dados privados não são.

---

*Fechamento (reveja 2026-12-13): ativo e mantido pela casa. Utilização: começar com `OBEDECE-PRIMERO.en.md` e siga apenas as ligações que sua missão precisa. Sem chaves, tokens, ou dados privados neste README; segredos vivem fora do repos itory, no cofre seguro. Autor: Lucas Mateo Tabares Franco.*

## Crédito e licença de origem

Graças a **Armorys** e os contribuintes de [MEIS](https://github.com/Armorys/MEIS), um projeto licenciado em MIT a partir do qual foram colhidas ideias para este companion. Nenhum código MEIS foi copiado ou executado; a implementação aqui é nossa. Aviso de origem: `Copyright (c) 2026 MEIS contributors`, licença MIT.

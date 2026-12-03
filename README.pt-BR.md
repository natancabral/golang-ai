# golang-ai

[English](README.md) | Português | [Español](README.es.md) | [Français](README.fr.md)

Este repositório é um passeio prático pelas ideias sobre as quais a maioria das aplicações modernas de IA é construída. Em vez de explicar RAG, fine-tuning, agentes e o resto de forma abstrata, cada ideia ganhou um pequeno projeto em Go que você pode rodar, quebrar, medir e adaptar. Todo projeto vem com dados de exemplo, uma ferramenta de linha de comando, testes unitários que rodam offline e um comando de avaliação que imprime números comparáveis entre modelos.

Os projetos são módulos Go independentes. Cada pasta tem seu próprio `go.mod`, usa só a biblioteca padrão e pode ser copiada para fora do repositório e usada sozinha. Todos compartilham o mesmo cliente de LLM (em `internal/llm`), duplicado de propósito em cada módulo para que nenhum dependa de outro.

## Os oito projetos

**01, RAG (geração aumentada por recuperação).** Modelos de linguagem não conhecem os documentos da sua empresa e, quando perguntados sobre eles, costumam inventar respostas plausíveis. O RAG resolve isso buscando primeiro nos seus documentos e entregando os trechos relevantes ao modelo junto com a pergunta. O projeto indexa as políticas de uma loja fictícia, recupera os melhores trechos e pede ao modelo que responda só com base neles, citando a fonte. [Leia mais](01-rag/README.pt-BR.md)

**02, Fine-tuning.** Às vezes o problema não é falta de conhecimento, e sim de comportamento: o modelo não classifica do jeito que você quer ou não responde no formato e no tom certos. O projeto pega um conjunto rotulado de tickets de suporte, valida, exporta nos formatos da OpenAI, do Gemini e do Ollama, e também treina de verdade um classificador local em Go puro para comparar com o uso de prompts. [Leia mais](02-fine-tuning/README.pt-BR.md)

**03, Prompt engineering.** Antes de treinar qualquer coisa, vale a pena perguntar melhor. O projeto implementa seis técnicas de prompt como templates (zero-shot, few-shot, persona, chain-of-thought, saída em JSON e self-consistency) e mede cada uma contra tarefas com gabarito. [Leia mais](03-prompt-engineering/README.pt-BR.md)

**04, Agentes de IA.** Um agente é um modelo rodando em um loop: ele decide qual ferramenta usar, olha o resultado e decide o próximo passo até atingir o objetivo. O projeto inclui calculadora, relógio, acesso a arquivos em sandbox, busca em notas e uma ferramenta HTTP restrita a uma lista de domínios, além de um benchmark com seis objetivos. [Leia mais](04-ai-agents/README.pt-BR.md)

**05, MCP (Model Context Protocol).** O MCP é um padrão aberto para conectar modelos a dados e ferramentas. Você escreve um servidor uma vez e qualquer aplicação compatível passa a usá-lo. O projeto implementa o protocolo do zero, traz um servidor de exemplo que expõe pedidos, documentos e um template de prompt, e um host que conecta qualquer modelo a ele. O servidor também funciona com o Claude Code e o Claude Desktop. [Leia mais](05-mcp/README.pt-BR.md)

**06, Function calling.** É o mecanismo que permite ao modelo dizer "chame esta função com estes argumentos" em JSON estruturado. O projeto define funções sobre um pequeno banco de pedidos, valida cada chamada contra seu JSON Schema, aplica as regras de negócio no código e devolve os erros de validação ao modelo para que ele se corrija. [Leia mais](06-function-calling/README.pt-BR.md)

**07, Embeddings e bancos vetoriais.** Embeddings transformam texto em vetores cuja distância reflete o significado, e bancos vetoriais buscam milhões deles rapidamente. O projeto implementa busca exata, um índice HNSW escrito do zero e um cliente para um servidor Qdrant de verdade, todos com a mesma interface, além de um benchmark de recall contra latência. [Leia mais](07-embeddings-vectordb/README.pt-BR.md)

**08, Guardrails.** Tudo o que fica na frente de usuários reais precisa de verificações antes e depois do modelo. O projeto detecta tentativas de prompt injection e jailbreak, mascara dados pessoais como CPF e cartão de crédito antes que cheguem ao modelo, mantém a conversa no assunto e detecta vazamento do system prompt na resposta. Ele é avaliado com os ataques usados para escrevê-lo e com um conjunto separado que nunca viu. [Leia mais](08-guardrails/README.pt-BR.md)

## Como as peças se encaixam

Num produto real essas ideias raramente aparecem sozinhas. Um assistente de suporte típico coloca guardrails na frente de tudo, usa um agente para decidir o que fazer, chama os sistemas internos por function calling ou por servidores MCP e responde dúvidas sobre políticas com RAG em cima de um banco vetorial. Os prompts são versionados e avaliados como código, e o fine-tuning entra depois, quando já há dados suficientes para justificá-lo.

```
usuário -> guardrails (08) -> agente (04) -> function calling (06) -> sistemas internos
                                          -> servidores MCP (05)   -> CRM, pedidos, documentos
                                          -> RAG (01)              -> banco vetorial (07)
prompts avaliados como código (03), modelos especializados quando necessário (02)
```

## Escolhendo o modelo

Todo comando aceita `-provider` e `-model`, ou as variáveis de ambiente `LLM_PROVIDER` e `LLM_MODEL`. Os embeddings são escolhidos à parte com `-embed` ou `EMBED_PROVIDER`.

| Provedor | Valor | Credencial | Modelo padrão | Embeddings |
|---|---|---|---|---|
| Mock offline | `mock` (padrão) | nenhuma | determinístico | hashing de palavras |
| Ollama (local) | `ollama` | nenhuma, `OLLAMA_HOST` opcional | `qwen2.5:1.5b` | `embeddinggemma-2:270m` |
| Anthropic Claude | `anthropic` | `ANTHROPIC_API_KEY` | `claude-sonnet-5-5` | não tem, use outro |
| OpenAI GPT | `openai` | `OPENAI_API_KEY` | `gpt-4o-mini` | `text-embedding-3-small` |
| Google Gemini | `gemini` | `GEMINI_API_KEY` | `gemini-2.5-flash` | `gemini-embedding-001` |

O mock permite rodar todos os comandos e testes sem internet nem chaves de API. As respostas dele são heurísticas simples, então ele serve para explorar o código, não para julgar qualidade.

## Como ficaram os números

Estes resultados vêm de um modelo local pequeno (`qwen2.5:1.5b`, cerca de 1 GB) rodando num notebook comum. Um modelo pequeno deixa o efeito de cada técnica fácil de enxergar. A saída completa de cada comando está em [results/ollama](results/ollama).

Com RAG o modelo acertou 10 de 10 perguntas sobre as políticas. Sem RAG acertou 2 e inventou preços e prazos para o resto. No projeto de fine-tuning, um classificador treinado em menos de um segundo chegou a 87,5% de acurácia e rodou quatro vezes mais rápido do que perguntar ao modelo, que fez 81% sem exemplos e 94% com alguns exemplos. O chain-of-thought levou o modelo de 0 para 5 acertos em 8 problemas de matemática com várias etapas, enquanto o self-consistency custou cinco vezes mais sem ir melhor. O agente cumpriu 4 dos 6 objetivos; ele falha quando precisa ler um arquivo e depois fazer contas com o que leu, que é exatamente onde modelos maiores fazem diferença. O function calling escolheu a função certa com argumentos válidos em 5 de 5 casos. O índice HNSW encontrou os mesmos vizinhos da busca exata sendo de 7 a 10 vezes mais rápido em 20 mil vetores. Os guardrails bloquearam 75% dos ataques inéditos só com regras e 88% com um segundo modelo atuando como juiz, sem bloquear nenhuma mensagem legítima.

Para comparar com modelos maiores, rode a mesma bateria com outro provedor:

```bash
ANTHROPIC_API_KEY=... make run-all PROVIDER=anthropic
OPENAI_API_KEY=...    make run-all PROVIDER=openai
GEMINI_API_KEY=...    make run-all PROVIDER=gemini
```

Cada execução grava um arquivo Markdown por projeto em `results/<provider>/`, para que os resultados de modelos diferentes possam ser lidos lado a lado.

## Requisitos

O único requisito obrigatório é o **Go 1.22 ou mais novo**. Só com o Go você compila tudo, roda todos os testes unitários e usa todos os comandos com o mock offline.

Para ter respostas reais você precisa do Ollama rodando localmente ou de uma chave de API da Anthropic, da OpenAI ou do Google. Para a configuração local usada nos resultados acima, conte com cerca de 2 GB livres em disco e 8 GB de RAM; não é preciso GPU. O Docker é opcional e só serve para rodar o Qdrant no projeto de banco vetorial. O `make` é prático, mas não obrigatório, já que cada alvo é só um loop de shell sobre as pastas dos projetos.

O código foi desenvolvido e testado no Linux com Go 1.26 e deve funcionar igual no macOS e no Windows.

## Instalação

Clone o repositório e confira se o Go está disponível:

```bash
git clone https://github.com/natancabral/golang-ai.git
cd golang-ai
go version
```

Não há dependências para baixar; todos os módulos usam apenas a biblioteca padrão.

Para modelos locais, instale o Ollama a partir de https://ollama.com e baixe os dois modelos usados por padrão:

```bash
ollama pull qwen2.5:1.5b
ollama pull embeddinggemma-2:270m
```

Para modelos na nuvem, exporte a chave do provedor que quiser usar, por exemplo `export ANTHROPIC_API_KEY=...`.

## Como rodar

Rode todos os testes unitários (offline, leva poucos segundos):

```bash
make test
```

Rode todas as demonstrações e avaliações e salve os resultados:

```bash
make run-all                      # mock offline, cerca de 30 segundos
make run-all PROVIDER=ollama      # modelos locais, de 15 a 20 minutos num notebook
```

Dá para limitar a alguns projetos ou trocar de modelo:

```bash
ONLY="01 06" scripts/run-all.sh ollama
LLM_MODEL=qwen2.5:7b scripts/run-all.sh ollama
```

Ou entre na pasta de qualquer projeto e use o comando dele diretamente:

```bash
cd 01-rag
go run ./cmd/rag ask -provider ollama -embed ollama "Em quantos dias posso pedir reembolso?"
```

O README de cada projeto explica os comandos, como ele funciona, como melhorá-lo e como aplicá-lo numa empresa.

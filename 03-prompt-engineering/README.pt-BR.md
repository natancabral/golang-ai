# 03, Prompt engineering

[English](README.md) | Português | [Español](README.es.md) | [Français](README.fr.md)

Prompt engineering é a prática de escrever instruções que tiram respostas melhores do mesmo modelo, sem treinar nada. É a alavanca mais barata que existe e normalmente a primeira que vale a pena usar. Também é fácil de fazer mal no chute, e por isso este projeto trata prompts como se trata código: cada técnica é um template, e cada uma é medida contra tarefas com resposta conhecida.

São seis técnicas. Zero-shot dá só a instrução. Few-shot adiciona exemplos resolvidos. A técnica de persona coloca um especialista no system prompt. Chain-of-thought pede ao modelo que raciocine passo a passo e escreva a resposta final numa última linha separada. A saída estruturada pede um JSON com um campo de raciocínio e outro de resposta. Self-consistency roda o chain-of-thought cinco vezes com um pouco de aleatoriedade e faz uma votação. As dezesseis tarefas em `data/tasks.jsonl` são oito problemas de matemática com várias etapas e pequenas pegadinhas e oito classificações de sentimento, algumas com ironia.

## O que aconteceu quando rodamos

Com o modelo local pequeno (`qwen2.5:1.5b`), zero-shot, few-shot e persona acertaram 0 dos 8 problemas de matemática. Chain-of-thought acertou 5 de 8, assim como self-consistency. O JSON estruturado acertou 4, em boa parte porque o campo de raciocínio funciona como um chain-of-thought disfarçado. Em sentimento, as técnicas simples já estavam em 7 de 8 e as elaboradas não ajudaram.

As lições são as de sempre. Problemas com várias etapas precisam de espaço para pensar, e pedir o raciocínio é o que dá esse espaço ao modelo. Exemplos de few-shot que mostram só a resposta não ensinam o caminho até ela. Self-consistency gastou cerca de cinco vezes mais tokens que o chain-of-thought simples e levou três minutos em vez de quarenta segundos, sem ir melhor neste modelo; técnicas caras precisam provar que valem. E em tarefas simples, raciocínio extra só aumenta o custo.

## Como usar

```bash
cd 03-prompt-engineering
go test ./...

go run ./cmd/prompteng list                                          # técnicas disponíveis
go run ./cmd/prompteng show -technique chain-of-thought -kind math   # mostra o prompt exato
go run ./cmd/prompteng run -provider ollama -technique few-shot -kind sentiment "Chegou rápido, mas quebrado."
go run ./cmd/prompteng compare -provider ollama -v                   # tabela completa e cada resposta
go run ./cmd/prompteng compare -provider anthropic -kind math
go run ./cmd/prompteng compare -provider ollama -technique self-consistency
```

O `show` é o melhor ponto de partida, porque mostra exatamente o que cada técnica envia ao modelo. O `compare` gera uma tabela com o acerto por tipo de tarefa, a média de tokens e o tempo total, para pesar qualidade e custo juntos.

Para adicionar suas tarefas, acrescente linhas em `data/tasks.jsonl` com `kind`, `input` e `answer`. Para um tipo novo de tarefa, como extrair campos de um e-mail, adicione a instrução e os exemplos em `prompt/prompt.go` e ensine a função `Parse` a ler a resposta.

## Como funciona

Cada técnica é um par de templates `text/template` do Go (system e usuário) mais algumas configurações: se pede JSON, a temperatura e o número de amostras. O avaliador monta o prompt, chama o modelo, extrai a resposta final e compara com a esperada, com uma pequena tolerância para números escritos como "39,80" ou "39.8".

Extrair a resposta é metade do trabalho. Pedir ao modelo que termine com uma linha como `Resposta: 85` é o que torna o chain-of-thought mensurável e utilizável por um programa que só precisa do número. O parser procura essa linha primeiro, depois um campo `answer` em JSON e, por fim, o último número do texto.

## Como melhorar

Seja específico sobre para quem é a resposta, o formato, o tamanho, o idioma e o que fazer quando faltar informação. Separe instruções de dados com delimitadores claros, o que também ajuda contra prompt injection. Dê exemplos que mostram o raciocínio, não só o resultado. Peça saída estruturada sempre que outro programa for ler a resposta. Peça raciocínio em tarefas de várias etapas e deixe de fora nas triviais. Use temperatura zero em tarefas com uma única resposta certa. Mantenha os prompts versionados e rode o `compare` a cada mudança, porque prompts pioram de formas difíceis de perceber só lendo. E teste com mais de um modelo, já que o que funciona num modelo grande pode falhar num pequeno.

Alguns experimentos que valem a pena aqui: criar uma técnica que junte few-shot com chain-of-thought, usando exemplos que incluem o raciocínio, e ver se ela supera o chain-of-thought puro; rodar o `compare` com dois ou três provedores e montar uma tabela de acerto contra custo; mudar o número de amostras do self-consistency para três e para nove.

## Como aplicar numa empresa

É nos prompts que acontece a maior parte do trabalho diário de qualidade em produtos de IA. Eles definem o tom e a estrutura das respostas do atendimento, a extração de dados de e-mails e documentos para JSON, a classificação e triagem antes de alguém pensar em fine-tuning, e os relatórios e resumos que precisam seguir um layout fixo.

Times que fazem isso bem mantêm uma biblioteca de prompts versionada, com dono e histórico de mudanças, um conjunto de avaliação com trinta a cem casos reais para cada prompt importante (o `tasks.jsonl` é um modelo pequeno disso), rodam essa avaliação automaticamente antes de publicar uma mudança e fazem testes A/B em produção contra métricas de negócio como taxa de resolução e satisfação. Também acompanham a quantidade de tokens por chamada, já que chain-of-thought e self-consistency multiplicam a conta.

Dois alertas. Prompt não é barreira de segurança; um usuário determinado consegue passar por cima das instruções, e é disso que trata o projeto 08. E prompts muito longos ficam caros e frágeis; quando um prompt chega a várias páginas, geralmente é sinal de que o conhecimento deveria estar num RAG ou o comportamento num fine-tuning. Atualizações de modelo também podem quebrar prompts que funcionavam, mais um motivo para manter a avaliação rodando.

## Requisitos e execução

Go 1.22 ou mais novo, sem dependências externas. Para resultados reais, Ollama com `qwen2.5:1.5b` ou uma chave de API da Anthropic, da OpenAI ou do Google. Um `compare` completo no modelo local leva uns cinco minutos, a maior parte no self-consistency. Nesta pasta, `go test ./...` roda os testes e `go run ./cmd/prompteng` lista os comandos.

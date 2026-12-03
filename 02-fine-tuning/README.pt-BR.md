# 02, Fine-tuning

[English](README.md) | Português | [Español](README.es.md) | [Français](README.fr.md)

Fine-tuning é ensinar um comportamento ao modelo mostrando exemplos. Você junta pares de "entrada" e "saída ideal", e o treino ajusta o modelo para reproduzir aquele padrão: um jeito de classificar, um formato de resposta, um tom de voz. A regra que vale guardar é que o fine-tuning ensina forma e o RAG ensina fatos. Se você quer que o modelo conheça sua política de reembolso, use RAG. Se quer que ele responda sempre em JSON, no tom da marca, separando os tickets do jeito que seu time de suporte faz, aí é trabalho para fine-tuning.

Este projeto percorre o ciclo inteiro com 48 tickets de suporte da loja fictícia NovaTech, rotulados em quatro categorias: cobrança, entrega, técnico e cancelamento. Ele valida o conjunto de dados, exporta nos formatos da OpenAI, do Gemini e do Ollama, pode enviar um treino real para a OpenAI e também treina localmente, em Go puro, um pequeno classificador para que você compare todas as opções no mesmo conjunto de teste sem gastar nada.

## O que aconteceu quando rodamos

Os dados foram divididos em 32 tickets para treino e 16 para teste, mantendo a mesma proporção de cada categoria nos dois. Perguntar ao modelo local (`qwen2.5:1.5b`) só com a lista de categorias acertou 81%. Colocar oito exemplos no prompt levou a 94%. Um modelo customizado no Ollama com os mesmos exemplos embutidos também chegou a 94%. O classificador treinado localmente sobre embeddings chegou a 87,5%, foi treinado em menos de um segundo e classificou todo o conjunto de teste em um segundo, contra quatro.

Com apenas 32 exemplos, colocar alguns deles no prompt já resolve, o que é uma conclusão comum e útil: tente primeiro a opção barata. O classificador treinado fica atraente conforme o volume cresce, porque depois de treinado custa quase nada por chamada e melhora à medida que você adiciona dados.

## Como usar

```bash
cd 02-fine-tuning
go test ./...

go run ./cmd/finetune validate                            # textos vazios, duplicados, rótulos, balanceamento
go run ./cmd/finetune train -embed ollama                 # treina o classificador local e mostra a matriz de confusão
go run ./cmd/finetune predict -embed ollama "meu boleto não abre"
go run ./cmd/finetune ollama-create -name novatech-suporte
go run ./cmd/finetune compare -provider ollama -embed ollama -custom novatech-suporte
```

Para preparar um fine-tuning de verdade, exporte o conjunto de treino no formato do seu provedor:

```bash
go run ./cmd/finetune export -format openai -out data/out/openai.jsonl
go run ./cmd/finetune export -format gemini -out data/out/gemini.jsonl
go run ./cmd/finetune export -format ollama -out data/out/Modelfile
```

E para treinar de fato na OpenAI (isso tem custo):

```bash
export OPENAI_API_KEY=...
go run ./cmd/finetune submit-openai -base-model gpt-4o-mini-2024-07-18
go run ./cmd/finetune status-openai -job ftjob-XXXX
go run ./cmd/finetune compare -provider openai -model ft:gpt-4o-mini-2024-07-18:sua-org::XXXX -embed openai
```

Para usar seus próprios dados, troque `data/tickets.jsonl` por linhas como `{"text": "...", "label": "..."}` e ajuste a lista de rótulos, as descrições e as respostas da marca em `finetune/dataset.go`. Rode o `validate` antes de qualquer coisa. Flags úteis: `-epochs`, `-lr`, `-test` (a fração separada para teste), `-seed` e `-shots`.

## Como funciona

`finetune/dataset.go` carrega e valida os dados e faz a divisão estratificada. `finetune/export.go` escreve os formatos dos provedores; a saída que o modelo aprende a produzir é um JSON com a categoria e uma resposta curta no tom da marca, de modo que o mesmo conjunto ensina classificação e estilo. `finetune/classifier.go` é uma regressão logística multinomial treinada com gradiente descendente e regularização L2. `finetune/llmclassify.go` pede a categoria ao modelo, interpreta a resposta e monta a matriz de confusão, e `finetune/remote.go` conversa com a API de fine-tuning da OpenAI e com o Ollama.

O classificador local é a forma mais barata de fine-tuning que existe, muitas vezes chamada de linear probing. O modelo de embeddings fica congelado, já que ele entende o texto, e só se treina uma camada final que leva o vetor até a categoria. Roda em qualquer CPU.

Vale deixar claro: o `ollama-create` não altera nenhum peso. Ele cria um modelo que carrega consigo o system prompt e os exemplos. Isso é útil para padronizar o comportamento localmente e como base de comparação, mas não é fine-tuning de verdade.

## Como melhorar

Os maiores ganhos vêm dos dados. De cinquenta a cem exemplos reais por categoria mudam o resultado muito mais do que qualquer parâmetro, e exemplos tirados de tickets reais valem mais do que inventados. Leia a matriz de confusão: ela mostra exatamente quais categorias se misturam, e a causa costuma ser rotulagem ambígua, como "quero meu dinheiro de volta" ficando entre cobrança e cancelamento. Escreva um guia de rotulagem com exemplos e contraexemplos para esses casos de fronteira.

Embeddings melhores (`-embed openai` ou `-embed gemini`) costumam ajudar o classificador. Use a confiança devolvida pelo `predict` e mande para uma pessoa tudo o que ficar abaixo de uns 60%. Rode com valores diferentes de `-seed` para ver quanto a acurácia varia; com poucos dados a variação é maior do que parece.

O fine-tuning de verdade compensa quando exemplos no prompt já não bastam, quando o prompt ficou longo e caro, quando o formato de saída precisa ser muito rígido, ou quando você quer que um modelo menor e mais barato se comporte como um maior. Para modelos abertos, o JSONL exportado pode ser usado com ferramentas de LoRA como Unsloth ou Axolotl, e o resultado pode voltar para o Ollama.

## Como aplicar numa empresa

Os usos típicos são triagem de tickets e e-mails, sinalização para moderação e compliance, extração de campos de notas fiscais e contratos para um JSON fixo e padronização do tom das respostas aos clientes. Para conhecimento sobre a empresa, use RAG; um modelo ajustado não memoriza fatos de forma confiável e fica desatualizado assim que uma política muda.

Um processo sensato começa com rótulos claros e um guia de rotulagem, depois dados reais sem informações pessoais (o projeto 08 mascara CPF, e-mail e cartão), depois um conjunto de teste que nunca entra no treino. Meça primeiro a base sem exemplos e com poucos exemplos, porque muitas vezes ela já basta. Treine, compare no mesmo conjunto de teste e só promova o modelo novo se ele ganhar com folga. Em produção, confira amostras das previsões, fique de olho em tipos novos de ticket que o modelo nunca viu e retreine de tempos em tempos.

O treino em si é barato; o custo está em curar os dados. Um modelo ajustado fica preso ao modelo base, então trocar de provedor significa treinar de novo. Acerto perfeito no treino com resultado ruim no teste é overfitting, geralmente por dados de menos ou repetitivos demais. E dados de clientes usados no treino precisam de base legal pela LGPD, mais um motivo para anonimizar antes.

## Requisitos e execução

Go 1.22 ou mais novo, sem dependências externas. O classificador local precisa de um modelo de embeddings (Ollama com `embeddinggemma-2:270m`, ou chave da OpenAI ou do Gemini); o embedder de mock também funciona para experimentar. As comparações com modelo de linguagem precisam do Ollama com `qwen2.5:1.5b` ou de uma chave de API. Enviar um treino real exige chave da OpenAI e tem custo. Nesta pasta, `go test ./...` roda os testes e `go run ./cmd/finetune` lista os comandos.

# 01, RAG (geração aumentada por recuperação)

[English](README.md) | Português | [Español](README.es.md) | [Français](README.fr.md)

Um modelo de linguagem só sabe o que estava nos dados de treino. Pergunte a ele sobre a política de reembolso da sua empresa e ele não vai dizer "não sei"; vai produzir algo que parece certo. O RAG é a solução confiável mais simples para isso: antes de responder, o sistema busca nos seus próprios documentos, escolhe os trechos que importam e os coloca no prompt, com a instrução de responder só a partir desse material e citar de onde veio.

Este projeto faz exatamente isso com as políticas de uma loja fictícia de eletrônicos chamada NovaTech. Os documentos em `data/docs` descrevem reembolso, frete, garantia, horário de atendimento e um programa de fidelidade, com números específicos que nenhum modelo teria como saber. Assim fica fácil ver quando o modelo está lendo e quando está chutando.

## O que aconteceu quando rodamos

Com um modelo local pequeno (`qwen2.5:1.5b`) e embeddings locais (`embeddinggemma-2:270m`), fizemos dez perguntas com resposta conhecida, primeiro sem RAG e depois com RAG. Sem RAG o modelo acertou 2. Disse que a garantia estendida custa R$ 199,90 (custa 9% do valor do produto), que o frete grátis para o Nordeste começa em R$ 100 (começa em R$ 499) e que a garantia cobre quedas (não cobre). Com RAG acertou as 10, e a busca encontrou o documento certo entre os três primeiros resultados em todas elas.

## Como usar

```bash
cd 01-rag
go test ./...                                         # offline, não precisa de modelos

go run ./cmd/rag ingest -embed ollama                 # divide e gera embeddings dos documentos
go run ./cmd/rag search -embed ollama "frete grátis nordeste"
go run ./cmd/rag ask -provider ollama -embed ollama -show-context "Quanto custa a garantia NovaCare?"
go run ./cmd/rag ask -provider ollama -embed ollama -no-rag "Quanto custa a garantia NovaCare?"
go run ./cmd/rag eval -provider ollama -embed ollama  # dez perguntas, com e sem RAG
```

O `search` mostra o que a busca encontra sem chamar nenhum modelo, e é a primeira coisa a verificar quando uma resposta sai errada. O `ask -no-rag` faz a mesma pergunta sem contexto, para você ver o modelo inventando. O `eval` roda todas as perguntas dos dois jeitos e imprime uma tabela.

Os mesmos comandos funcionam com modelos na nuvem, por exemplo `-provider anthropic -embed ollama` ou `-provider openai -embed openai`. Também dá para mudar como os documentos são cortados com `-chunk` e `-overlap`, quantos trechos entram no prompt com `-k`, e misturar busca por palavra-chave à busca vetorial com `-hybrid 0.3`.

Para usar seus próprios documentos, coloque arquivos `.md` ou `.txt` numa pasta e passe `-docs sua-pasta -index sua-pasta/index.json` em todos os comandos. PDFs e arquivos do Word precisam ser convertidos para texto antes, com ferramentas como `pdftotext` ou `pandoc`. Escreva algumas perguntas com as respostas esperadas no mesmo formato de `data/eval.jsonl` e rode `eval -eval-file`, assim você tem um número para melhorar.

## Como funciona

A indexação acontece uma vez. Cada documento é dividido em pedaços de frases inteiras, com cerca de sessenta palavras cada, e as últimas frases de um pedaço se repetem no começo do próximo para que um fato que fica na fronteira nunca seja cortado ao meio. Cada pedaço vira um vetor e é salvo em `data/index.json`. A primeira versão deste projeto cortava o texto por quantidade de palavras, e às vezes o modelo recebia "...em até 21" num pedaço e "dias" no outro; dividir por frases resolveu isso.

Na hora da pergunta, ela também vira vetor, os pedaços mais próximos por similaridade de cosseno são escolhidos e o prompt é montado com as regras, depois um bloco CONTEXTO com cada pedaço identificado como `[garantia.md#0]`, e por fim a pergunta. As regras mandam o modelo usar só o contexto, citar o identificador do trecho usado e dizer que não sabe quando a resposta não está lá. Essa última instrução é o que transforma alucinação em um "não sei" honesto.

O código fica em `rag/rag.go` (divisão, indexação, busca e prompt), `rag/eval.go` (a avaliação) e `cmd/rag/main.go` (a linha de comando). Os provedores de modelo e de embeddings vêm de `internal/llm`.

## Como melhorar

Meça sempre antes e depois de uma mudança; o comando `eval` existe para isso. Se o documento certo não aparece nos resultados, o problema é a recuperação, e as alavancas de sempre são um modelo de embeddings melhor, um `-k` maior ou a busca híbrida. A busca híbrida ajuda muito com códigos, nomes de produtos e siglas, que os embeddings tratam mal. Se o trecho certo é recuperado e a resposta continua errada, o problema é o modelo ou o prompt, e um modelo maior ou instruções mais rígidas costumam resolver.

Algumas melhorias não estão implementadas aqui e são bons próximos passos. O re-ranking busca vinte trechos e pede a um modelo para escolher os três melhores. A reescrita da pergunta transforma um "e para o Nordeste?" numa pergunta completa antes de buscar, o que importa assim que existe histórico de conversa. Filtros por metadados restringem a busca por produto, data ou permissões do usuário. Um banco vetorial de verdade, como o do projeto 07, vira necessário a partir de dezenas de milhares de pedaços. Por fim, a avaliação daqui só confere palavras-chave, e por isso aceitou "Não, a garantia cobre quedas" como certa só porque contém "não". Um segundo modelo atuando como juiz, perguntando se cada resposta é sustentada pelo trecho citado, dá um número muito mais honesto.

## Como aplicar numa empresa

O RAG costuma ser o primeiro projeto de IA nas empresas porque o valor é imediato e o risco é baixo. Robôs de atendimento respondem a partir do FAQ e das políticas oficiais. Assistentes internos respondem dúvidas de RH e de TI com base no manual do colaborador. Times de vendas consultam fichas técnicas e tabelas de preço. Jurídico e compliance buscam em contratos e normas e recebem a cláusula exata. Times de engenharia fazem perguntas sobre runbooks e documentos de arquitetura.

Em produção o fluxo costuma ser assim: uma rotina agendada busca os documentos onde eles estiverem (Drive, Confluence, SharePoint, um banco de dados), extrai o texto, divide, gera os embeddings e grava tudo num banco vetorial junto com metadados como a fonte, a data e quem pode ler. O serviço de chat então aplica os guardrails de entrada, reescreve a pergunta se precisar, busca com filtro de permissão, reordena os resultados, chama o modelo, verifica a saída e devolve a resposta com links para as fontes. Cada pergunta, os trechos usados, a resposta e o feedback do usuário ficam registrados.

Alguns problemas aparecem em quase toda implantação real. As permissões precisam ser aplicadas na própria busca, senão o assistente cita tranquilamente um documento que o usuário não pode abrir. Versões antigas de uma política esquecidas no índice geram respostas contraditórias, então os documentos precisam de data de vigência e as versões antigas precisam sair. Dados pessoais não devem ser indexados sem motivo e base legal. Os tokens de contexto dominam o custo, então o tamanho do pedaço e o `k` afetam diretamente a conta. E o RAG só responde o que está escrito; se a política é ambígua, a resposta também será.

Um jeito realista de começar é escolher um caso de uso com documentos já organizados, juntar de trinta a cinquenta perguntas reais com as respostas corretas, rodar este projeto com dois ou três modelos, ajustar a divisão e a busca até a recuperação passar de 90%, e então fazer um piloto interno com feedback e registros antes de pensar em escala.

## Requisitos e execução

O Go 1.22 ou mais novo é o único requisito para compilar e rodar os testes; o módulo não tem dependências externas. Para respostas reais você precisa do Ollama com `qwen2.5:1.5b` e `embeddinggemma-2:270m` baixados (cerca de 1,3 GB de disco, 8 GB de RAM recomendados) ou de uma chave de API da Anthropic, da OpenAI ou do Google. Nesta pasta, `go test ./...` roda os testes e `go run ./cmd/rag` lista os comandos disponíveis.

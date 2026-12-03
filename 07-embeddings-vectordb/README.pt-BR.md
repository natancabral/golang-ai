# 07, Embeddings e bancos vetoriais

[English](README.md) | Português | [Español](README.es.md) | [Français](README.fr.md)

Um modelo de embeddings transforma um trecho de texto numa lista de números, um vetor, organizada de forma que textos com significado parecido fiquem próximos. "Fone sem fio" e "headphone bluetooth" quase não têm palavras em comum, mas os vetores deles apontam praticamente na mesma direção. É isso que permite que um software busque pelo significado, e não pelas palavras exatas, e é o motor por trás do RAG, da busca semântica, das recomendações e da detecção de duplicados.

Depois de ter os vetores, é preciso achar os mais próximos rapidamente. Comparar a consulta com todos os vetores guardados funciona para alguns milhares de itens, mas fica lento com milhões. Os bancos vetoriais resolvem isso com índices aproximados, e o mais usado é o HNSW, um grafo em camadas. As camadas de cima têm poucos nós e ligações longas, boas para atravessar o espaço rápido; a camada de baixo tem todos os nós e ligações curtas, boas para a precisão. A busca começa no topo, anda gulosamente em direção à consulta e termina com uma busca local cuidadosa na base.

Este projeto tem três implementações com a mesma interface: uma busca exata que compara com tudo, um índice HNSW escrito do zero e um cliente para um servidor Qdrant de verdade. Ele suporta filtros por metadados e gravação em disco, e traz uma demonstração de busca semântica num pequeno catálogo de produtos e um benchmark que mede quantos vizinhos verdadeiros cada índice encontra (recall) e quanto tempo cada busca leva.

## O que aconteceu quando rodamos

Com o modelo local de embeddings (`embeddinggemma-2:270m`), "fone de ouvido sem fio" e "headphone bluetooth" tiveram similaridade 0,93, assim como "cafeteira elétrica" e "máquina de café", enquanto fones contra cafeteiras ficaram por volta de 0,80. Buscar no catálogo "algo para ouvir música enquanto corro" trouxe primeiro o fone esportivo resistente ao suor, embora os dois textos não compartilhem nenhuma palavra relevante. Uma busca por "quero mais segurança em casa" restrita à categoria casa trouxe primeiro a câmera de segurança, depois o aspirador robô e a fechadura digital.

Com 20 mil vetores aleatórios de 128 dimensões, a busca exata levou entre 1 e 1,8 milissegundo por consulta. O HNSW com `efSearch` igual a 64 encontrou exatamente os mesmos cinco vizinhos mais próximos em todas as consultas, levando cerca de 0,15 milissegundo, entre sete e dez vezes mais rápido. Com `efSearch` em 16 foi ainda mais rápido e encontrou 95,5% deles. O preço é o tempo de construção (de cinco a oito segundos) e a memória extra usada pelo grafo.

A primeira versão do índice chegava a só 86% de recall em dados agrupados, porque cada nó novo simplesmente se ligava aos vizinhos mais próximos, e os grupos densos acabavam isolados uns dos outros. Trocar pela heurística de seleção de vizinhos do artigo original do HNSW resolveu: um candidato só é ligado se estiver mais perto do nó novo do que de qualquer vizinho já escolhido, o que espalha as ligações em direções diferentes. Com essa mudança o recall foi para 100%.

## Como usar

```bash
cd 07-embeddings-vectordb
go test ./...
go test -bench . -run '^$' ./vector

go run ./cmd/vectordb similarity -embed ollama "fone sem fio" "headphone bluetooth" "cafeteira" "máquina de café"
go run ./cmd/vectordb search -embed ollama "algo para ouvir música enquanto corro"
go run ./cmd/vectordb search -embed ollama -backend hnsw -k 3 "presente para gamer"
go run ./cmd/vectordb search -embed ollama -category casa "quero mais segurança"
go run ./cmd/vectordb bench -n 100000 -dim 256 -efs 16,64,256 -m 32
```

O `similarity` imprime uma matriz de similaridade entre os textos que você passar, que é o jeito mais rápido de criar intuição sobre um modelo de embeddings. O `search` gera os embeddings do catálogo uma vez, guarda em cache e busca nele com o backend escolhido e um filtro de categoria opcional. O `bench` gera vetores aleatórios agrupados e compara a busca exata com o HNSW em vários valores de `efSearch`.

Para usar o Qdrant no lugar do índice em memória, suba um servidor com Docker e passe `-backend qdrant`:

```bash
docker run -d -p 6333:6333 qdrant/qdrant
go run ./cmd/vectordb search -backend qdrant -embed ollama "presente para gamer"
QDRANT_URL=http://localhost:6333 go test -run Qdrant -v ./vector
```

Você pode trocar o modelo de embeddings com `-embed mock`, `ollama`, `openai` ou `gemini`. O mock só faz hash das palavras, então não faz ideia de que duas palavras diferentes podem significar a mesma coisa; compará-lo com um modelo de verdade deixa o valor dos embeddings bem concreto.

## Como funciona

O `vector/store.go` define a interface `Store` (inserir ou atualizar, buscar com filtro, contar) e a busca exata, que guarda só os k melhores resultados durante a varredura em vez de ordenar tudo. O `vector/hnsw.go` é o grafo HNSW. Seus três parâmetros são `M`, o número de ligações por nó (mais ligações, melhor recall, mais memória); `efConstruction`, o quanto ele procura ao construir; e `efSearch`, o quanto procura ao responder, que é o botão que troca velocidade por qualidade. Os filtros são aplicados depois de uma busca ampliada e, quando sobram poucos resultados depois do filtro, o código cai para uma busca exata nos itens filtrados. O `vector/qdrant.go` implementa a mesma interface sobre a API REST do Qdrant, com distância de cosseno e metadados guardados como payload. Todos os vetores são normalizados, então a similaridade de cosseno é só um produto interno.

## Como melhorar

A escolha do modelo de embeddings importa mais do que qualquer outra coisa. Teste dois ou três com os seus dados e, para português ou outros idiomas que não o inglês, confirme que eles são multilíngues. Use sempre o mesmo modelo para indexar e para consultar; misturar deixa as distâncias sem sentido, e é por isso que este projeto guarda o cache do catálogo separado por modelo. Ajuste o `efSearch` até o recall ficar bom o bastante, medindo com dados parecidos com os seus. A busca híbrida, que mistura vetores com pontuação por palavras-chave, ajuda com códigos, nomes e siglas.

Algumas melhorias ficam como exercício. A quantização guarda cada número em um byte em vez de quatro e reduz a memória em cerca de quatro vezes. O grafo HNSW é reconstruído a partir dos itens salvos na inicialização; salvar o próprio grafo deixaria a inicialização instantânea. E o índice não permite apagar ou substituir um vetor, o que o Qdrant permite.

## Como aplicar numa empresa

Os usos mais comuns são a busca semântica numa loja virtual ou numa intranet, a etapa de recuperação de um sistema de RAG (projeto 01), recomendações de "produtos parecidos", encontrar tickets ou cadastros duplicados procurando pares acima de um limiar de similaridade, classificação barata com um classificador sobre embeddings (projeto 02) e detecção de anomalias, sinalizando itens longe de todos os grupos.

A escolha do banco depende principalmente do volume e do que você já opera. Se você já usa PostgreSQL e espera até alguns milhões de vetores, o pgvector mantém tudo num lugar só, com transações e SQL. Para dezenas de milhões de vetores, filtros ricos e escala horizontal, motores dedicados como Qdrant, Weaviate ou Milvus servem melhor. Serviços gerenciados como o Pinecone tiram o trabalho de operação. Um índice em memória como o deste projeto serve para protótipos, alguns milhares de itens ou dispositivos de borda.

Alguns fatos operacionais merecem planejamento. Gerar embeddings custa dinheiro por token, ou tempo de CPU e GPU se for local, então só reprocesse o que mudou. A memória é mais ou menos o número de vetores vezes as dimensões vezes quatro bytes, mais o grafo: um milhão de vetores de 768 dimensões ocupa uns 3 GB. Trocar o modelo de embeddings significa reindexar tudo, então versione seus índices. E guarde metadados de permissão para que as buscas possam ser filtradas por cliente ou por usuário desde o começo.

## Requisitos e execução

Go 1.22 ou mais novo, sem dependências externas. O benchmark e os testes não precisam de mais nada. A busca semântica precisa de um modelo de embeddings: Ollama com `embeddinggemma-2:270m`, ou chave da OpenAI ou do Gemini; o mock funciona offline, mas não entende sinônimos. O Qdrant é opcional e precisa de Docker. Nesta pasta, `go test ./...` roda os testes e `go run ./cmd/vectordb` lista os comandos.

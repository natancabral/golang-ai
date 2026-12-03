# 07, Embeddings y bases de datos vectoriales

[English](README.md) | [Português](README.pt-BR.md) | Español | [Français](README.fr.md)

Un modelo de embeddings convierte un texto en una lista de números, un vector, organizada de modo que los textos con significado parecido queden cerca. "Auriculares inalámbricos" y "cascos bluetooth" casi no comparten palabras, pero sus vectores apuntan prácticamente en la misma dirección. Eso es lo que permite buscar por significado en lugar de por palabras exactas, y es el motor de RAG, la búsqueda semántica, las recomendaciones y la detección de duplicados.

Una vez que tienes vectores, necesitas encontrar los más cercanos rápidamente. Comparar la consulta con todos los vectores guardados funciona con unos pocos miles de elementos, pero se vuelve lento con millones. Las bases vectoriales lo resuelven con índices aproximados, y el más usado es HNSW, un grafo por capas. Las capas superiores tienen pocos nodos y enlaces largos, buenos para cruzar el espacio deprisa; la capa inferior tiene todos los nodos y enlaces cortos, buenos para la precisión. La búsqueda empieza arriba, avanza de forma voraz hacia la consulta y termina con una búsqueda local cuidadosa en la base.

Este proyecto tiene tres implementaciones con la misma interfaz: una búsqueda exacta que compara con todo, un índice HNSW escrito desde cero y un cliente para un servidor Qdrant real. Admite filtros por metadatos y guardado en disco, e incluye una demostración de búsqueda semántica sobre un pequeño catálogo de productos y un benchmark que mide cuántos vecinos verdaderos encuentra cada índice (recall) y cuánto tarda cada búsqueda.

## Qué pasó al ejecutarlo

Con el modelo local de embeddings (`embeddinggemma-2:270m`), "fone de ouvido sem fio" y "headphone bluetooth" obtuvieron una similitud de 0,93, igual que "cafeteira elétrica" y "máquina de café", mientras que auriculares frente a cafeteras quedaron alrededor de 0,80. Buscar en el catálogo "algo para escuchar música mientras corro" devolvió primero los auriculares deportivos resistentes al sudor, aunque los dos textos no comparten ninguna palabra relevante. Una búsqueda de "más seguridad en casa" limitada a la categoría hogar devolvió primero la cámara de seguridad, luego el robot aspirador y la cerradura digital.

Con 20.000 vectores aleatorios de 128 dimensiones, la búsqueda exacta tardó entre 1 y 1,8 milisegundos por consulta. HNSW con `efSearch` en 64 encontró exactamente los mismos cinco vecinos más cercanos en todas las consultas tardando unos 0,15 milisegundos, entre siete y diez veces más rápido. Con `efSearch` en 16 fue aún más rápido y encontró el 95,5% de ellos. El precio es el tiempo de construcción (de cinco a ocho segundos) y la memoria extra que usa el grafo.

La primera versión del índice solo alcanzaba un 86% de recall con datos agrupados, porque cada nodo nuevo se enlazaba simplemente con sus vecinos más cercanos y los grupos densos acababan aislados entre sí. Cambiar a la heurística de selección de vecinos del artículo original de HNSW lo resolvió: un candidato solo se enlaza si está más cerca del nodo nuevo que de cualquier vecino ya elegido, lo que reparte los enlaces en direcciones distintas. Con ese cambio el recall llegó al 100%.

## Cómo usarlo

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

`similarity` imprime una matriz de similitud entre los textos que le pases, la forma más rápida de hacerse una idea de un modelo de embeddings. `search` calcula los embeddings del catálogo una vez, los guarda en caché y busca en ellos con el backend elegido y un filtro de categoría opcional. `bench` genera vectores aleatorios agrupados y compara la búsqueda exacta con HNSW en varios valores de `efSearch`.

Para usar Qdrant en lugar del índice en memoria, arranca un servidor con Docker y pasa `-backend qdrant`:

```bash
docker run -d -p 6333:6333 qdrant/qdrant
go run ./cmd/vectordb search -backend qdrant -embed ollama "presente para gamer"
QDRANT_URL=http://localhost:6333 go test -run Qdrant -v ./vector
```

Puedes cambiar de modelo de embeddings con `-embed mock`, `ollama`, `openai` o `gemini`. El mock solo hace hash de las palabras, así que no sabe que dos palabras distintas pueden significar lo mismo; compararlo con un modelo real hace muy concreto el valor de los embeddings.

## Cómo funciona

`vector/store.go` define la interfaz `Store` (insertar o actualizar, buscar con filtro, contar) y la búsqueda exacta, que guarda solo los k mejores resultados mientras recorre en lugar de ordenarlo todo. `vector/hnsw.go` es el grafo HNSW. Sus tres parámetros son `M`, el número de enlaces por nodo (más enlaces, mejor recall, más memoria); `efConstruction`, cuánto busca al construir; y `efSearch`, cuánto busca al responder, que es el mando que intercambia velocidad por calidad. Los filtros se aplican tras una búsqueda ampliada y, cuando quedan muy pocos resultados después del filtro, el código recurre a una búsqueda exacta sobre los elementos filtrados. `vector/qdrant.go` implementa la misma interfaz sobre la API REST de Qdrant, con distancia coseno y metadatos guardados como payload. Todos los vectores están normalizados, así que la similitud coseno es solo un producto escalar.

## Cómo mejorarlo

La elección del modelo de embeddings importa más que cualquier otra cosa. Prueba dos o tres con tus propios datos y, para español, portugués u otros idiomas distintos del inglés, asegúrate de que sean multilingües. Usa siempre el mismo modelo para indexar y para consultar; mezclarlos deja las distancias sin sentido, y por eso este proyecto guarda la caché del catálogo por separado para cada modelo. Ajusta `efSearch` hasta que el recall sea suficiente, midiendo con datos parecidos a los tuyos. La búsqueda híbrida, que combina vectores con puntuación por palabras clave, ayuda con códigos, nombres y siglas.

Algunas mejoras quedan como ejercicio. La cuantización guarda cada número en un byte en lugar de cuatro y reduce la memoria unas cuatro veces. El grafo HNSW se reconstruye a partir de los elementos guardados al arrancar; guardar el propio grafo haría el arranque instantáneo. Y el índice no permite borrar ni sustituir un vector, cosa que Qdrant sí permite.

## Cómo aplicarlo en una empresa

Los usos más habituales son la búsqueda semántica en una tienda online o una intranet, el paso de recuperación de un sistema RAG (proyecto 01), las recomendaciones de "productos similares", encontrar tickets o registros de clientes duplicados buscando pares por encima de un umbral de similitud, la clasificación barata con un clasificador sobre embeddings (proyecto 02) y la detección de anomalías, señalando elementos alejados de todos los grupos.

Elegir la base de datos depende sobre todo del volumen y de lo que ya tienes en marcha. Si ya usas PostgreSQL y esperas hasta unos pocos millones de vectores, pgvector lo mantiene todo en un solo lugar, con transacciones y SQL. Para decenas de millones de vectores, filtros ricos y escalado horizontal, encajan mejor motores dedicados como Qdrant, Weaviate o Milvus. Los servicios gestionados como Pinecone eliminan el trabajo de operación. Un índice en memoria como el de este proyecto sirve para prototipos, unos pocos miles de elementos o dispositivos en el borde.

Hay algunos datos operativos que conviene planificar. Generar embeddings cuesta dinero por token, o tiempo de CPU y GPU si se hace en local, así que reprocesa solo lo que cambió. La memoria es aproximadamente el número de vectores por las dimensiones por cuatro bytes, más el grafo: un millón de vectores de 768 dimensiones ocupa unos 3 GB. Cambiar de modelo de embeddings obliga a reindexarlo todo, así que versiona tus índices. Y guarda metadatos de permisos para poder filtrar las búsquedas por cliente o por usuario desde el principio.

## Requisitos y ejecución

Go 1.22 o más reciente, sin dependencias externas. El benchmark y las pruebas no necesitan nada más. La búsqueda semántica necesita un modelo de embeddings: Ollama con `embeddinggemma-2:270m`, o una clave de OpenAI o Gemini; el mock funciona sin conexión pero no entiende sinónimos. Qdrant es opcional y necesita Docker. En esta carpeta, `go test ./...` ejecuta las pruebas y `go run ./cmd/vectordb` muestra los comandos.

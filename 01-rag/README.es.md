# 01, RAG (generación aumentada por recuperación)

[English](README.md) | [Português](README.pt-BR.md) | Español | [Français](README.fr.md)

Un modelo de lenguaje solo sabe lo que había en sus datos de entrenamiento. Pregúntale por la política de reembolsos de tu empresa y no dirá "no lo sé"; producirá algo que suena correcto. RAG es la solución fiable más sencilla: antes de responder, el sistema busca en tus propios documentos, elige los fragmentos que importan y los pone en el prompt, con la instrucción de responder solo a partir de ese material y citar de dónde viene.

Este proyecto hace exactamente eso con las políticas de una tienda ficticia de electrónica llamada NovaTech. Los documentos de `data/docs` describen reembolsos, envíos, garantía, horarios de atención y un programa de fidelidad, con cifras concretas que ningún modelo podría conocer de antemano. Así es fácil ver cuándo el modelo lee y cuándo adivina.

## Qué pasó al ejecutarlo

Con un modelo local pequeño (`qwen2.5:1.5b`) y embeddings locales (`embeddinggemma-2:270m`), hicimos diez preguntas de respuesta conocida, primero sin RAG y después con RAG. Sin RAG el modelo acertó 2. Dijo que la garantía extendida cuesta R$ 199,90 (cuesta el 9% del precio del producto), que el envío gratis al Nordeste empieza en R$ 100 (empieza en R$ 499) y que la garantía cubre caídas (no las cubre). Con RAG acertó las 10, y la búsqueda encontró el documento correcto entre los tres primeros resultados en todos los casos.

## Cómo usarlo

```bash
cd 01-rag
go test ./...                                         # sin conexión, no necesita modelos

go run ./cmd/rag ingest -embed ollama                 # divide y genera embeddings de los documentos
go run ./cmd/rag search -embed ollama "frete grátis nordeste"
go run ./cmd/rag ask -provider ollama -embed ollama -show-context "Quanto custa a garantia NovaCare?"
go run ./cmd/rag ask -provider ollama -embed ollama -no-rag "Quanto custa a garantia NovaCare?"
go run ./cmd/rag eval -provider ollama -embed ollama  # diez preguntas, con y sin RAG
```

`search` muestra lo que encuentra la búsqueda sin llamar a ningún modelo, y es lo primero que hay que revisar cuando una respuesta sale mal. `ask -no-rag` hace la misma pregunta sin contexto, para que veas al modelo inventar. `eval` ejecuta todas las preguntas de las dos maneras e imprime una tabla.

Los mismos comandos funcionan con modelos en la nube, por ejemplo `-provider anthropic -embed ollama` o `-provider openai -embed openai`. También puedes cambiar cómo se cortan los documentos con `-chunk` y `-overlap`, cuántos fragmentos entran en el prompt con `-k`, y mezclar búsqueda por palabras clave con la vectorial usando `-hybrid 0.3`.

Para usar tus propios documentos, pon archivos `.md` o `.txt` en una carpeta y pasa `-docs tu-carpeta -index tu-carpeta/index.json` a cada comando. Los PDF y archivos de Word deben convertirse antes a texto, con herramientas como `pdftotext` o `pandoc`. Escribe algunas preguntas con sus respuestas esperadas en el mismo formato que `data/eval.jsonl` y ejecuta `eval -eval-file`, así tendrás un número que mejorar.

## Cómo funciona

La indexación ocurre una sola vez. Cada documento se divide en fragmentos de frases completas, de unas sesenta palabras, y las últimas frases de un fragmento se repiten al principio del siguiente para que un dato situado en el límite nunca quede partido. Cada fragmento se convierte en un vector y se guarda en `data/index.json`. La primera versión de este proyecto cortaba el texto por número de palabras, y a veces el modelo recibía "...hasta 21" en un fragmento y "días" en el siguiente; dividir por frases lo resolvió.

Al preguntar, la pregunta también se convierte en vector, se eligen los fragmentos más cercanos por similitud de coseno y el prompt se arma con las reglas, después un bloque CONTEXTO con cada fragmento etiquetado como `[garantia.md#0]`, y por último la pregunta. Las reglas piden al modelo usar solo el contexto, citar la etiqueta del fragmento usado y decir que no lo sabe cuando la respuesta no está ahí. Esa última instrucción es la que convierte las alucinaciones en un "no lo sé" honesto.

El código está en `rag/rag.go` (división, indexación, búsqueda y prompt), `rag/eval.go` (la evaluación) y `cmd/rag/main.go` (la línea de comandos). Los proveedores de modelos y embeddings vienen de `internal/llm`.

## Cómo mejorarlo

Mide siempre antes y después de un cambio; para eso existe el comando `eval`. Si el documento correcto no aparece en los resultados, el problema es la recuperación, y las palancas habituales son un mejor modelo de embeddings, un `-k` mayor o la búsqueda híbrida. La búsqueda híbrida ayuda mucho con códigos, nombres de productos y siglas, que los embeddings manejan mal. Si se recupera el fragmento correcto y la respuesta sigue mal, el problema es el modelo o el prompt, y un modelo más grande o instrucciones más estrictas suelen resolverlo.

Algunas mejoras no están implementadas aquí y son buenos siguientes pasos. El re-ranking recupera veinte fragmentos y pide a un modelo elegir los tres mejores. Reescribir la pregunta convierte un "¿y para el Nordeste?" en una pregunta completa antes de buscar, algo importante en cuanto hay historial de conversación. Los filtros por metadatos limitan la búsqueda por producto, fecha o permisos del usuario. Una base vectorial de verdad, como la del proyecto 07, se vuelve necesaria a partir de decenas de miles de fragmentos. Por último, la evaluación de aquí solo comprueba palabras clave, por eso aceptó "No, la garantía cubre caídas" como correcta solo porque contiene "no". Un segundo modelo como juez, que pregunte si cada respuesta está respaldada por el fragmento citado, da un número mucho más honesto.

## Cómo aplicarlo en una empresa

RAG suele ser el primer proyecto de IA en las empresas porque el valor es inmediato y el riesgo es bajo. Los bots de atención responden a partir de las preguntas frecuentes y las políticas oficiales. Los asistentes internos responden dudas de RRHH y de TI con el manual del empleado. Los equipos de ventas consultan fichas técnicas y listas de precios. Legal y cumplimiento buscan en contratos y normativas y obtienen la cláusula exacta. Los equipos de ingeniería preguntan sobre runbooks y documentos de arquitectura.

En producción el flujo suele ser así: un proceso programado recoge los documentos donde estén (Drive, Confluence, SharePoint, una base de datos), extrae el texto, lo divide, calcula los embeddings y los guarda en una base vectorial junto con metadatos como la fuente, la fecha y quién puede leerlos. El servicio de chat aplica los guardrails de entrada, reescribe la pregunta si hace falta, busca con filtro de permisos, reordena, llama al modelo, revisa la salida y devuelve la respuesta con enlaces a las fuentes. Cada pregunta, los fragmentos usados, la respuesta y la valoración del usuario quedan registrados.

Algunos problemas aparecen en casi todos los despliegues reales. Los permisos deben aplicarse en la propia búsqueda; si no, el asistente citará sin problema un documento que el usuario no puede abrir. Las versiones antiguas de una política olvidadas en el índice generan respuestas contradictorias, así que los documentos necesitan fecha de vigencia y hay que retirar las versiones viejas. Los datos personales no deberían indexarse sin motivo y base legal. Los tokens de contexto dominan el coste, por lo que el tamaño del fragmento y `k` afectan directamente a la factura. Y RAG solo responde lo que está escrito; si la política es ambigua, la respuesta también lo será.

Una forma realista de empezar es elegir un caso de uso con documentos ya ordenados, reunir entre treinta y cincuenta preguntas reales con sus respuestas correctas, ejecutar este proyecto con dos o tres modelos, ajustar la división y la búsqueda hasta que la recuperación supere el 90%, y luego hacer un piloto interno con valoraciones y registros antes de pensar en escalar.

## Requisitos y ejecución

Go 1.22 o más reciente es el único requisito para compilar y ejecutar las pruebas; el módulo no tiene dependencias externas. Para respuestas reales necesitas Ollama con `qwen2.5:1.5b` y `embeddinggemma-2:270m` descargados (unos 1,3 GB de disco, 8 GB de RAM recomendados) o una clave de API de Anthropic, OpenAI o Google. En esta carpeta, `go test ./...` ejecuta las pruebas y `go run ./cmd/rag` muestra los comandos disponibles.

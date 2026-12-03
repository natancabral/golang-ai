# golang-ai

[English](README.md) | [Português](README.pt-BR.md) | Español | [Français](README.fr.md)

Este repositorio es un recorrido práctico por las ideas sobre las que se construyen la mayoría de las aplicaciones modernas de IA. En lugar de explicar RAG, fine-tuning, agentes y lo demás de forma abstracta, cada idea tiene su propio proyecto pequeño en Go que puedes ejecutar, romper, medir y adaptar. Cada proyecto incluye datos de ejemplo, una herramienta de línea de comandos, pruebas unitarias que funcionan sin conexión y un comando de evaluación que imprime números comparables entre modelos.

Los proyectos son módulos Go independientes. Cada carpeta tiene su propio `go.mod`, usa solo la biblioteca estándar y puede copiarse fuera del repositorio y usarse por separado. Todos comparten el mismo cliente de LLM (en `internal/llm`), duplicado a propósito en cada módulo para que ninguno dependa de otro.

## Los ocho proyectos

**01, RAG (generación aumentada por recuperación).** Los modelos de lenguaje no conocen los documentos de tu empresa y, cuando se les pregunta por ellos, suelen inventar respuestas plausibles. RAG lo resuelve buscando primero en tus documentos y entregando los fragmentos relevantes al modelo junto con la pregunta. El proyecto indexa las políticas de una tienda ficticia, recupera los mejores fragmentos y pide al modelo que responda solo a partir de ellos, citando la fuente. [Leer más](01-rag/README.es.md)

**02, Fine-tuning.** A veces el problema no es la falta de conocimiento sino el comportamiento: el modelo no clasifica como quieres o no responde con el formato y el tono adecuados. El proyecto toma un conjunto etiquetado de tickets de soporte, lo valida, lo exporta en los formatos de OpenAI, Gemini y Ollama, y además entrena de verdad un clasificador local en Go puro para compararlo con el uso de prompts. [Leer más](02-fine-tuning/README.es.md)

**03, Prompt engineering.** Antes de entrenar nada, conviene preguntar mejor. El proyecto implementa seis técnicas de prompt como plantillas (zero-shot, few-shot, rol, chain-of-thought, salida en JSON y self-consistency) y mide cada una con tareas de respuesta conocida. [Leer más](03-prompt-engineering/README.es.md)

**04, Agentes de IA.** Un agente es un modelo que funciona en bucle: decide qué herramienta usar, mira el resultado y decide el siguiente paso hasta cumplir el objetivo. El proyecto incluye calculadora, reloj, acceso a archivos en un sandbox, búsqueda en notas y una herramienta HTTP limitada a una lista de dominios, además de un benchmark con seis objetivos. [Leer más](04-ai-agents/README.es.md)

**05, MCP (Model Context Protocol).** MCP es un estándar abierto para conectar modelos con datos y herramientas. Escribes un servidor una vez y cualquier aplicación compatible puede usarlo. El proyecto implementa el protocolo desde cero, incluye un servidor de ejemplo que expone pedidos, documentos y una plantilla de prompt, y un host que conecta cualquier modelo con él. El servidor también funciona con Claude Code y Claude Desktop. [Leer más](05-mcp/README.es.md)

**06, Function calling.** Es el mecanismo que permite al modelo decir "llama a esta función con estos argumentos" en JSON estructurado. El proyecto define funciones sobre una pequeña base de pedidos, valida cada llamada contra su JSON Schema, aplica las reglas de negocio en el código y devuelve los errores de validación al modelo para que se corrija. [Leer más](06-function-calling/README.es.md)

**07, Embeddings y bases de datos vectoriales.** Los embeddings convierten texto en vectores cuya distancia refleja el significado, y las bases vectoriales buscan millones de ellos rápidamente. El proyecto implementa búsqueda exacta, un índice HNSW escrito desde cero y un cliente para un servidor Qdrant real, todos con la misma interfaz, además de un benchmark de recall frente a latencia. [Leer más](07-embeddings-vectordb/README.es.md)

**08, Guardrails.** Todo lo que se pone frente a usuarios reales necesita controles antes y después del modelo. El proyecto detecta intentos de prompt injection y jailbreak, enmascara datos personales como el CPF brasileño y tarjetas de crédito antes de que lleguen al modelo, mantiene la conversación en su tema y detecta filtraciones del system prompt en la respuesta. Se evalúa con los ataques usados para escribirlo y con un conjunto aparte que nunca ha visto. [Leer más](08-guardrails/README.es.md)

## Cómo encajan las piezas

En un producto real estas ideas rara vez aparecen solas. Un asistente de soporte típico pone guardrails delante de todo, usa un agente para decidir qué hacer, llama a los sistemas internos mediante function calling o servidores MCP y responde preguntas sobre políticas con RAG sobre una base vectorial. Los prompts se versionan y evalúan como código, y el fine-tuning llega después, cuando ya hay datos suficientes para justificarlo.

```
usuario -> guardrails (08) -> agente (04) -> function calling (06) -> sistemas internos
                                          -> servidores MCP (05)   -> CRM, pedidos, documentos
                                          -> RAG (01)              -> base vectorial (07)
prompts evaluados como código (03), modelos especializados cuando hace falta (02)
```

## Elegir el modelo

Todos los comandos aceptan `-provider` y `-model`, o las variables de entorno `LLM_PROVIDER` y `LLM_MODEL`. Los embeddings se eligen aparte con `-embed` o `EMBED_PROVIDER`.

| Proveedor | Valor | Credencial | Modelo por defecto | Embeddings |
|---|---|---|---|---|
| Mock sin conexión | `mock` (por defecto) | ninguna | determinista | hashing de palabras |
| Ollama (local) | `ollama` | ninguna, `OLLAMA_HOST` opcional | `qwen2.5:1.5b` | `embeddinggemma-2:270m` |
| Anthropic Claude | `anthropic` | `ANTHROPIC_API_KEY` | `claude-sonnet-5-5` | no tiene, usa otro |
| OpenAI GPT | `openai` | `OPENAI_API_KEY` | `gpt-4o-mini` | `text-embedding-3-small` |
| Google Gemini | `gemini` | `GEMINI_API_KEY` | `gemini-2.5-flash` | `gemini-embedding-001` |

El mock permite ejecutar todos los comandos y pruebas sin red ni claves de API. Sus respuestas son heurísticas simples, así que sirve para explorar el código, no para juzgar la calidad.

## Cómo quedaron los números

Estos resultados vienen de un modelo local pequeño (`qwen2.5:1.5b`, unos 1 GB) en un portátil normal. Un modelo pequeño hace que el efecto de cada técnica sea fácil de ver. La salida completa de cada comando está en [results/ollama](results/ollama).

Con RAG el modelo respondió bien 10 de 10 preguntas sobre las políticas. Sin RAG acertó 2 e inventó precios y plazos en el resto. En el proyecto de fine-tuning, un clasificador entrenado en menos de un segundo alcanzó un 87,5% de precisión y fue cuatro veces más rápido que preguntar al modelo, que logró un 81% sin ejemplos y un 94% con algunos ejemplos. El chain-of-thought llevó al modelo de 0 a 5 aciertos en 8 problemas de matemáticas de varios pasos, mientras que self-consistency costó cinco veces más sin mejorar. El agente cumplió 4 de sus 6 objetivos; falla cuando tiene que leer un archivo y luego calcular con lo leído, que es justo donde los modelos grandes marcan la diferencia. El function calling eligió la función correcta con argumentos válidos en 5 de 5 casos. El índice HNSW encontró los mismos vecinos que la búsqueda exacta siendo entre 7 y 10 veces más rápido con 20.000 vectores. Los guardrails bloquearon el 75% de los ataques nunca vistos solo con reglas y el 88% con un segundo modelo como juez, sin bloquear ningún mensaje legítimo.

Para comparar con modelos más grandes, ejecuta la misma batería con otro proveedor:

```bash
ANTHROPIC_API_KEY=... make run-all PROVIDER=anthropic
OPENAI_API_KEY=...    make run-all PROVIDER=openai
GEMINI_API_KEY=...    make run-all PROVIDER=gemini
```

Cada ejecución escribe un archivo Markdown por proyecto en `results/<provider>/`, para poder leer los resultados de distintos modelos uno al lado del otro.

## Requisitos

El único requisito obligatorio es **Go 1.22 o más reciente**. Solo con Go puedes compilar todo, ejecutar todas las pruebas unitarias y usar todos los comandos con el mock sin conexión.

Para obtener respuestas reales necesitas Ollama ejecutándose localmente o una clave de API de Anthropic, OpenAI o Google. Para la configuración local usada en los resultados anteriores, calcula unos 2 GB libres en disco y 8 GB de RAM; no hace falta GPU. Docker es opcional y solo se usa para ejecutar Qdrant en el proyecto de base vectorial. `make` es cómodo pero no obligatorio, ya que cada objetivo es un simple bucle de shell sobre las carpetas.

El código se desarrolló y probó en Linux con Go 1.26 y debería funcionar igual en macOS y Windows.

## Instalación

Clona el repositorio y comprueba que Go está disponible:

```bash
git clone https://github.com/natancabral/golang-ai.git
cd golang-ai
go version
```

No hay dependencias que descargar; todos los módulos usan solo la biblioteca estándar.

Para modelos locales, instala Ollama desde https://ollama.com y descarga los dos modelos que se usan por defecto:

```bash
ollama pull qwen2.5:1.5b
ollama pull embeddinggemma-2:270m
```

Para modelos en la nube, exporta la clave del proveedor que quieras usar, por ejemplo `export ANTHROPIC_API_KEY=...`.

## Ejecución

Ejecuta todas las pruebas unitarias (sin conexión, tarda unos segundos):

```bash
make test
```

Ejecuta todas las demostraciones y evaluaciones y guarda los resultados:

```bash
make run-all                      # mock sin conexión, unos 30 segundos
make run-all PROVIDER=ollama      # modelos locales, de 15 a 20 minutos en un portátil
```

Puedes limitar la ejecución a algunos proyectos o cambiar de modelo:

```bash
ONLY="01 06" scripts/run-all.sh ollama
LLM_MODEL=qwen2.5:7b scripts/run-all.sh ollama
```

O entra en la carpeta de cualquier proyecto y usa su comando directamente. Los datos de ejemplo (una tienda brasileña de electrónica ficticia) están en portugués, así que las preguntas funcionan mejor en portugués:

```bash
cd 01-rag
go run ./cmd/rag ask -provider ollama -embed ollama "Em quantos dias posso pedir reembolso?"
```

El README de cada proyecto explica sus comandos, cómo funciona, cómo mejorarlo y cómo aplicarlo en una empresa.

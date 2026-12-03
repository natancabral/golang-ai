# 03, Prompt engineering

[English](README.md) | [Português](README.pt-BR.md) | Español | [Français](README.fr.md)

El prompt engineering es la práctica de escribir instrucciones que obtienen mejores respuestas del mismo modelo, sin entrenar nada. Es la palanca más barata que tienes y normalmente la primera que vale la pena usar. También es fácil hacerlo mal a ojo, y por eso este proyecto trata los prompts como se trata el código: cada técnica es una plantilla, y cada una se mide con tareas de respuesta conocida.

Hay seis técnicas. Zero-shot da solo la instrucción. Few-shot añade ejemplos resueltos. La técnica de rol pone una persona experta en el system prompt. Chain-of-thought pide al modelo que razone paso a paso y escriba la respuesta final en una última línea aparte. La salida estructurada pide un JSON con un campo de razonamiento y otro de respuesta. Self-consistency ejecuta chain-of-thought cinco veces con algo de aleatoriedad y hace una votación. Las dieciséis tareas de `data/tasks.jsonl` son ocho problemas de matemáticas de varios pasos con pequeñas trampas y ocho clasificaciones de sentimiento, algunas sarcásticas.

## Qué pasó al ejecutarlo

Con el modelo local pequeño (`qwen2.5:1.5b`), zero-shot, few-shot y rol acertaron 0 de los 8 problemas de matemáticas. Chain-of-thought acertó 5 de 8, igual que self-consistency. El JSON estructurado acertó 4, en buena parte porque su campo de razonamiento funciona como un chain-of-thought disfrazado. En sentimiento, las técnicas simples ya estaban en 7 de 8 y las elaboradas no ayudaron.

Las lecciones son las habituales. Los problemas de varios pasos necesitan espacio para pensar, y pedir el razonamiento es lo que da ese espacio al modelo. Los ejemplos de few-shot que solo muestran la respuesta no enseñan el camino hasta ella. Self-consistency gastó unas cinco veces más tokens que el chain-of-thought simple y tardó tres minutos en lugar de cuarenta segundos, sin mejorar en este modelo; las técnicas caras tienen que demostrar que valen la pena. Y en tareas simples, el razonamiento extra solo añade coste.

## Cómo usarlo

```bash
cd 03-prompt-engineering
go test ./...

go run ./cmd/prompteng list                                          # técnicas disponibles
go run ./cmd/prompteng show -technique chain-of-thought -kind math   # muestra el prompt exacto
go run ./cmd/prompteng run -provider ollama -technique few-shot -kind sentiment "Chegou rápido, mas quebrado."
go run ./cmd/prompteng compare -provider ollama -v                   # tabla completa y cada respuesta
go run ./cmd/prompteng compare -provider anthropic -kind math
go run ./cmd/prompteng compare -provider ollama -technique self-consistency
```

`show` es el mejor punto de partida, porque muestra exactamente lo que cada técnica envía al modelo. `compare` genera una tabla con el acierto por tipo de tarea, la media de tokens y el tiempo total, para valorar calidad y coste a la vez.

Para añadir tus tareas, agrega líneas a `data/tasks.jsonl` con `kind`, `input` y `answer`. Para un tipo nuevo de tarea, como extraer campos de un correo, añade su instrucción y sus ejemplos en `prompt/prompt.go` y enseña a la función `Parse` a leer la respuesta.

## Cómo funciona

Cada técnica es un par de plantillas `text/template` de Go (system y usuario) más algunos ajustes: si pide JSON, la temperatura y el número de muestras. El evaluador construye el prompt, llama al modelo, extrae la respuesta final y la compara con la esperada, con una pequeña tolerancia para números escritos como "39,80" o "39.8".

Extraer la respuesta es la mitad del trabajo. Pedir al modelo que termine con una línea como `Resposta: 85` es lo que hace que el chain-of-thought sea medible y útil para un programa que solo necesita el número. El parser busca primero esa línea, después un campo `answer` en JSON y, en último caso, el último número del texto.

## Cómo mejorarlo

Sé específico sobre para quién es la respuesta, su formato, su longitud, su idioma y qué hacer cuando falta información. Separa instrucciones y datos con delimitadores claros, lo que además ayuda contra el prompt injection. Da ejemplos que muestren el razonamiento, no solo el resultado. Pide salida estructurada siempre que otro programa vaya a leer la respuesta. Pide razonamiento en tareas de varios pasos y omítelo en las triviales. Usa temperatura cero en tareas con una única respuesta correcta. Guarda los prompts en control de versiones y vuelve a ejecutar `compare` tras cada cambio, porque los prompts empeoran de maneras difíciles de notar leyéndolos. Y prueba con más de un modelo, ya que lo que funciona en uno grande puede fallar en uno pequeño.

Algunos experimentos que merecen la pena: crear una técnica que combine few-shot y chain-of-thought, con ejemplos que incluyan el razonamiento, y ver si supera al chain-of-thought puro; ejecutar `compare` con dos o tres proveedores y construir una tabla de acierto frente a coste; cambiar el número de muestras de self-consistency a tres y a nueve.

## Cómo aplicarlo en una empresa

En los prompts ocurre la mayor parte del trabajo diario de calidad en los productos de IA. Definen el tono y la estructura de las respuestas de atención al cliente, la extracción de datos de correos y documentos a JSON, la clasificación y el triaje antes de que nadie piense en fine-tuning, y los informes y resúmenes que deben seguir un formato fijo.

Los equipos que lo hacen bien mantienen una biblioteca de prompts versionada, con responsable e historial de cambios, un conjunto de evaluación de treinta a cien casos reales para cada prompt importante (`tasks.jsonl` es un modelo pequeño de esto), ejecutan esa evaluación automáticamente antes de publicar un cambio y hacen pruebas A/B en producción con métricas de negocio como la tasa de resolución y la satisfacción. También vigilan los tokens por llamada, porque chain-of-thought y self-consistency multiplican la factura.

Dos advertencias. Un prompt no es una barrera de seguridad; un usuario decidido puede saltarse las instrucciones, y de eso trata el proyecto 08. Y los prompts muy largos se vuelven caros y frágiles; cuando un prompt ocupa varias páginas, suele ser señal de que el conocimiento debería estar en RAG o el comportamiento en un fine-tuning. Las actualizaciones de modelo también pueden romper prompts que antes funcionaban, otro motivo para mantener la evaluación en marcha.

## Requisitos y ejecución

Go 1.22 o más reciente, sin dependencias externas. Para resultados reales, Ollama con `qwen2.5:1.5b` o una clave de API de Anthropic, OpenAI o Google. Un `compare` completo con el modelo local tarda unos cinco minutos, la mayor parte en self-consistency. En esta carpeta, `go test ./...` ejecuta las pruebas y `go run ./cmd/prompteng` muestra los comandos.

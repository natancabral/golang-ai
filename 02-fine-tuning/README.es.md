# 02, Fine-tuning

[English](README.md) | [Português](README.pt-BR.md) | Español | [Français](README.fr.md)

Hacer fine-tuning es enseñar un comportamiento a un modelo mostrándole ejemplos. Reúnes pares de "entrada" y "salida ideal", y el entrenamiento ajusta el modelo para que reproduzca ese patrón: una forma de clasificar, un formato de respuesta, un tono de voz. La regla que conviene recordar es que el fine-tuning enseña la forma y RAG enseña los hechos. Si quieres que el modelo conozca tu política de reembolsos, usa RAG. Si quieres que responda siempre en JSON, con el tono de tu marca, clasificando los tickets como lo hace tu equipo de soporte, eso es trabajo para el fine-tuning.

Este proyecto recorre el ciclo completo con 48 tickets de soporte de la tienda ficticia NovaTech, etiquetados en cuatro categorías: cobros (`cobranca`), entrega (`entrega`), técnico (`tecnico`) y cancelación (`cancelamento`). Valida el conjunto de datos, lo exporta en los formatos de OpenAI, Gemini y Ollama, puede enviar un entrenamiento real a OpenAI y además entrena localmente, en Go puro, un pequeño clasificador para que compares todas las opciones con el mismo conjunto de prueba sin gastar nada.

## Qué pasó al ejecutarlo

Los datos se dividieron en 32 tickets de entrenamiento y 16 de prueba, manteniendo la misma proporción de cada categoría en ambos. Preguntar al modelo local (`qwen2.5:1.5b`) solo con la lista de categorías acertó el 81%. Añadir ocho ejemplos al prompt lo subió al 94%. Un modelo personalizado en Ollama con los mismos ejemplos incorporados también llegó al 94%. El clasificador entrenado localmente sobre embeddings llegó al 87,5%, se entrenó en menos de un segundo y clasificó todo el conjunto de prueba en un segundo en lugar de cuatro.

Con solo 32 ejemplos, poner algunos en el prompt ya es suficiente, una conclusión habitual y útil: prueba primero la opción barata. El clasificador entrenado resulta atractivo cuando crece el volumen, porque una vez entrenado casi no cuesta nada por llamada y mejora a medida que añades datos.

## Cómo usarlo

```bash
cd 02-fine-tuning
go test ./...

go run ./cmd/finetune validate                            # textos vacíos, duplicados, etiquetas, equilibrio
go run ./cmd/finetune train -embed ollama                 # entrena el clasificador local y muestra la matriz de confusión
go run ./cmd/finetune predict -embed ollama "meu boleto não abre"
go run ./cmd/finetune ollama-create -name novatech-suporte
go run ./cmd/finetune compare -provider ollama -embed ollama -custom novatech-suporte
```

Para preparar un fine-tuning real, exporta el conjunto de entrenamiento en el formato de tu proveedor:

```bash
go run ./cmd/finetune export -format openai -out data/out/openai.jsonl
go run ./cmd/finetune export -format gemini -out data/out/gemini.jsonl
go run ./cmd/finetune export -format ollama -out data/out/Modelfile
```

Y para entrenar de verdad en OpenAI (tiene coste):

```bash
export OPENAI_API_KEY=...
go run ./cmd/finetune submit-openai -base-model gpt-4o-mini-2024-07-18
go run ./cmd/finetune status-openai -job ftjob-XXXX
go run ./cmd/finetune compare -provider openai -model ft:gpt-4o-mini-2024-07-18:tu-org::XXXX -embed openai
```

Para usar tus propios datos, sustituye `data/tickets.jsonl` por líneas como `{"text": "...", "label": "..."}` y ajusta la lista de etiquetas, sus descripciones y las respuestas de marca en `finetune/dataset.go`. Ejecuta `validate` antes que nada. Opciones útiles: `-epochs`, `-lr`, `-test` (la parte reservada para prueba), `-seed` y `-shots`.

## Cómo funciona

`finetune/dataset.go` carga y valida los datos y hace la división estratificada. `finetune/export.go` escribe los formatos de cada proveedor; la salida que el modelo aprende a producir es un JSON con la categoría y una respuesta breve con el tono de la marca, de modo que el mismo conjunto enseña clasificación y estilo. `finetune/classifier.go` es una regresión logística multinomial entrenada con descenso de gradiente y regularización L2. `finetune/llmclassify.go` pide la categoría al modelo, interpreta la respuesta y construye la matriz de confusión, y `finetune/remote.go` se comunica con la API de fine-tuning de OpenAI y con Ollama.

El clasificador local es la forma más barata de fine-tuning que existe, a menudo llamada linear probing. El modelo de embeddings se queda congelado, porque ya entiende el texto, y solo se entrena una capa final que lleva el vector a la categoría. Funciona en cualquier CPU.

Conviene dejar algo claro: `ollama-create` no cambia ningún peso. Crea un modelo que lleva consigo el system prompt y los ejemplos. Es útil para estandarizar el comportamiento en local y como punto de comparación, pero no es un fine-tuning real.

## Cómo mejorarlo

Las mayores mejoras vienen de los datos. Entre cincuenta y cien ejemplos reales por categoría cambian el resultado mucho más que cualquier parámetro, y los ejemplos sacados de tickets reales valen más que los inventados. Lee la matriz de confusión: muestra exactamente qué categorías se mezclan, y la causa suele ser un etiquetado ambiguo, como "quiero que me devuelvan el dinero", que queda entre cobros y cancelación. Escribe una guía de etiquetado con ejemplos y contraejemplos para esos casos límite.

Unos embeddings mejores (`-embed openai` o `-embed gemini`) suelen ayudar al clasificador. Usa la confianza que devuelve `predict` y deriva a una persona todo lo que quede por debajo de un 60% aproximadamente. Ejecuta con distintos valores de `-seed` para ver cuánto varía la precisión; con pocos datos la variación es mayor de lo que parece.

El fine-tuning real vale la pena cuando los ejemplos en el prompt ya no bastan, cuando el prompt se ha vuelto largo y caro, cuando el formato de salida debe ser muy estricto o cuando quieres que un modelo más pequeño y barato se comporte como uno grande. Con modelos abiertos, el JSONL exportado sirve para herramientas de LoRA como Unsloth o Axolotl, y el resultado puede volver a cargarse en Ollama.

## Cómo aplicarlo en una empresa

Los usos típicos son la clasificación de tickets y correos, las alertas de moderación y cumplimiento, la extracción de campos de facturas y contratos a un JSON fijo y la homogeneización del tono de las respuestas a clientes. Para el conocimiento de la empresa, usa RAG; un modelo ajustado no memoriza hechos de forma fiable y queda desactualizado en cuanto cambia una política.

Un proceso sensato empieza con etiquetas claras y una guía de etiquetado, después datos reales sin información personal (el proyecto 08 enmascara CPF, correos y tarjetas) y después un conjunto de prueba que nunca entra en el entrenamiento. Mide primero la línea base sin ejemplos y con pocos ejemplos, porque a menudo ya es suficiente. Entrena, compara con el mismo conjunto de prueba y solo promociona el modelo nuevo si gana con claridad. En producción, revisa muestras de las predicciones, vigila tipos nuevos de tickets que el modelo nunca ha visto y vuelve a entrenar periódicamente.

El entrenamiento en sí es barato; el coste está en preparar los datos. Un modelo ajustado queda ligado a su modelo base, así que cambiar de proveedor implica entrenar de nuevo. Un acierto perfecto en entrenamiento con malos resultados en prueba es sobreajuste, normalmente por datos escasos o repetitivos. Y los datos de clientes usados para entrenar necesitan base legal según leyes como el RGPD o la LGPD, otro motivo para anonimizar antes.

## Requisitos y ejecución

Go 1.22 o más reciente, sin dependencias externas. El clasificador local necesita un modelo de embeddings (Ollama con `embeddinggemma-2:270m`, o una clave de OpenAI o Gemini); el embedder de mock también sirve para experimentar. Las comparaciones con un modelo de lenguaje necesitan Ollama con `qwen2.5:1.5b` o una clave de API. Enviar un entrenamiento real requiere una clave de OpenAI y tiene coste. En esta carpeta, `go test ./...` ejecuta las pruebas y `go run ./cmd/finetune` muestra los comandos.

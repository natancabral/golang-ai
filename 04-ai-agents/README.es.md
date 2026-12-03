# 04, Agentes de IA

[English](README.md) | [Português](README.pt-BR.md) | Español | [Français](README.fr.md)

Un chatbot responde; un agente actúa. Un agente es un modelo de lenguaje que funciona dentro de un bucle. Recibe un objetivo, decide qué herramienta usar, mira el resultado, decide el siguiente paso y continúa hasta poder dar una respuesta final. Para sumar los pedidos retrasados de una hoja de cálculo, por ejemplo, primero lee el archivo, después pasa los números correctos a una calculadora y solo entonces responde.

Este proyecto implementa ese bucle en Go junto con algunas herramientas: una calculadora con su propio analizador de expresiones, un reloj, lectura y listado de archivos limitados a una carpeta aislada, una búsqueda en actas de reuniones y un cliente HTTP que solo accede a dominios de una lista permitida. Guarda la traza de cada paso, tiene un límite de pasos, puede recordar turnos anteriores de una conversación y ofrece un modo de planificación opcional en el que el modelo escribe un plan antes de actuar. Un benchmark de seis objetivos, incluido uno que intenta leer `/etc/passwd`, comprueba la respuesta y qué herramientas se usaron realmente.

## Qué pasó al ejecutarlo

Con el modelo local pequeño (`qwen2.5:1.5b`), el agente cumplió 4 de los 6 objetivos. Resolvió la operación con la calculadora, usó el reloj para decir el día de la semana, leyó el CSV y contó los pedidos retrasados, encontró en las actas quién es el responsable del despliegue del viernes y no pudo salir de la carpeta aislada. Falló cuando tenía que leer el CSV y después sumar los valores encontrados: en lugar de leer primero, envió a la calculadora algo parecido a SQL. Encadenar dos pasos dependientes es justo donde los modelos grandes marcan la diferencia, así que este objetivo es una buena vara de medir al probar otros proveedores.

Las ejecuciones también revelaron dos problemas en el código, ya corregidos. El modelo pequeño a veces escribía la llamada a la herramienta como texto JSON en lugar de usar el campo propio de tool calls, y el agente lo tomaba por la respuesta final. El cliente de LLM ahora reconoce ese patrón, pero solo para herramientas realmente declaradas. Y cuando la calculadora fallaba, su mensaje de error no decía qué acepta, así que el modelo simplemente se rendía. Ahora el mensaje incluye un ejemplo de expresión válida.

## Cómo usarlo

```bash
cd 04-ai-agents
go test ./...

go run ./cmd/agent tools
go run ./cmd/agent run -provider ollama "Quantos pedidos atrasados há em pedidos.csv?"
go run ./cmd/agent run -provider anthropic -plan "Some os valores dos pedidos atrasados de pedidos.csv"
go run ./cmd/agent chat -provider ollama
go run ./cmd/agent bench -provider ollama
go run ./cmd/agent bench -provider ollama -model qwen2.5:7b
```

`run` muestra en el terminal una traza como `[1] read_file(path="pedidos.csv") -> id,cliente,valor,status...`, que es la mejor manera de entender lo que hace el modelo. `chat` mantiene una conversación con memoria. `bench` ejecuta los seis objetivos e imprime una tabla. Las opciones útiles son `-plan`, `-max-steps`, `-workspace` para la carpeta aislada y `-allow` para los dominios a los que puede acceder `http_get`.

Añadir una herramienta consiste en implementar una pequeña interfaz en `agent/tools.go`:

```go
type Tool interface {
    Def() llm.Tool                                          // nombre, descripción y JSON Schema
    Run(ctx context.Context, args map[string]any) (string, error)
}
```

y registrarla en `DefaultTools`. La descripción es lo que el modelo lee para decidir cuándo usar la herramienta, así que escríbela como se la explicarías a un compañero, indicando cuándo debe usarse.

## Cómo funciona

`agent/agent.go` contiene el bucle. En cada vuelta envía al modelo la conversación y las definiciones de las herramientas. Si el modelo pide herramientas, el agente las ejecuta, añade los resultados a la conversación y da otra vuelta; si responde con texto, esa es la respuesta final. Los errores de las herramientas no son excepciones: vuelven al modelo como observaciones que empiezan por `ERRO:`, para que tenga la oportunidad de corregir sus argumentos. El bucle se detiene tras un número fijo de pasos para evitar costes descontrolados. `agent/tools.go` contiene las herramientas, incluida la comprobación que rechaza `../` y las rutas absolutas, y `agent/bench.go` contiene el benchmark.

## Cómo mejorarlo

El modelo importa aquí más que en ningún otro lugar del repositorio, porque los agentes reúnen todas las partes difíciles: entender el objetivo, elegir herramientas, leer resultados y planificar. Usa el mejor modelo que permita el presupuesto para el razonamiento y, si hace falta, uno más barato para pasos sencillos.

Después del modelo, las siguientes palancas son las descripciones y los mensajes de error, ya que ambos los lee el modelo y en la práctica forman parte del prompt. Pocas herramientas claras funcionan mejor que muchas parecidas. Las herramientas de alto nivel son más fiables que las de bajo nivel: una `sum_orders(status)` resuelve en un paso lo que `read_file` más `calculator` necesitan dos. El modo de planificación es un comienzo; un paso de reflexión al final, en el que el modelo revisa su respuesta frente al objetivo, es una ampliación natural. En conversaciones largas, resume los turnos antiguos o guarda hechos en una base vectorial como la del proyecto 07. Y amplía el benchmark con objetivos reales de tu trabajo, ejecutándolo tras cada cambio de modelo o de prompt.

## Cómo aplicarlo en una empresa

Los mejores primeros candidatos son tareas repetitivas con un criterio de éxito claro: revisar pedidos retrasados y abrir incidencias con la transportista, soporte técnico de primer nivel que consulta el estado de los servicios y la base de conocimiento, responder preguntas sobre datos convirtiéndolas en consultas aprobadas, conciliar registros entre sistemas, clasificar alertas e incidentes.

Aquí las reglas de seguridad no son opcionales. Da a cada herramienta el mínimo privilegio necesario, empezando por acceso de solo lectura. Exige la aprobación de una persona para todo lo irreversible, como pagos, borrados o correos a clientes. Usa carpetas aisladas y listas permitidas para archivos, dominios y comandos. Fija límites de pasos, tiempo y coste por tarea. Guarda la traza completa de cada ejecución, con quién lo pidió, qué hizo el agente y con qué datos. Y pon guardrails (proyecto 08) en la entrada y en la salida, recordando que el texto que leen las herramientas, como un correo o una página web, también puede contener prompt injection.

Una arquitectura típica tiene un orquestador que ejecuta el bucle, herramientas expuestas mediante function calling (proyecto 06) o servidores MCP (proyecto 05), una capa de políticas para aprobaciones y límites, y registros que alimentan la observabilidad y la evaluación. Las cifras a vigilar son la tasa de éxito por tipo de tarea, la media de pasos, el coste por tarea, la frecuencia con que debe intervenir una persona y los incidentes de seguridad, que deben ser cero. Empieza con un flujo pequeño y de bajo riesgo, herramientas de solo lectura, un benchmark de al menos veinte objetivos reales y una revisión semanal de las trazas durante el piloto.

## Requisitos y ejecución

Go 1.22 o más reciente, sin dependencias externas. Para ejecuciones reales, Ollama con `qwen2.5:1.5b` (o un modelo mayor como `qwen2.5:7b`) o una clave de API de Anthropic, OpenAI o Google. En esta carpeta, `go test ./...` ejecuta las pruebas y `go run ./cmd/agent` muestra los comandos.

# 06, Function calling

[English](README.md) | [Português](README.pt-BR.md) | Español | [Français](README.fr.md)

El function calling, también llamado tool use, es la manera en que un modelo de lenguaje se comunica con tu sistema. Describes tus funciones al modelo, cada una con un nombre, una descripción y un JSON Schema para sus argumentos. Cuando una pregunta necesita una de ellas, el modelo no responde en prosa; devuelve una petición estructurada como `{"name": "get_order_status", "args": {"order_id": "NT-1002"}}`. Tu código revisa esa petición, ejecuta la función y devuelve el resultado para que el modelo escriba la respuesta final.

Lo importante es que el modelo nunca ejecuta nada. Lo hace tu código, lo que significa que tu código decide qué está permitido, valida cada argumento y registra cada llamada. El modelo solo sugiere.

Este proyecto construye ese ciclo en torno a una pequeña base de pedidos en memoria de la tienda ficticia NovaTech, con cuatro funciones: consultar un pedido, cancelar un pedido, listar los pedidos de un cliente y calcular el envío para un código postal y un peso. Cada llamada se valida contra su JSON Schema antes de ejecutarse, las reglas de negocio viven en el código (un pedido ya enviado no se puede cancelar) y, cuando el modelo envía argumentos inválidos, el error vuelve a él con una petición para corregirlos.

## Qué pasó al ejecutarlo

Cinco preguntas con el modelo local (`qwen2.5:1.5b`): el estado de un pedido, un presupuesto de envío, una cancelación con motivo, los pedidos de una clienta y una pregunta sin relación, sobre la capital de Francia, que no debía activar ninguna función. En la primera ejecución el modelo acertó 4 de 5. En la pregunta del envío dijo que necesitaba más datos en lugar de llamar a la función. La solución fue una sola frase en la descripción de la función, "úsala siempre que pregunten cuánto cuesta el envío", y a partir de ahí acertó 5 de 5, incluido convertir "2,5 kg" en el número 2.5 y elegir el valor correcto ("arrependimento") de la lista de motivos de cancelación permitidos. La descripción de una función forma parte del prompt y merece el mismo cuidado.

## Cómo usarlo

```bash
cd 06-function-calling
go test ./...

go run ./cmd/funccall schemas -format openai        # las mismas funciones en el formato de cada proveedor
go run ./cmd/funccall schemas -format anthropic
go run ./cmd/funccall schemas -format gemini
go run ./cmd/funccall call calculate_shipping '{"cep":"123","weight_kg":50}'
go run ./cmd/funccall ask -provider ollama "Cancele o pedido NT-1003, me arrependi"
go run ./cmd/funccall ask -provider ollama "Cancele o pedido NT-1004"
go run ./cmd/funccall bench -provider ollama
```

`schemas` muestra cómo se declara la misma función para OpenAI, Anthropic, Gemini y Ollama, que difieren en detalles pequeños pero molestos. `call` ejecuta una función sin ningún modelo, lo que viene bien para ver trabajar al validador: el ejemplo anterior falla porque el código postal tiene un formato incorrecto y el peso supera el límite de 30 kg. `ask` muestra cada llamada que hizo el modelo y qué pasó con ella. El segundo ejemplo de `ask` lo rechaza una regla de negocio, porque ese pedido ya está en tránsito. `bench` ejecuta las cinco preguntas e imprime una tabla.

Para añadir tu propia función, regístrala en `fc/store.go`:

```go
r.Register(Function{
    Name:        "get_invoice",
    Description: "Obtiene una copia del recibo de pago de un pedido. Úsala cuando el cliente pida el recibo o la factura.",
    Parameters: obj(map[string]any{
        "order_id": map[string]any{"type": "string", "pattern": `^NT-\d{4}$`},
    }, "order_id"),
    Handler: func(ctx context.Context, a map[string]any) (any, error) { /* llama a tu sistema */ },
})
```

## Cómo funciona

`fc/schema.go` es un pequeño validador de JSON Schema que cubre tipo, campos obligatorios, enum, pattern, mínimo y máximo, longitud mínima y `additionalProperties: false`. También convierte valores que los modelos suelen enviar casi bien, como un número enviado como la cadena "2,5", cuando la conversión es segura. `fc/registry.go` contiene el registro, el despachador que rechaza funciones desconocidas y argumentos inválidos, y el bucle de pregunta, llamada, validación, ejecución y respuesta. `fc/store.go` contiene la base de pedidos y las funciones. `fc/bench.go` contiene el benchmark.

El bucle de autocorrección es sencillo y eficaz. Si el modelo pide `get_order_status` con `order_id: "1002"`, la validación falla porque el patrón exige `NT-` seguido de cuatro dígitos. En lugar de fallar, el sistema responde "order_id no coincide con ^NT-\d{4}$, corrige los parámetros e inténtalo de nuevo", y en la siguiente vuelta el modelo envía `NT-1002`. Una de las pruebas comprueba exactamente esto.

## Cómo mejorarlo

Escribe descripciones que digan cuándo usar cada función, no solo qué hace; solo eso llevó el resultado de 4 a 5 sobre 5. Haz los schemas tan estrictos como puedas, con enums, patrones y límites, porque el modelo acierta más cuando las opciones son estrechas y el validador detecta el resto. Cuando haya decenas de funciones, selecciona primero las relevantes para cada pregunta, por categoría o por similitud de embeddings, en lugar de enviarlas todas cada vez. Haz idempotentes las funciones que modifican datos, ya que los modelos a veces repiten una llamada. El bucle ya admite varias llamadas en la misma respuesta, algo útil para consultas independientes. Y amplía el benchmark con preguntas reales, incluidas las incómodas: identificadores erróneos, pedidos que no existen, peticiones que deberían rechazarse.

## Cómo aplicarlo en una empresa

Los usos típicos son las preguntas cotidianas que requieren una consulta o acción en un sistema: estado del pedido, copia del recibo, seguimiento y programación de un cambio en atención al cliente; consulta de stock y precio o creación de presupuestos en el ERP para ventas; saldo de vacaciones y nóminas en RRHH; estado de servicios, cambio de contraseña con verificación y apertura de incidencias en TI.

Conviene entender la relación con los proyectos vecinos. El function calling es el mecanismo por el que un modelo pide una llamada. MCP (proyecto 05) es una forma estándar de publicar herramientas para que muchas aplicaciones puedan usarlas. Un agente (proyecto 04) es un bucle que usa herramientas a lo largo de varios pasos. En la práctica se combinan: un agente usa function calling para llamar a herramientas que un equipo publicó mediante MCP.

En cuanto a seguridad, nunca confíes en los identificadores que envía el modelo. El handler debe comprobar que el usuario conectado puede ver o cancelar ese pedido concreto. Las acciones irreversibles necesitan confirmación explícita del usuario. Cada llamada debe registrarse con la función, los argumentos, el resultado y el usuario, y el número de llamadas por conversación debe estar limitado. Una buena forma de empezar es listar las cinco preguntas más comunes que necesitan datos de un sistema, crear una función para cada una con un schema estricto, añadir validación, autorización y registro a todas y ejecutar el benchmark con preguntas reales en dos o tres modelos.

## Requisitos y ejecución

Go 1.22 o más reciente, sin dependencias externas. Los comandos `schemas` y `call` no necesitan nada más; `ask` y `bench` necesitan Ollama con `qwen2.5:1.5b` o una clave de API de Anthropic, OpenAI o Google. En esta carpeta, `go test ./...` ejecuta las pruebas y `go run ./cmd/funccall` muestra los comandos.

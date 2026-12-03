# 05, MCP (Model Context Protocol)

[English](README.md) | [Português](README.pt-BR.md) | Español | [Français](README.fr.md)

Toda aplicación de IA acaba necesitando llegar a los datos y sistemas de la empresa: pedidos, clientes, documentos, monitorización. Sin un estándar, cada aplicación construye su propia integración con cada sistema, y el número de integraciones crece como aplicaciones por sistemas. El Model Context Protocol es un estándar abierto que lo resuelve igual que el USB lo resolvió para los dispositivos. Un equipo escribe un servidor MCP para su sistema y cualquier aplicación compatible (Claude Code, Claude Desktop, Cursor, VS Code o un agente propio) puede usarlo.

Un servidor MCP ofrece tres tipos de cosas. Las tools son funciones que el modelo puede llamar. Los resources son datos que la aplicación puede leer, como archivos. Los prompts son plantillas reutilizables. Por debajo, el protocolo es JSON-RPC 2.0, y en su forma más común la aplicación arranca el servidor como subproceso y ambos intercambian un mensaje JSON por línea por la entrada y la salida estándar.

Este proyecto implementa el protocolo desde cero en Go, sin ninguna biblioteca, para que veas exactamente qué viaja por el canal. Incluye un servidor de ejemplo de la tienda ficticia NovaTech, con herramientas para consultar un pedido, listar los pedidos retrasados y obtener una previsión del tiempo (simulada), los documentos internos de la tienda como resources y una plantilla de prompt para responder a clientes. También incluye un programa host que arranca cualquier servidor MCP, lista lo que ofrece y conecta sus herramientas con cualquier modelo de lenguaje.

## Qué pasó al ejecutarlo

El servidor respondió correctamente al handshake y a todos los listados y llamadas, tanto desde el host como con JSON escrito directamente en su entrada estándar. Con el modelo local, la pregunta "¿cuál es el estado del pedido NT-1004 y cuándo debería haber llegado?" llevó al modelo a llamar a `get_order_status` mediante MCP y responder que el pedido de Fábio va con retraso y debería haber llegado el 27 de noviembre de 2026. La pregunta "¿qué pedidos van con retraso y cuál es su total?" no funcionó con el modelo pequeño: pidió al usuario un número de pedido en lugar de llamar a `list_late_orders`. Llamar a esa herramienta directamente devuelve la lista correcta, así que el protocolo y el servidor están bien; es un límite del modelo, y los modelos más grandes lo resuelven.

## Cómo usarlo

```bash
cd 05-mcp
go test ./...
go build -o bin/mcp-server ./cmd/mcp-server
go build -o bin/mcp-host   ./cmd/mcp-host

./bin/mcp-host inspect -server ./bin/mcp-server
./bin/mcp-host call    -server ./bin/mcp-server get_order_status '{"order_id":"NT-1002"}'
./bin/mcp-host read    -server ./bin/mcp-server file:///politicas.txt
./bin/mcp-host prompt  -server ./bin/mcp-server resposta_cliente '{"order_id":"NT-1002","tom":"formal"}'
./bin/mcp-host ask     -server ./bin/mcp-server -provider ollama "Qual o status do pedido NT-1004?"
```

También puedes hablar con el servidor sin ningún cliente, que es la forma más clara de entender el protocolo:

```bash
printf '%s\n' '{"jsonrpc":"2.0","id":1,"method":"tools/list"}' | ./bin/mcp-server
```

Pasar `-v` al servidor (`-server "./bin/mcp-server -v"`) registra cada petición en la salida de error.

Para usar el servidor desde Claude Code, regístralo una vez:

```bash
claude mcp add novatech -- "$(pwd)/bin/mcp-server" -data "$(pwd)/data"
```

En Claude Desktop, añádelo a `claude_desktop_config.json`:

```json
{ "mcpServers": { "novatech": { "command": "/ruta/05-mcp/bin/mcp-server", "args": ["-data", "/ruta/05-mcp/data"] } } }
```

El host también funciona con servidores de terceros, por ejemplo `./bin/mcp-host inspect -server "npx -y @modelcontextprotocol/server-filesystem /tmp"`.

## Cómo funciona

Una sesión empieza con `initialize`, en el que cliente y servidor acuerdan la versión del protocolo y el servidor declara lo que admite. Después el cliente envía `notifications/initialized`, que no tiene respuesta. A partir de ahí el cliente puede llamar a `tools/list`, `tools/call`, `resources/list`, `resources/read`, `prompts/list` y `prompts/get`. En el comando `ask`, el host lista las herramientas, entrega sus definiciones al modelo y, cada vez que el modelo pide una, reenvía la llamada al servidor y devuelve el resultado al modelo.

`mcp/protocol.go` define los tipos de mensaje y los códigos de error. `mcp/server.go` enruta los métodos y comprueba los argumentos obligatorios. `mcp/client.go` es un cliente que puede tener varias peticiones en curso a la vez y empareja las respuestas por id. `novatech/novatech.go` es donde viven las herramientas del servidor de ejemplo, y el punto de partida si quieres crear el tuyo. `host/host.go` hace de puente entre las herramientas MCP y el modelo de lenguaje.

Hay dos detalles que conviene conocer. La salida estándar pertenece al protocolo, así que el servidor nunca debe escribir logs en ella; van a la salida de error. Y los errores de negocio, como un pedido inexistente, vuelven como un resultado normal marcado con `isError`, para que el modelo pueda reaccionar, mientras que los errores de protocolo, como un método desconocido, vuelven como errores JSON-RPC.

## Cómo mejorarlo

El primer paso evidente es sustituir el archivo JSON de `novatech.go` por llamadas a tu base de datos o a tu API. Cada herramienta necesita un nombre claro, una descripción que diga cuándo usarla y un JSON Schema para sus argumentos. Además, el protocolo tiene partes que este proyecto no implementa: el transporte HTTP (streamable HTTP) para servidores remotos compartidos por muchos usuarios, la autenticación con OAuth sobre ese transporte, las notificaciones de cambios, la paginación y las suscripciones a resources. Para producción, el SDK oficial de Go (`github.com/modelcontextprotocol/go-sdk`) cubre todo eso; este proyecto está pensado para mostrar lo que ocurre por debajo. Las pruebas de `host/host_test.go` conectan cliente y servidor mediante pipes en memoria, y el mismo enfoque sirve para probar cada herramienta nueva.

## Cómo aplicarlo en una empresa

La idea que hace valioso a MCP en una empresa es tener un servidor por dominio, mantenido por el equipo responsable del sistema. El equipo de pedidos publica herramientas de estado, seguimiento y cancelación; el equipo de CRM publica búsqueda e historial de clientes; el equipo de plataforma publica logs, métricas y despliegues; un servidor de documentos ofrece búsqueda en políticas y manuales; un servidor de BI ofrece consultas de solo lectura previamente aprobadas. Todos los asistentes y agentes de la empresa pueden entonces usar esos sistemas sin una integración nueva, y los desarrolladores tienen las mismas herramientas dentro de Claude Code o de su editor.

La seguridad merece el mismo cuidado que cualquier API interna. Los servidores deben funcionar con el mínimo privilegio posible, preferiblemente de solo lectura. Las herramientas que modifican datos deben pedir confirmación en el host. La autenticación debe ser por usuario y no una credencial de administrador compartida, y cada `tools/call` debe quedar registrado. Los servidores MCP de terceros ejecutan código en tu máquina y deben revisarse como cualquier otra dependencia. Y lo que devuelve una herramienta puede contener prompt injection, así que los guardrails del proyecto 08 también se aplican aquí.

Un comienzo práctico es elegir un sistema que la gente consulta a menudo, exponer de tres a cinco herramientas de solo lectura con buenas descripciones, probarlas con `mcp-host inspect` y `call` y desde Claude Code, y añadir autenticación y auditoría antes de abrir el servidor a otros equipos.

## Requisitos y ejecución

Go 1.22 o más reciente, sin dependencias externas. El servidor y los comandos `inspect`, `call`, `read` y `prompt` no necesitan nada más. El comando `ask` necesita Ollama con `qwen2.5:1.5b` o una clave de API. Usar el servidor desde Claude Code requiere la CLI de Claude Code. En esta carpeta, `go test ./...` ejecuta las pruebas y los comandos de compilación anteriores generan los dos binarios en `bin/`.

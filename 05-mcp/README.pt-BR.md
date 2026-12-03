# 05, MCP (Model Context Protocol)

[English](README.md) | Português | [Español](README.es.md) | [Français](README.fr.md)

Toda aplicação de IA uma hora precisa chegar aos dados e sistemas da empresa: pedidos, clientes, documentos, monitoramento. Sem um padrão, cada aplicação constrói sua própria integração com cada sistema, e o número de integrações cresce como aplicações vezes sistemas. O Model Context Protocol é um padrão aberto que resolve isso do mesmo jeito que o USB resolveu para os dispositivos. Um time escreve um servidor MCP para o seu sistema, e qualquer aplicação compatível (Claude Code, Claude Desktop, Cursor, VS Code ou um agente seu) passa a usá-lo.

Um servidor MCP oferece três tipos de coisa. Tools são funções que o modelo pode chamar. Resources são dados que a aplicação pode ler, como arquivos. Prompts são templates reutilizáveis. Por baixo, o protocolo é JSON-RPC 2.0, e na forma mais comum a aplicação inicia o servidor como subprocesso e os dois trocam uma mensagem JSON por linha pela entrada e saída padrão.

Este projeto implementa o protocolo do zero em Go, sem nenhuma biblioteca, para que você veja exatamente o que trafega. Ele traz um servidor de exemplo da loja fictícia NovaTech, com ferramentas para consultar um pedido, listar pedidos atrasados e obter uma previsão do tempo (simulada), os documentos internos da loja como resources e um template de prompt para responder clientes. Traz também um programa host que inicia qualquer servidor MCP, lista o que ele oferece e conecta suas ferramentas a qualquer modelo de linguagem.

## O que aconteceu quando rodamos

O servidor respondeu corretamente ao handshake e a todas as listagens e chamadas, tanto pelo host quanto com JSON digitado direto na entrada padrão. Com o modelo local, a pergunta "qual o status do pedido NT-1004 e quando ele deveria ter chegado?" levou o modelo a chamar `get_order_status` pelo MCP e responder que o pedido do Fábio está atrasado e deveria ter chegado em 27 de novembro de 2026. A pergunta "quais pedidos estão atrasados e qual o valor total deles?" não funcionou com o modelo pequeno: ele pediu ao usuário um número de pedido em vez de chamar `list_late_orders`. Chamar essa ferramenta diretamente devolve a lista correta, então o protocolo e o servidor estão certos; é limite do modelo, e modelos maiores resolvem.

## Como usar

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

Também dá para conversar com o servidor sem nenhum cliente, que é o jeito mais claro de entender o protocolo:

```bash
printf '%s\n' '{"jsonrpc":"2.0","id":1,"method":"tools/list"}' | ./bin/mcp-server
```

Passar `-v` para o servidor (`-server "./bin/mcp-server -v"`) registra cada requisição na saída de erro.

Para usar o servidor no Claude Code, registre uma vez:

```bash
claude mcp add novatech -- "$(pwd)/bin/mcp-server" -data "$(pwd)/data"
```

No Claude Desktop, adicione ao `claude_desktop_config.json`:

```json
{ "mcpServers": { "novatech": { "command": "/caminho/05-mcp/bin/mcp-server", "args": ["-data", "/caminho/05-mcp/data"] } } }
```

O host também funciona com servidores de terceiros, por exemplo `./bin/mcp-host inspect -server "npx -y @modelcontextprotocol/server-filesystem /tmp"`.

## Como funciona

Uma sessão começa com `initialize`, em que cliente e servidor combinam a versão do protocolo e o servidor declara o que suporta. Em seguida o cliente envia `notifications/initialized`, que não tem resposta. A partir daí o cliente pode chamar `tools/list`, `tools/call`, `resources/list`, `resources/read`, `prompts/list` e `prompts/get`. No comando `ask`, o host lista as ferramentas, entrega as definições ao modelo e, sempre que o modelo pede uma delas, repassa a chamada ao servidor e devolve o resultado ao modelo.

O `mcp/protocol.go` define os tipos de mensagem e os códigos de erro. O `mcp/server.go` roteia os métodos e confere os argumentos obrigatórios. O `mcp/client.go` é um cliente que pode ter várias requisições em andamento ao mesmo tempo e casa as respostas pelo id. O `novatech/novatech.go` é onde ficam as ferramentas do servidor de exemplo, e é por onde começar se você quiser criar o seu. O `host/host.go` faz a ponte entre as ferramentas MCP e o modelo de linguagem.

Dois detalhes valem a pena. A saída padrão pertence ao protocolo, então o servidor nunca pode imprimir logs nela; eles vão para a saída de erro. E erros de negócio, como um pedido que não existe, voltam como um resultado normal marcado com `isError`, para que o modelo possa reagir, enquanto erros de protocolo, como um método desconhecido, voltam como erros JSON-RPC.

## Como melhorar

O primeiro passo óbvio é trocar o arquivo JSON do `novatech.go` por chamadas ao seu banco ou à sua API. Cada ferramenta precisa de um nome claro, uma descrição que diga quando usá-la e um JSON Schema para os argumentos. Além disso, o protocolo tem partes que este projeto não implementa: o transporte HTTP (streamable HTTP) para servidores remotos compartilhados por muitos usuários, autenticação com OAuth nesse transporte, notificações de mudança, paginação e assinatura de resources. Para produção, o SDK oficial em Go (`github.com/modelcontextprotocol/go-sdk`) cobre tudo isso; este projeto serve para mostrar o que acontece por baixo. Os testes em `host/host_test.go` conectam cliente e servidor por pipes em memória, e a mesma abordagem serve para testar cada ferramenta nova.

## Como aplicar numa empresa

A ideia que torna o MCP valioso numa empresa é ter um servidor por domínio, mantido pelo time dono do sistema. O time de pedidos publica ferramentas de status, rastreio e cancelamento; o time de CRM publica busca e histórico de clientes; o time de plataforma publica logs, métricas e deploys; um servidor de documentos oferece busca em políticas e manuais; um servidor de BI oferece consultas somente leitura pré-aprovadas. Todo assistente e agente da empresa passa a usar esses sistemas sem integração nova, e os desenvolvedores ganham as mesmas ferramentas dentro do Claude Code ou do editor.

A segurança merece o mesmo cuidado de qualquer API interna. Os servidores devem rodar com o menor privilégio possível, de preferência somente leitura. Ferramentas que alteram dados devem exigir confirmação no host. A autenticação deve ser por usuário, e não uma credencial de administrador compartilhada, e todo `tools/call` deve ser registrado. Servidores MCP de terceiros executam código na sua máquina e devem ser revisados como qualquer outra dependência. E o que uma ferramenta devolve pode conter prompt injection, então os guardrails do projeto 08 valem aqui também.

Um começo prático é escolher um sistema que as pessoas consultam muito, expor de três a cinco ferramentas somente leitura com boas descrições, testá-las com `mcp-host inspect` e `call` e pelo Claude Code, e adicionar autenticação e auditoria antes de abrir o servidor para outros times.

## Requisitos e execução

Go 1.22 ou mais novo, sem dependências externas. O servidor e os comandos `inspect`, `call`, `read` e `prompt` não precisam de mais nada. O comando `ask` precisa do Ollama com `qwen2.5:1.5b` ou de uma chave de API. Usar o servidor no Claude Code exige a CLI do Claude Code. Nesta pasta, `go test ./...` roda os testes e os comandos de build acima geram os dois binários em `bin/`.

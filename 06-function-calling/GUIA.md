# Guia — Function Calling (Tool Use)

## 1. O que é, em uma frase

Function calling permite que o LLM diga **"chame a função X com estes parâmetros em JSON"** — seu sistema valida, executa e devolve o resultado para o modelo formular a resposta.

```
"Qual o status do pedido NT-1002?"
   └─► LLM ─► {"name": "get_order_status", "args": {"order_id": "NT-1002"}}
            └─► seu código: valida o JSON Schema ─► consulta o banco ─► {"status": "atrasado", ...}
                 └─► LLM ─► "Seu pedido NT-1002 está atrasado. Valor: R$ 1.299,00."
```

O modelo **nunca executa nada**: quem executa é o seu código, que pode validar, negar e auditar.

## 2. Resultado neste projeto (Ollama `qwen2.5:1.5b`)

| Pergunta | Função escolhida | Args | OK |
|---|---|---|---|
| Status do pedido NT-1002 | `get_order_status` | `order_id=NT-1002` | ✅ |
| Frete para 01310-100, 2,5 kg | `calculate_shipping` | `cep=01310-100, weight_kg=2.5` | ✅ |
| Cancelar NT-1003, me arrependi | `cancel_order` | `reason=arrependimento` (enum) | ✅ |
| Pedidos da Carla | `list_orders_by_customer` | `customer=Carla` | ✅ |
| Capital da França | (nenhuma — respondeu direto) | — | ✅ |

**5/5.** Na primeira rodada foi 4/5: o modelo não chamava o frete. Bastou melhorar a **descrição** da função ("Use sempre que perguntarem quanto custa o frete") — a descrição é prompt.

## 3. Como usar

```bash
cd 06-function-calling
go test ./...

go run ./cmd/funccall schemas -format openai      # a mesma função no formato de cada API
go run ./cmd/funccall schemas -format anthropic
go run ./cmd/funccall schemas -format gemini
go run ./cmd/funccall call calculate_shipping '{"cep":"123","weight_kg":50}'   # validação em ação
go run ./cmd/funccall ask -provider ollama "Cancele o pedido NT-1003, me arrependi"
go run ./cmd/funccall ask -provider ollama "Cancele o pedido NT-1004"          # regra de negócio barra (já enviado)
go run ./cmd/funccall bench -provider anthropic
```

### Criando sua função

Em [fc/store.go](fc/store.go):

```go
r.Register(Function{
    Name:        "get_invoice",
    Description: "Busca a 2ª via do boleto de um pedido. Use quando o cliente pedir boleto ou fatura.",
    Parameters: obj(map[string]any{
        "order_id": map[string]any{"type": "string", "pattern": `^NT-\d{4}$`},
    }, "order_id"),
    Handler: func(ctx context.Context, a map[string]any) (any, error) { /* chame seu sistema */ },
})
```

## 4. Como funciona

| Peça | Arquivo | Detalhe |
|---|---|---|
| Validador de JSON Schema | [fc/schema.go](fc/schema.go) | type, required, enum, pattern, minimum/maximum, minLength, `additionalProperties: false`; converte `"2,5"` → `2.5` |
| Registro e despacho | [fc/registry.go](fc/registry.go) | nunca executa função inexistente ou com argumentos inválidos |
| Autocorreção | `Call.Message` | o erro de validação volta ao modelo: "cep não casa com ^\d{5}-?\d{3}$. Corrija e tente novamente" |
| Regras de negócio | `cancel_order` | não cancela pedido já enviado — **a regra mora no código, não no prompt** |
| Formatos por provedor | `ProviderFormat` | OpenAI `tools[].function`, Anthropic `input_schema`, Gemini `functionDeclarations` |

## 5. Como melhorar

1. **Descrições** dizendo *quando* usar a função (foi o que levou de 4/5 a 5/5).
2. **Schemas restritivos**: `enum`, `pattern`, limites — o modelo acerta mais e o validador barra o resto.
3. **Poucas funções por chamada**: com dezenas, selecione as relevantes antes (por embeddings ou categoria).
4. **Idempotência** em funções de escrita (chave de idempotência) — modelos às vezes repetem chamadas.
5. **Chamadas paralelas**: o loop já aceita várias tool calls na mesma resposta; aproveite para consultas independentes.
6. **Amplie o `Bench`** com perguntas reais e casos de erro (IDs inválidos, pedidos inexistentes).

## 6. Como aplicar em empresas

### Casos de uso

- Atendimento: consultar pedido, segunda via, rastreio, agendar troca.
- Vendas: consultar estoque e preço, criar orçamento no ERP.
- RH: saldo de férias, holerite, abrir solicitação.
- TI: status de serviço, resetar senha (com verificação), abrir chamado.

### Function calling × MCP × agentes

| | Function calling (06) | MCP (05) | Agente (04) |
|---|---|---|---|
| O que é | mecanismo do modelo para pedir chamadas | padrão para **expor** ferramentas a qualquer app | loop que usa ferramentas por vários passos |
| Use quando | seu app controla as funções | várias aplicações precisam das mesmas ferramentas | a tarefa exige várias decisões em sequência |

Na prática se combinam: um agente usa function calling para chamar ferramentas publicadas via MCP.

### Segurança

- **Autorização no handler**: o usuário logado pode ver/cancelar *aquele* pedido? Nunca confie no ID que o modelo mandou.
- Ações irreversíveis com **confirmação explícita** do usuário.
- Log de toda chamada (função, args, resultado, usuário).
- Limite de chamadas por conversa.

### Checklist

- [ ] Listar as 5 perguntas mais frequentes que exigem dados do sistema.
- [ ] Criar uma função por pergunta, com schema restritivo.
- [ ] Validação + autorização + log em todas.
- [ ] Bench com perguntas reais em 2–3 modelos.

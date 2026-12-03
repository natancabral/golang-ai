# 06, Function calling

[English](README.md) | Português | [Español](README.es.md) | [Français](README.fr.md)

Function calling, também chamado de tool use, é o jeito de um modelo de linguagem conversar com o seu sistema. Você descreve suas funções para o modelo, cada uma com nome, descrição e um JSON Schema para os argumentos. Quando uma pergunta precisa de uma delas, o modelo não responde em texto corrido; ele devolve um pedido estruturado como `{"name": "get_order_status", "args": {"order_id": "NT-1002"}}`. Seu código confere esse pedido, executa a função e devolve o resultado para que o modelo escreva a resposta final.

O ponto importante é que o modelo nunca executa nada. Quem executa é o seu código, o que significa que o seu código decide o que é permitido, valida cada argumento e registra cada chamada. O modelo só sugere.

Este projeto monta esse ciclo em torno de um pequeno banco de pedidos em memória da loja fictícia NovaTech, com quatro funções: consultar um pedido, cancelar um pedido, listar os pedidos de um cliente e calcular o frete para um CEP e um peso. Toda chamada é validada contra seu JSON Schema antes de rodar, as regras de negócio ficam no código (um pedido que já foi enviado não pode ser cancelado) e, quando o modelo manda argumentos inválidos, o erro volta para ele com um pedido de correção.

## O que aconteceu quando rodamos

Cinco perguntas, rodadas no modelo local (`qwen2.5:1.5b`): o status de um pedido, uma cotação de frete, um cancelamento com motivo, os pedidos de uma cliente e uma pergunta sem relação, sobre a capital da França, que não deveria acionar nenhuma função. Na primeira rodada o modelo acertou 4 de 5. Na pergunta do frete ele disse que precisava de mais dados em vez de chamar a função. A correção foi uma única frase na descrição da função, "use sempre que perguntarem quanto custa o frete", e depois disso acertou 5 de 5, inclusive convertendo "2,5 kg" no número 2.5 e escolhendo o valor certo ("arrependimento") na lista de motivos de cancelamento permitidos. A descrição de uma função faz parte do prompt e merece o mesmo cuidado.

## Como usar

```bash
cd 06-function-calling
go test ./...

go run ./cmd/funccall schemas -format openai        # as mesmas funções no formato de cada provedor
go run ./cmd/funccall schemas -format anthropic
go run ./cmd/funccall schemas -format gemini
go run ./cmd/funccall call calculate_shipping '{"cep":"123","weight_kg":50}'
go run ./cmd/funccall ask -provider ollama "Cancele o pedido NT-1003, me arrependi"
go run ./cmd/funccall ask -provider ollama "Cancele o pedido NT-1004"
go run ./cmd/funccall bench -provider ollama
```

O `schemas` mostra como a mesma função é declarada para OpenAI, Anthropic, Gemini e Ollama, que diferem em detalhes pequenos mas chatos. O `call` executa uma função sem nenhum modelo, o que é ótimo para ver o validador trabalhando: o exemplo acima falha porque o CEP está no formato errado e o peso passa do limite de 30 kg. O `ask` mostra cada chamada que o modelo fez e o que aconteceu com ela. O segundo exemplo de `ask` é recusado por uma regra de negócio, porque aquele pedido já está em trânsito. O `bench` roda as cinco perguntas e imprime uma tabela.

Para criar sua própria função, registre-a em `fc/store.go`:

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

## Como funciona

O `fc/schema.go` é um pequeno validador de JSON Schema que cobre tipo, campos obrigatórios, enum, pattern, mínimo e máximo, tamanho mínimo e `additionalProperties: false`. Ele também converte valores que os modelos costumam errar por pouco, como um número enviado como a string "2,5", quando a conversão é segura. O `fc/registry.go` contém o registro, o despachante que recusa funções desconhecidas e argumentos inválidos, e o loop que roda pergunta, chamada, validação, execução e resposta. O `fc/store.go` contém o banco de pedidos e as funções. O `fc/bench.go` contém o benchmark.

O loop de autocorreção é simples e eficaz. Se o modelo pede `get_order_status` com `order_id: "1002"`, a validação falha porque o pattern exige `NT-` seguido de quatro dígitos. Em vez de quebrar, o sistema devolve "order_id não casa com ^NT-\d{4}$, corrija os parâmetros e tente novamente", e na rodada seguinte o modelo manda `NT-1002`. Um dos testes confere exatamente isso.

## Como melhorar

Escreva descrições que digam quando usar cada função, e não só o que ela faz; só isso levou o resultado de 4 para 5 em 5. Deixe os schemas tão restritos quanto puder, com enums, patterns e limites, porque o modelo acerta mais quando as opções são estreitas e o validador pega o resto. Quando houver dezenas de funções, selecione as relevantes para cada pergunta antes, por categoria ou por similaridade de embeddings, em vez de mandar todas toda vez. Torne idempotentes as funções que alteram dados, já que os modelos às vezes repetem uma chamada. O loop já aceita várias chamadas na mesma resposta, o que é útil para consultas independentes. E amplie o benchmark com perguntas reais, incluindo as difíceis: IDs errados, pedidos que não existem, pedidos que deveriam ser recusados.

## Como aplicar numa empresa

Os usos típicos são as perguntas do dia a dia que exigem uma consulta ou ação num sistema: status do pedido, segunda via de boleto, rastreio e agendamento de troca no atendimento; consulta de estoque e preço ou criação de orçamento no ERP em vendas; saldo de férias e holerite no RH; status de serviço, troca de senha com verificação e abertura de chamado na TI.

Ajuda entender a relação com os projetos vizinhos. Function calling é o mecanismo pelo qual um modelo pede uma chamada. O MCP (projeto 05) é um jeito padronizado de publicar ferramentas para que muitas aplicações as usem. Um agente (projeto 04) é um loop que usa ferramentas ao longo de vários passos. Na prática eles se combinam: um agente usa function calling para chamar ferramentas que um time publicou via MCP.

Quanto à segurança, nunca confie nos identificadores que o modelo envia. O handler precisa verificar se o usuário logado pode ver ou cancelar aquele pedido específico. Ações irreversíveis precisam de confirmação explícita do usuário. Cada chamada deve ser registrada com a função, os argumentos, o resultado e o usuário, e o número de chamadas por conversa deve ser limitado. Um bom começo é listar as cinco perguntas mais comuns que precisam de dados de um sistema, criar uma função para cada uma com schema restrito, adicionar validação, autorização e registro em todas e rodar o benchmark com perguntas reais em dois ou três modelos.

## Requisitos e execução

Go 1.22 ou mais novo, sem dependências externas. Os comandos `schemas` e `call` não precisam de mais nada; `ask` e `bench` precisam do Ollama com `qwen2.5:1.5b` ou de uma chave de API da Anthropic, da OpenAI ou do Google. Nesta pasta, `go test ./...` roda os testes e `go run ./cmd/funccall` lista os comandos.

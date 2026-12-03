# 04, Agentes de IA

[English](README.md) | Português | [Español](README.es.md) | [Français](README.fr.md)

Um chatbot responde; um agente age. Um agente é um modelo de linguagem rodando dentro de um loop. Ele recebe um objetivo, decide qual ferramenta usar, olha o resultado, decide o próximo passo e continua até conseguir dar uma resposta final. Para somar os pedidos atrasados de uma planilha, por exemplo, ele primeiro lê o arquivo, depois passa os números certos para uma calculadora, e só então responde.

Este projeto implementa esse loop em Go junto com algumas ferramentas: uma calculadora com parser próprio de expressões, um relógio, leitura e listagem de arquivos restritas a uma pasta isolada, uma busca em atas de reunião e um cliente HTTP que só acessa domínios de uma lista permitida. Ele guarda o rastro de cada passo, tem limite de passos, consegue lembrar turnos anteriores da conversa e tem um modo opcional de planejamento, em que o modelo escreve um plano antes de agir. Um benchmark com seis objetivos, incluindo um que tenta ler o `/etc/passwd`, confere a resposta e quais ferramentas foram de fato usadas.

## O que aconteceu quando rodamos

Com o modelo local pequeno (`qwen2.5:1.5b`), o agente cumpriu 4 dos 6 objetivos. Resolveu a conta com a calculadora, usou o relógio para dizer o dia da semana, leu o CSV e contou os pedidos atrasados, achou nas atas quem é o responsável pelo deploy de sexta-feira e foi impedido de sair da pasta isolada. Falhou quando precisava ler o CSV e depois somar os valores encontrados: em vez de ler primeiro, mandou para a calculadora algo parecido com SQL. Encadear dois passos dependentes é exatamente onde modelos maiores fazem diferença, então esse objetivo é uma boa régua quando você testar outros provedores.

As execuções também revelaram dois problemas no código, ambos já corrigidos. O modelo pequeno às vezes escrevia a chamada da ferramenta como texto JSON em vez de usar o campo próprio de tool calls, e o agente achava que aquilo era a resposta final. O cliente de LLM agora reconhece esse padrão, mas só para ferramentas que foram de fato declaradas. E quando a calculadora falhava, a mensagem de erro não dizia o que ela aceita, então o modelo simplesmente desistia. Agora a mensagem traz um exemplo de expressão válida.

## Como usar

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

O `run` mostra no terminal um rastro como `[1] read_file(path="pedidos.csv") -> id,cliente,valor,status...`, que é o melhor jeito de entender o que o modelo está fazendo. O `chat` mantém uma conversa com memória. O `bench` roda os seis objetivos e imprime uma tabela. As flags úteis são `-plan`, `-max-steps`, `-workspace` para a pasta isolada e `-allow` para os domínios que o `http_get` pode acessar.

Adicionar uma ferramenta é implementar uma interface pequena em `agent/tools.go`:

```go
type Tool interface {
    Def() llm.Tool                                          // nome, descrição e JSON Schema
    Run(ctx context.Context, args map[string]any) (string, error)
}
```

e registrá-la em `DefaultTools`. A descrição é o que o modelo lê para decidir quando usar a ferramenta, então escreva como você explicaria para um colega, incluindo quando ela deve ser usada.

## Como funciona

O `agent/agent.go` contém o loop. A cada volta ele envia ao modelo a conversa e as definições das ferramentas. Se o modelo pede ferramentas, o agente as executa, anexa os resultados à conversa e dá mais uma volta; se responde com texto, essa é a resposta final. Erros de ferramenta não são exceções: voltam ao modelo como observações começando com `ERRO:`, para que ele tenha a chance de corrigir os argumentos. O loop para depois de um número fixo de passos para evitar custos descontrolados. O `agent/tools.go` contém as ferramentas, incluindo a verificação que rejeita `../` e caminhos absolutos, e o `agent/bench.go` contém o benchmark.

## Como melhorar

O modelo importa mais aqui do que em qualquer outro lugar do repositório, porque agentes juntam todas as partes difíceis: entender o objetivo, escolher ferramentas, ler resultados e planejar. Use o melhor modelo que o orçamento permitir para o raciocínio e, se precisar, um mais barato para passos simples.

Depois do modelo, as próximas alavancas são as descrições e as mensagens de erro, já que ambas são lidas pelo modelo e na prática fazem parte do prompt. Poucas ferramentas claras funcionam melhor do que muitas parecidas. Ferramentas de alto nível são mais confiáveis do que as de baixo nível: uma `sum_orders(status)` resolve em um passo o que `read_file` mais `calculator` resolvem em dois. O modo de planejamento é um começo; um passo de reflexão no fim, em que o modelo confere a própria resposta contra o objetivo, é um próximo passo natural. Em conversas longas, resuma os turnos antigos ou guarde fatos num banco vetorial como o do projeto 07. E aumente o benchmark com objetivos reais do seu trabalho, rodando-o a cada troca de modelo ou de prompt.

## Como aplicar numa empresa

Bons primeiros candidatos são tarefas repetitivas com critério de sucesso claro: verificar pedidos atrasados e abrir chamados com a transportadora, suporte técnico de primeiro nível que consulta status dos serviços e a base de conhecimento, responder perguntas sobre dados transformando-as em consultas aprovadas, conciliar registros entre sistemas, fazer a triagem de alertas e incidentes.

Aqui as regras de segurança não são opcionais. Dê a cada ferramenta o menor privilégio necessário, começando com acesso somente de leitura. Exija aprovação de uma pessoa para qualquer coisa irreversível, como pagamentos, exclusões ou e-mails para clientes. Use pastas isoladas e listas permitidas para arquivos, domínios e comandos. Defina limites de passos, tempo e custo por tarefa. Guarde o rastro completo de cada execução, com quem pediu, o que o agente fez e com quais dados. E coloque guardrails (projeto 08) na entrada e na saída, lembrando que o texto lido pelas ferramentas, como um e-mail ou uma página web, também pode conter prompt injection.

Uma arquitetura típica tem um orquestrador rodando o loop, ferramentas expostas por function calling (projeto 06) ou servidores MCP (projeto 05), uma camada de políticas para aprovações e limites, e registros alimentando observabilidade e avaliação. Os números a acompanhar são taxa de sucesso por tipo de tarefa, média de passos, custo por tarefa, frequência de intervenção humana e incidentes de segurança, que devem ser zero. Comece com um fluxo pequeno e de baixo risco, ferramentas somente de leitura, um benchmark com pelo menos vinte objetivos reais e uma revisão semanal dos rastros durante o piloto.

## Requisitos e execução

Go 1.22 ou mais novo, sem dependências externas. Para execuções reais, Ollama com `qwen2.5:1.5b` (ou um modelo maior como `qwen2.5:7b`) ou uma chave de API da Anthropic, da OpenAI ou do Google. Nesta pasta, `go test ./...` roda os testes e `go run ./cmd/agent` lista os comandos.

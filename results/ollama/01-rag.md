# RAG — provider `ollama`, embeddings `ollama`

_Gerado em 2026-12-02 16:08_

```
$ go run ./cmd/rag ask -provider ollama -embed ollama -show-context Quanto custa a garantia NovaCare e o que ela não cobre?
```

  0.788 [garantia.md#0] # Garantia Estendida — NovaTech Store Todos os eletrônicos têm 12 meses de garantia de fábrica. A Garantia Estendida NovaCare adiciona mais 24 meses e custa 9% do valor do produto. A NovaCare cobre defeitos de fabricação, oxidação e falhas de bateria, mas não cobre quedas nem mau uso.
  0.757 [novaprime.md#0] # Programa NovaPrime — NovaTech Store O NovaPrime é a assinatura de fidelidade da NovaTech Store e custa R$ 19,90 por mês ou R$ 199,00 por ano. Assinantes ganham frete grátis em qualquer valor de compra e 5% de cashback em todos os pedidos. O cashback fica disponível como crédito após 30 dias e expira em 6 meses.
  0.736 [politica-reembolso.md#1] Itens em promoção "Queima Total" não são reembolsáveis, apenas trocados por crédito na loja. Para pedir reembolso, acesse Minha Conta > Pedidos > Solicitar Reembolso ou envie e-mail para reembolso@novatech.example.

A garantia NovaCare custa 9% do valor do produto. Não cobre quedas nem mau uso.

(ollama/qwen2.5:1.5b · ollama/embeddinggemma-2:270m · tokens in=401 out=25 · 2.511s)

```
$ go run ./cmd/rag ask -provider ollama -embed ollama -no-rag Quanto custa a garantia NovaCare e o que ela não cobre?
```

A garantia NovaCare custa R$ 150,00. Não cobre reparos devido a uso excessivo, danos causados por uso inadequado, manchas naturais, manchas de produtos químicos, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos causados por uso inadequado, danos causados por uso excessivo, danos caus

(ollama/qwen2.5:1.5b · ollama/embeddinggemma-2:270m · tokens in=53 out=1024 · 23.422s)

```
$ go run ./cmd/rag eval -provider ollama -embed ollama -k 3
```

## Avaliação RAG — LLM `ollama/qwen2.5:1.5b`, embeddings `ollama/embeddinggemma-2:270m`, k=3, hybrid=0.00

### sem RAG

Recuperação (doc certo no top-K): 0/10 (0%) · Respostas corretas: 2/10 (20%)

| Pergunta | Esperado | Doc? | OK? | Resposta |
|---|---|---|---|---|
| Em quantos dias posso pedir reembolso? | 21 | ❌ | ❌ | Reembolso possível em até 15 dias após a entrega. |
| Quanto do valor recebo de volta se o produto já foi aberto? | 85 | ❌ | ❌ | Se o produto já foi aberto, você receberá apenas o valor do frete e o prazo de devolução será reduzido. |
| A partir de qual valor o frete é grátis no Nordeste? | 499 | ❌ | ❌ | O frete é grátis para compras acima de R$ 100,00 no Nordeste. |
| Quanto custa a entrega expressa NovaJá? | 29,90 | ❌ | ❌ | A NovaJá oferece entregas expressas por R$ 15,00. |
| Quanto custa a garantia estendida NovaCare? | 9% | ❌ | ❌ | A garantia estendida NovaCare custa R$ 199,90. |
| A garantia NovaCare cobre quedas? | não | ❌ | ❌ | Sim, a NovaCare cobre quedas. |
| Qual o horário do chat online? | 22h | ❌ | ❌ | Os horários de atendimento ao cliente online são das 9h às 21h, de segunda a sexta-feira, e das 10h às 18h aos sábados. |
| Em quais cidades ficam as lojas físicas? | Recife | ❌ | ✅ | As lojas físicas da NovaTech Store estão localizadas em São Paulo, Rio de Janeiro, Brasília, Curitiba, Porto Alegre, Recife, Salvador, Belo Horizonte, Fortaleza… |
| Qual o preço anual da assinatura NovaPrime? | 199 | ❌ | ✅ | O preço anual da NovaPrime é R$ 199,90. |
| Qual a porcentagem de cashback do NovaPrime? | 5% | ❌ | ❌ | A porcentagem de cashback no NovaPrime é de 1%. |

### com RAG

Recuperação (doc certo no top-K): 10/10 (100%) · Respostas corretas: 10/10 (100%)

| Pergunta | Esperado | Doc? | OK? | Resposta |
|---|---|---|---|---|
| Em quantos dias posso pedir reembolso? | 21 | ✅ | ✅ | Em até 21 dias corridos após o recebimento do produto. |
| Quanto do valor recebo de volta se o produto já foi aberto? | 85 | ✅ | ✅ | 85% do valor pago. |
| A partir de qual valor o frete é grátis no Nordeste? | 499 | ✅ | ✅ | De R$ 499,00. [politica-reembolso.md#0] |
| Quanto custa a entrega expressa NovaJá? | 29,90 | ✅ | ✅ | R$ 29,90. |
| Quanto custa a garantia estendida NovaCare? | 9% | ✅ | ✅ | A garantia estendida NovaCare custa 9% do valor do produto. |
| A garantia NovaCare cobre quedas? | não | ✅ | ✅ | Não, a garantia NovaCare cobre quedas. |
| Qual o horário do chat online? | 22h | ✅ | ✅ | Das 8h às 22h, de segunda a sábado. |
| Em quais cidades ficam as lojas físicas? | Recife | ✅ | ✅ | As lojas físicas da NovaTech Store estão localizadas em Curitiba, Belo Horizonte e Recife. |
| Qual o preço anual da assinatura NovaPrime? | 199 | ✅ | ✅ | R$ 199,00. |
| Qual a porcentagem de cashback do NovaPrime? | 5% | ✅ | ✅ | 5% |


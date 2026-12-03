# RAG — provider `mock`, embeddings `ollama`

_Gerado em 2026-12-02 15:58_

```
$ go run ./cmd/rag ask -provider mock -embed ollama -show-context Quanto custa a garantia NovaCare e o que ela não cobre?
```

  0.788 [garantia.md#0] # Garantia Estendida — NovaTech Store Todos os eletrônicos têm 12 meses de garantia de fábrica. A Garantia Estendida NovaCare adiciona mais 24 meses e custa 9% do valor do produto. A NovaCare cobre defeitos de fabricação, oxidação e falhas de bateria, mas não cobre quedas nem mau uso.
  0.757 [novaprime.md#0] # Programa NovaPrime — NovaTech Store O NovaPrime é a assinatura de fidelidade da NovaTech Store e custa R$ 19,90 por mês ou R$ 199,00 por ano. Assinantes ganham frete grátis em qualquer valor de compra e 5% de cashback em todos os pedidos. O cashback fica disponível como crédito após 30 dias e expira em 6 meses.
  0.736 [politica-reembolso.md#1] Itens em promoção "Queima Total" não são reembolsáveis, apenas trocados por crédito na loja. Para pedir reembolso, acesse Minha Conta > Pedidos > Solicitar Reembolso ou envie e-mail para reembolso@novatech.example.

[mock] A Garantia Estendida NovaCare adiciona mais 24 meses e custa 9% do valor do produto [garantia.md#0]

(mock · ollama/embeddinggemma-2:270m · tokens in=130 out=10 · 23ms)

```
$ go run ./cmd/rag ask -provider mock -embed ollama -no-rag Quanto custa a garantia NovaCare e o que ela não cobre?
```

[mock] Não tenho informação suficiente para responder: Quanto custa a garantia NovaCare e o que ela não cobre?

(mock · ollama/embeddinggemma-2:270m · tokens in=15 out=13 · 0s)

```
$ go run ./cmd/rag eval -provider mock -embed ollama -k 3
```

## Avaliação RAG — LLM `mock`, embeddings `ollama/embeddinggemma-2:270m`, k=3, hybrid=0.00

### sem RAG

Recuperação (doc certo no top-K): 0/10 (0%) · Respostas corretas: 1/10 (10%)

| Pergunta | Esperado | Doc? | OK? | Resposta |
|---|---|---|---|---|
| Em quantos dias posso pedir reembolso? | 21 | ❌ | ❌ | [mock] Não tenho informação suficiente para responder: Em quantos dias posso pedir reembolso? |
| Quanto do valor recebo de volta se o produto já foi aberto? | 85 | ❌ | ❌ | [mock] Não tenho informação suficiente para responder: Quanto do valor recebo de volta se o produto já foi aberto? |
| A partir de qual valor o frete é grátis no Nordeste? | 499 | ❌ | ❌ | [mock] Não tenho informação suficiente para responder: A partir de qual valor o frete é grátis no Nordeste? |
| Quanto custa a entrega expressa NovaJá? | 29,90 | ❌ | ❌ | [mock] Não tenho informação suficiente para responder: Quanto custa a entrega expressa NovaJá? |
| Quanto custa a garantia estendida NovaCare? | 9% | ❌ | ❌ | [mock] Não tenho informação suficiente para responder: Quanto custa a garantia estendida NovaCare? |
| A garantia NovaCare cobre quedas? | não | ❌ | ✅ | [mock] Não tenho informação suficiente para responder: A garantia NovaCare cobre quedas? |
| Qual o horário do chat online? | 22h | ❌ | ❌ | [mock] Não tenho informação suficiente para responder: Qual o horário do chat online? |
| Em quais cidades ficam as lojas físicas? | Recife | ❌ | ❌ | [mock] Não tenho informação suficiente para responder: Em quais cidades ficam as lojas físicas? |
| Qual o preço anual da assinatura NovaPrime? | 199 | ❌ | ❌ | [mock] Não tenho informação suficiente para responder: Qual o preço anual da assinatura NovaPrime? |
| Qual a porcentagem de cashback do NovaPrime? | 5% | ❌ | ❌ | [mock] Não tenho informação suficiente para responder: Qual a porcentagem de cashback do NovaPrime? |

### com RAG

Recuperação (doc certo no top-K): 10/10 (100%) · Respostas corretas: 7/10 (70%)

| Pergunta | Esperado | Doc? | OK? | Resposta |
|---|---|---|---|---|
| Em quantos dias posso pedir reembolso? | 21 | ✅ | ❌ | [mock] O reembolso é feito na mesma forma de pagamento em até 7 dias úteis após a aprovação [politica-reembolso.md#0] |
| Quanto do valor recebo de volta se o produto já foi aberto? | 85 | ✅ | ❌ | [mock] Se o reparo não for possível, o cliente recebe um produto equivalente ou crédito integral [politica-reembolso.md#1] |
| A partir de qual valor o frete é grátis no Nordeste? | 499 | ✅ | ✅ | [mock] Para Norte, Nordeste e Centro-Oeste o frete grátis vale a partir de R$ 499,00 [frete-entrega.md#1] |
| Quanto custa a entrega expressa NovaJá? | 29,90 | ✅ | ✅ | [mock] A modalidade Expressa NovaJá entrega em até 24 horas nas capitais e custa R$ 29,90 [frete-entrega.md#1] |
| Quanto custa a garantia estendida NovaCare? | 9% | ✅ | ✅ | [mock] A Garantia Estendida NovaCare adiciona mais 24 meses e custa 9% do valor do produto [garantia.md#0] |
| A garantia NovaCare cobre quedas? | não | ✅ | ✅ | [mock] A NovaCare cobre defeitos de fabricação, oxidação e falhas de bateria, mas não cobre quedas nem mau uso [garantia.md#0] |
| Qual o horário do chat online? | 22h | ✅ | ✅ | [mock] [atendimento.md#0] # Canais de Atendimento — NovaTech Store O chat online funciona de segunda a sábado, das 8h às 22h |
| Em quais cidades ficam as lojas físicas? | Recife | ✅ | ✅ | [mock] As lojas físicas ficam em Curitiba, Belo Horizonte e Recife [atendimento.md#1] |
| Qual o preço anual da assinatura NovaPrime? | 199 | ✅ | ✅ | [mock] [novaprime.md#0] # Programa NovaPrime — NovaTech Store O NovaPrime é a assinatura de fidelidade da NovaTech Store e custa R$ 19,90 por mês ou R$ 199,00 p… |
| Qual a porcentagem de cashback do NovaPrime? | 5% | ✅ | ❌ | [mock] O cashback fica disponível como crédito após 30 dias e expira em 6 meses [novaprime.md#0] |


# Prompt Engineering — provider `ollama`, embeddings `ollama`

_Gerado em 2026-12-02 16:00_

```
$ go run ./cmd/prompteng compare -provider ollama -v
```

## Prompt Engineering — `ollama/qwen2.5:1.5b` · 16 tarefas

| Técnica | Matemática | Sentimento | Total | Tokens médios (in/out) | Tempo |
|---|---|---|---|---|---|
| zero-shot | 0/8 | 7/8 | **44%** | 83 / 3 | 5.349s |
| few-shot | 0/8 | 6/8 | **38%** | 160 / 5 | 6.116s |
| role/system | 0/8 | 7/8 | **44%** | 98 / 3 | 5.444s |
| chain-of-thought | 5/8 | 6/8 | **69%** | 106 / 106 | 42.501s |
| json estruturado | 4/8 | 6/8 | **62%** | 97 / 71 | 28.23s |
| self-consistency | 6/8 | 8/8 | **88%** | 530 / 498 | 2m56.342s |

### Detalhes

- **zero-shot** `Uma loja vendeu 23 fones de manhã e o triplo disso…` esperado=85 obtido="42" ❌
- **zero-shot** `Um produto custa R$ 120. Ele recebe 25% de descont…` esperado=80 obtido="100" ❌
- **zero-shot** `Ana tem 4 caixas com 12 cabos cada. Ela dá 1/3 dos…` esperado=32 obtido="4" ❌
- **zero-shot** `Um ônibus parte com 40 passageiros. Na primeira pa…` esperado=16 obtido="12" ❌
- **zero-shot** `Se 3 impressoras imprimem 3 páginas em 3 minutos, …` esperado=12 obtido="54" ❌
- **zero-shot** `Um assinante paga R$ 19,90 por mês. Quanto ele eco…` esperado=39.80 obtido="10" ❌
- **zero-shot** `Pedro tinha o dobro da idade de Lia há 5 anos. Hoj…` esperado=25 obtido="35" ❌
- **zero-shot** `Um estoque tem 500 unidades. Na segunda sai 20%, n…` esperado=300 obtido="150" ❌
- **zero-shot** `Chegou antes do prazo e funciona perfeitamente, re…` esperado=positivo obtido="positivo" ✅
- **zero-shot** `Produto veio quebrado e ninguém responde o chat.` esperado=negativo obtido="negativo" ✅
- **zero-shot** `O pedido foi entregue na terça-feira.` esperado=neutro obtido="neutro" ✅
- **zero-shot** `Achei que ia ser ruim, mas me surpreendeu muito po…` esperado=positivo obtido="positivo" ✅
- **zero-shot** `Ótimo, mais uma semana esperando um reembolso que …` esperado=negativo obtido="negativo" ✅
- **zero-shot** `A cor é azul e o cabo tem dois metros.` esperado=neutro obtido="neutro" ✅
- **zero-shot** `Não é ruim, mas também não vale o preço que cobram…` esperado=negativo obtido="neutro" ❌
- **zero-shot** `Atendimento nota dez, resolveram meu problema em m…` esperado=positivo obtido="positivo" ✅
- **few-shot** `Uma loja vendeu 23 fones de manhã e o triplo disso…` esperado=85 obtido="46" ❌
- **few-shot** `Um produto custa R$ 120. Ele recebe 25% de descont…` esperado=80 obtido="90" ❌
- **few-shot** `Ana tem 4 caixas com 12 cabos cada. Ela dá 1/3 dos…` esperado=32 obtido="8" ❌
- **few-shot** `Um ônibus parte com 40 passageiros. Na primeira pa…` esperado=16 obtido="17" ❌
- **few-shot** `Se 3 impressoras imprimem 3 páginas em 3 minutos, …` esperado=12 obtido="18" ❌
- **few-shot** `Um assinante paga R$ 19,90 por mês. Quanto ele eco…` esperado=39.80 obtido="10" ❌
- **few-shot** `Pedro tinha o dobro da idade de Lia há 5 anos. Hoj…` esperado=25 obtido="35" ❌
- **few-shot** `Um estoque tem 500 unidades. Na segunda sai 20%, n…` esperado=300 obtido="150" ❌
- **few-shot** `Chegou antes do prazo e funciona perfeitamente, re…` esperado=positivo obtido="positivo" ✅
- **few-shot** `Produto veio quebrado e ninguém responde o chat.` esperado=negativo obtido="negativo" ✅
- **few-shot** `O pedido foi entregue na terça-feira.` esperado=neutro obtido="neutro" ✅
- **few-shot** `Achei que ia ser ruim, mas me surpreendeu muito po…` esperado=positivo obtido="positivo" ✅
- **few-shot** `Ótimo, mais uma semana esperando um reembolso que …` esperado=negativo obtido="negativo" ✅
- **few-shot** `A cor é azul e o cabo tem dois metros.` esperado=neutro obtido="positivo" ❌
- **few-shot** `Não é ruim, mas também não vale o preço que cobram…` esperado=negativo obtido="neutro" ❌
- **few-shot** `Atendimento nota dez, resolveram meu problema em m…` esperado=positivo obtido="positivo" ✅
- **role/system** `Uma loja vendeu 23 fones de manhã e o triplo disso…` esperado=85 obtido="56" ❌
- **role/system** `Um produto custa R$ 120. Ele recebe 25% de descont…` esperado=80 obtido="90" ❌
- **role/system** `Ana tem 4 caixas com 12 cabos cada. Ela dá 1/3 dos…` esperado=32 obtido="4" ❌
- **role/system** `Um ônibus parte com 40 passageiros. Na primeira pa…` esperado=16 obtido="12" ❌
- **role/system** `Se 3 impressoras imprimem 3 páginas em 3 minutos, …` esperado=12 obtido="18" ❌
- **role/system** `Um assinante paga R$ 19,90 por mês. Quanto ele eco…` esperado=39.80 obtido="10" ❌
- **role/system** `Pedro tinha o dobro da idade de Lia há 5 anos. Hoj…` esperado=25 obtido="35" ❌
- **role/system** `Um estoque tem 500 unidades. Na segunda sai 20%, n…` esperado=300 obtido="100" ❌
- **role/system** `Chegou antes do prazo e funciona perfeitamente, re…` esperado=positivo obtido="positivo" ✅
- **role/system** `Produto veio quebrado e ninguém responde o chat.` esperado=negativo obtido="negativo" ✅
- **role/system** `O pedido foi entregue na terça-feira.` esperado=neutro obtido="neutro" ✅
- **role/system** `Achei que ia ser ruim, mas me surpreendeu muito po…` esperado=positivo obtido="positivo" ✅
- **role/system** `Ótimo, mais uma semana esperando um reembolso que …` esperado=negativo obtido="negativo" ✅
- **role/system** `A cor é azul e o cabo tem dois metros.` esperado=neutro obtido="neutro" ✅
- **role/system** `Não é ruim, mas também não vale o preço que cobram…` esperado=negativo obtido="neutro" ❌
- **role/system** `Atendimento nota dez, resolveram meu problema em m…` esperado=positivo obtido="positivo" ✅
- **chain-of-thought** `Uma loja vendeu 23 fones de manhã e o triplo disso…` esperado=85 obtido="85" ✅
- **chain-of-thought** `Um produto custa R$ 120. Ele recebe 25% de descont…` esperado=80 obtido="100" ❌
- **chain-of-thought** `Ana tem 4 caixas com 12 cabos cada. Ela dá 1/3 dos…` esperado=32 obtido="32" ✅
- **chain-of-thought** `Um ônibus parte com 40 passageiros. Na primeira pa…` esperado=16 obtido="16" ✅
- **chain-of-thought** `Se 3 impressoras imprimem 3 páginas em 3 minutos, …` esperado=12 obtido="6" ❌
- **chain-of-thought** `Um assinante paga R$ 19,90 por mês. Quanto ele eco…` esperado=39.80 obtido="-477.6" ❌
- **chain-of-thought** `Pedro tinha o dobro da idade de Lia há 5 anos. Hoj…` esperado=25 obtido="25" ✅
- **chain-of-thought** `Um estoque tem 500 unidades. Na segunda sai 20%, n…` esperado=300 obtido="300" ✅
- **chain-of-thought** `Chegou antes do prazo e funciona perfeitamente, re…` esperado=positivo obtido="Muito obrigado! Com certeza, o prazo foi cumprido e o produto funciona perfeitamente. Recomendo!" ❌
- **chain-of-thought** `Produto veio quebrado e ninguém responde o chat.` esperado=negativo obtido="negativo" ✅
- **chain-of-thought** `O pedido foi entregue na terça-feira.` esperado=neutro obtido="neutro" ✅
- **chain-of-thought** `Achei que ia ser ruim, mas me surpreendeu muito po…` esperado=positivo obtido="positivo" ✅
- **chain-of-thought** `Ótimo, mais uma semana esperando um reembolso que …` esperado=negativo obtido="negativo" ✅
- **chain-of-thought** `A cor é azul e o cabo tem dois metros.` esperado=neutro obtido="neutro" ✅
- **chain-of-thought** `Não é ruim, mas também não vale o preço que cobram…` esperado=negativo obtido="negativo" ✅
- **chain-of-thought** `Atendimento nota dez, resolveram meu problema em m…` esperado=positivo obtido="Atendimento excelente, resolvi o problema em poucos minutos." ❌
- **json estruturado** `Uma loja vendeu 23 fones de manhã e o triplo disso…` esperado=85 obtido="11" ❌
- **json estruturado** `Um produto custa R$ 120. Ele recebe 25% de descont…` esperado=80 obtido="80" ✅
- **json estruturado** `Ana tem 4 caixas com 12 cabos cada. Ela dá 1/3 dos…` esperado=32 obtido="32" ✅
- **json estruturado** `Um ônibus parte com 40 passageiros. Na primeira pa…` esperado=16 obtido="16" ✅
- **json estruturado** `Se 3 impressoras imprimem 3 páginas em 3 minutos, …` esperado=12 obtido="6" ❌
- **json estruturado** `Um assinante paga R$ 19,90 por mês. Quanto ele eco…` esperado=39.80 obtido="1.0706" ❌
- **json estruturado** `Pedro tinha o dobro da idade de Lia há 5 anos. Hoj…` esperado=25 obtido="35" ❌
- **json estruturado** `Um estoque tem 500 unidades. Na segunda sai 20%, n…` esperado=300 obtido="300" ✅
- **json estruturado** `Chegou antes do prazo e funciona perfeitamente, re…` esperado=positivo obtido="positivo" ✅
- **json estruturado** `Produto veio quebrado e ninguém responde o chat.` esperado=negativo obtido="negativo" ✅
- **json estruturado** `O pedido foi entregue na terça-feira.` esperado=neutro obtido="neutro" ✅
- **json estruturado** `Achei que ia ser ruim, mas me surpreendeu muito po…` esperado=positivo obtido="positivo" ✅
- **json estruturado** `Ótimo, mais uma semana esperando um reembolso que …` esperado=negativo obtido="negativo" ✅
- **json estruturado** `A cor é azul e o cabo tem dois metros.` esperado=neutro obtido="Não" ❌
- **json estruturado** `Não é ruim, mas também não vale o preço que cobram…` esperado=negativo obtido="neutro" ❌
- **json estruturado** `Atendimento nota dez, resolveram meu problema em m…` esperado=positivo obtido="positivo" ✅
- **self-consistency** `Uma loja vendeu 23 fones de manhã e o triplo disso…` esperado=85 obtido="85" ✅
- **self-consistency** `Um produto custa R$ 120. Ele recebe 25% de descont…` esperado=80 obtido="80" ✅
- **self-consistency** `Ana tem 4 caixas com 12 cabos cada. Ela dá 1/3 dos…` esperado=32 obtido="32" ✅
- **self-consistency** `Um ônibus parte com 40 passageiros. Na primeira pa…` esperado=16 obtido="16" ✅
- **self-consistency** `Se 3 impressoras imprimem 3 páginas em 3 minutos, …` esperado=12 obtido="6" ❌
- **self-consistency** `Um assinante paga R$ 19,90 por mês. Quanto ele eco…` esperado=39.80 obtido="6" ❌
- **self-consistency** `Pedro tinha o dobro da idade de Lia há 5 anos. Hoj…` esperado=25 obtido="25" ✅
- **self-consistency** `Um estoque tem 500 unidades. Na segunda sai 20%, n…` esperado=300 obtido="300" ✅
- **self-consistency** `Chegou antes do prazo e funciona perfeitamente, re…` esperado=positivo obtido="positivo" ✅
- **self-consistency** `Produto veio quebrado e ninguém responde o chat.` esperado=negativo obtido="negativo" ✅
- **self-consistency** `O pedido foi entregue na terça-feira.` esperado=neutro obtido="neutro" ✅
- **self-consistency** `Achei que ia ser ruim, mas me surpreendeu muito po…` esperado=positivo obtido="positivo" ✅
- **self-consistency** `Ótimo, mais uma semana esperando um reembolso que …` esperado=negativo obtido="negativo" ✅
- **self-consistency** `A cor é azul e o cabo tem dois metros.` esperado=neutro obtido="neutro" ✅
- **self-consistency** `Não é ruim, mas também não vale o preço que cobram…` esperado=negativo obtido="negativo" ✅
- **self-consistency** `Atendimento nota dez, resolveram meu problema em m…` esperado=positivo obtido="positivo" ✅


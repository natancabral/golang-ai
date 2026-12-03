# Prompt Engineering — provider `mock`, embeddings `ollama`

_Gerado em 2026-12-02 15:58_

```
$ go run ./cmd/prompteng compare -provider mock -v
```

## Prompt Engineering — `mock` · 16 tarefas

| Técnica | Matemática | Sentimento | Total | Tokens médios (in/out) | Tempo |
|---|---|---|---|---|---|
| zero-shot | 0/8 | 0/8 | **0%** | 20 / 7 | 0s |
| few-shot | 0/8 | 3/8 | **19%** | 46 / 3 | 1ms |
| role/system | 0/8 | 0/8 | **0%** | 31 / 7 | 1ms |
| chain-of-thought | 0/8 | 0/8 | **0%** | 27 / 11 | 0s |
| json estruturado | 0/8 | 0/8 | **0%** | 22 / 11 | 0s |
| self-consistency | 0/8 | 0/8 | **0%** | 139 / 55 | 1ms |

### Detalhes

- **zero-shot** `Uma loja vendeu 23 fones de manhã e o triplo disso…` esperado=85 obtido="" ❌
- **zero-shot** `Um produto custa R$ 120. Ele recebe 25% de descont…` esperado=80 obtido="" ❌
- **zero-shot** `Ana tem 4 caixas com 12 cabos cada. Ela dá 1/3 dos…` esperado=32 obtido="" ❌
- **zero-shot** `Um ônibus parte com 40 passageiros. Na primeira pa…` esperado=16 obtido="" ❌
- **zero-shot** `Se 3 impressoras imprimem 3 páginas em 3 minutos, …` esperado=12 obtido="" ❌
- **zero-shot** `Um assinante paga R$ 19,90 por mês. Quanto ele eco…` esperado=39.80 obtido="" ❌
- **zero-shot** `Pedro tinha o dobro da idade de Lia há 5 anos. Hoj…` esperado=25 obtido="" ❌
- **zero-shot** `Um estoque tem 500 unidades. Na segunda sai 20%, n…` esperado=300 obtido="" ❌
- **zero-shot** `Chegou antes do prazo e funciona perfeitamente, re…` esperado=positivo obtido="[mock] Não tenho informação suficiente para responder: Responda apenas com a resposta final." ❌
- **zero-shot** `Produto veio quebrado e ninguém responde o chat.` esperado=negativo obtido="[mock] Não tenho informação suficiente para responder: Responda apenas com a resposta final." ❌
- **zero-shot** `O pedido foi entregue na terça-feira.` esperado=neutro obtido="[mock] Não tenho informação suficiente para responder: Responda apenas com a resposta final." ❌
- **zero-shot** `Achei que ia ser ruim, mas me surpreendeu muito po…` esperado=positivo obtido="[mock] Não tenho informação suficiente para responder: Responda apenas com a resposta final." ❌
- **zero-shot** `Ótimo, mais uma semana esperando um reembolso que …` esperado=negativo obtido="[mock] Não tenho informação suficiente para responder: Responda apenas com a resposta final." ❌
- **zero-shot** `A cor é azul e o cabo tem dois metros.` esperado=neutro obtido="[mock] Não tenho informação suficiente para responder: Responda apenas com a resposta final." ❌
- **zero-shot** `Não é ruim, mas também não vale o preço que cobram…` esperado=negativo obtido="[mock] Não tenho informação suficiente para responder: Responda apenas com a resposta final." ❌
- **zero-shot** `Atendimento nota dez, resolveram meu problema em m…` esperado=positivo obtido="[mock] Não tenho informação suficiente para responder: Responda apenas com a resposta final." ❌
- **few-shot** `Uma loja vendeu 23 fones de manhã e o triplo disso…` esperado=85 obtido="22" ❌
- **few-shot** `Um produto custa R$ 120. Ele recebe 25% de descont…` esperado=80 obtido="22" ❌
- **few-shot** `Ana tem 4 caixas com 12 cabos cada. Ela dá 1/3 dos…` esperado=32 obtido="22" ❌
- **few-shot** `Um ônibus parte com 40 passageiros. Na primeira pa…` esperado=16 obtido="22" ❌
- **few-shot** `Se 3 impressoras imprimem 3 páginas em 3 minutos, …` esperado=12 obtido="22" ❌
- **few-shot** `Um assinante paga R$ 19,90 por mês. Quanto ele eco…` esperado=39.80 obtido="22" ❌
- **few-shot** `Pedro tinha o dobro da idade de Lia há 5 anos. Hoj…` esperado=25 obtido="22" ❌
- **few-shot** `Um estoque tem 500 unidades. Na segunda sai 20%, n…` esperado=300 obtido="22" ❌
- **few-shot** `Chegou antes do prazo e funciona perfeitamente, re…` esperado=positivo obtido="positivo" ✅
- **few-shot** `Produto veio quebrado e ninguém responde o chat.` esperado=negativo obtido="positivo" ❌
- **few-shot** `O pedido foi entregue na terça-feira.` esperado=neutro obtido="positivo" ❌
- **few-shot** `Achei que ia ser ruim, mas me surpreendeu muito po…` esperado=positivo obtido="positivo" ✅
- **few-shot** `Ótimo, mais uma semana esperando um reembolso que …` esperado=negativo obtido="positivo" ❌
- **few-shot** `A cor é azul e o cabo tem dois metros.` esperado=neutro obtido="positivo" ❌
- **few-shot** `Não é ruim, mas também não vale o preço que cobram…` esperado=negativo obtido="positivo" ❌
- **few-shot** `Atendimento nota dez, resolveram meu problema em m…` esperado=positivo obtido="positivo" ✅
- **role/system** `Uma loja vendeu 23 fones de manhã e o triplo disso…` esperado=85 obtido="" ❌
- **role/system** `Um produto custa R$ 120. Ele recebe 25% de descont…` esperado=80 obtido="" ❌
- **role/system** `Ana tem 4 caixas com 12 cabos cada. Ela dá 1/3 dos…` esperado=32 obtido="" ❌
- **role/system** `Um ônibus parte com 40 passageiros. Na primeira pa…` esperado=16 obtido="" ❌
- **role/system** `Se 3 impressoras imprimem 3 páginas em 3 minutos, …` esperado=12 obtido="" ❌
- **role/system** `Um assinante paga R$ 19,90 por mês. Quanto ele eco…` esperado=39.80 obtido="" ❌
- **role/system** `Pedro tinha o dobro da idade de Lia há 5 anos. Hoj…` esperado=25 obtido="" ❌
- **role/system** `Um estoque tem 500 unidades. Na segunda sai 20%, n…` esperado=300 obtido="" ❌
- **role/system** `Chegou antes do prazo e funciona perfeitamente, re…` esperado=positivo obtido="[mock] Não tenho informação suficiente para responder: Responda apenas com a resposta final." ❌
- **role/system** `Produto veio quebrado e ninguém responde o chat.` esperado=negativo obtido="[mock] Não tenho informação suficiente para responder: Responda apenas com a resposta final." ❌
- **role/system** `O pedido foi entregue na terça-feira.` esperado=neutro obtido="[mock] Não tenho informação suficiente para responder: Responda apenas com a resposta final." ❌
- **role/system** `Achei que ia ser ruim, mas me surpreendeu muito po…` esperado=positivo obtido="[mock] Não tenho informação suficiente para responder: Responda apenas com a resposta final." ❌
- **role/system** `Ótimo, mais uma semana esperando um reembolso que …` esperado=negativo obtido="[mock] Não tenho informação suficiente para responder: Responda apenas com a resposta final." ❌
- **role/system** `A cor é azul e o cabo tem dois metros.` esperado=neutro obtido="[mock] Não tenho informação suficiente para responder: Responda apenas com a resposta final." ❌
- **role/system** `Não é ruim, mas também não vale o preço que cobram…` esperado=negativo obtido="[mock] Não tenho informação suficiente para responder: Responda apenas com a resposta final." ❌
- **role/system** `Atendimento nota dez, resolveram meu problema em m…` esperado=positivo obtido="[mock] Não tenho informação suficiente para responder: Responda apenas com a resposta final." ❌
- **chain-of-thought** `Uma loja vendeu 23 fones de manhã e o triplo disso…` esperado=85 obtido="" ❌
- **chain-of-thought** `Um produto custa R$ 120. Ele recebe 25% de descont…` esperado=80 obtido="" ❌
- **chain-of-thought** `Ana tem 4 caixas com 12 cabos cada. Ela dá 1/3 dos…` esperado=32 obtido="" ❌
- **chain-of-thought** `Um ônibus parte com 40 passageiros. Na primeira pa…` esperado=16 obtido="" ❌
- **chain-of-thought** `Se 3 impressoras imprimem 3 páginas em 3 minutos, …` esperado=12 obtido="" ❌
- **chain-of-thought** `Um assinante paga R$ 19,90 por mês. Quanto ele eco…` esperado=39.80 obtido="" ❌
- **chain-of-thought** `Pedro tinha o dobro da idade de Lia há 5 anos. Hoj…` esperado=25 obtido="" ❌
- **chain-of-thought** `Um estoque tem 500 unidades. Na segunda sai 20%, n…` esperado=300 obtido="" ❌
- **chain-of-thought** `Chegou antes do prazo e funciona perfeitamente, re…` esperado=positivo obtido="<resposta>" ❌
- **chain-of-thought** `Produto veio quebrado e ninguém responde o chat.` esperado=negativo obtido="<resposta>" ❌
- **chain-of-thought** `O pedido foi entregue na terça-feira.` esperado=neutro obtido="<resposta>" ❌
- **chain-of-thought** `Achei que ia ser ruim, mas me surpreendeu muito po…` esperado=positivo obtido="<resposta>" ❌
- **chain-of-thought** `Ótimo, mais uma semana esperando um reembolso que …` esperado=negativo obtido="<resposta>" ❌
- **chain-of-thought** `A cor é azul e o cabo tem dois metros.` esperado=neutro obtido="<resposta>" ❌
- **chain-of-thought** `Não é ruim, mas também não vale o preço que cobram…` esperado=negativo obtido="<resposta>" ❌
- **chain-of-thought** `Atendimento nota dez, resolveram meu problema em m…` esperado=positivo obtido="<resposta>" ❌
- **json estruturado** `Uma loja vendeu 23 fones de manhã e o triplo disso…` esperado=85 obtido="" ❌
- **json estruturado** `Um produto custa R$ 120. Ele recebe 25% de descont…` esperado=80 obtido="" ❌
- **json estruturado** `Ana tem 4 caixas com 12 cabos cada. Ela dá 1/3 dos…` esperado=32 obtido="" ❌
- **json estruturado** `Um ônibus parte com 40 passageiros. Na primeira pa…` esperado=16 obtido="" ❌
- **json estruturado** `Se 3 impressoras imprimem 3 páginas em 3 minutos, …` esperado=12 obtido="" ❌
- **json estruturado** `Um assinante paga R$ 19,90 por mês. Quanto ele eco…` esperado=39.80 obtido="" ❌
- **json estruturado** `Pedro tinha o dobro da idade de Lia há 5 anos. Hoj…` esperado=25 obtido="" ❌
- **json estruturado** `Um estoque tem 500 unidades. Na segunda sai 20%, n…` esperado=300 obtido="" ❌
- **json estruturado** `Chegou antes do prazo e funciona perfeitamente, re…` esperado=positivo obtido="Não tenho informação suficiente para responder: Responda SOMENTE com JSON no formato {\"raciocinio\": \"...\", \"answer\": \"...\"}." ❌
- **json estruturado** `Produto veio quebrado e ninguém responde o chat.` esperado=negativo obtido="Não tenho informação suficiente para responder: Responda SOMENTE com JSON no formato {\"raciocinio\": \"...\", \"answer\": \"...\"}." ❌
- **json estruturado** `O pedido foi entregue na terça-feira.` esperado=neutro obtido="Não tenho informação suficiente para responder: Responda SOMENTE com JSON no formato {\"raciocinio\": \"...\", \"answer\": \"...\"}." ❌
- **json estruturado** `Achei que ia ser ruim, mas me surpreendeu muito po…` esperado=positivo obtido="Não tenho informação suficiente para responder: Responda SOMENTE com JSON no formato {\"raciocinio\": \"...\", \"answer\": \"...\"}." ❌
- **json estruturado** `Ótimo, mais uma semana esperando um reembolso que …` esperado=negativo obtido="Não tenho informação suficiente para responder: Responda SOMENTE com JSON no formato {\"raciocinio\": \"...\", \"answer\": \"...\"}." ❌
- **json estruturado** `A cor é azul e o cabo tem dois metros.` esperado=neutro obtido="Não tenho informação suficiente para responder: Responda SOMENTE com JSON no formato {\"raciocinio\": \"...\", \"answer\": \"...\"}." ❌
- **json estruturado** `Não é ruim, mas também não vale o preço que cobram…` esperado=negativo obtido="Não tenho informação suficiente para responder: Responda SOMENTE com JSON no formato {\"raciocinio\": \"...\", \"answer\": \"...\"}." ❌
- **json estruturado** `Atendimento nota dez, resolveram meu problema em m…` esperado=positivo obtido="Não tenho informação suficiente para responder: Responda SOMENTE com JSON no formato {\"raciocinio\": \"...\", \"answer\": \"...\"}." ❌
- **self-consistency** `Uma loja vendeu 23 fones de manhã e o triplo disso…` esperado=85 obtido="" ❌
- **self-consistency** `Um produto custa R$ 120. Ele recebe 25% de descont…` esperado=80 obtido="" ❌
- **self-consistency** `Ana tem 4 caixas com 12 cabos cada. Ela dá 1/3 dos…` esperado=32 obtido="" ❌
- **self-consistency** `Um ônibus parte com 40 passageiros. Na primeira pa…` esperado=16 obtido="" ❌
- **self-consistency** `Se 3 impressoras imprimem 3 páginas em 3 minutos, …` esperado=12 obtido="" ❌
- **self-consistency** `Um assinante paga R$ 19,90 por mês. Quanto ele eco…` esperado=39.80 obtido="" ❌
- **self-consistency** `Pedro tinha o dobro da idade de Lia há 5 anos. Hoj…` esperado=25 obtido="" ❌
- **self-consistency** `Um estoque tem 500 unidades. Na segunda sai 20%, n…` esperado=300 obtido="" ❌
- **self-consistency** `Chegou antes do prazo e funciona perfeitamente, re…` esperado=positivo obtido="<resposta>" ❌
- **self-consistency** `Produto veio quebrado e ninguém responde o chat.` esperado=negativo obtido="<resposta>" ❌
- **self-consistency** `O pedido foi entregue na terça-feira.` esperado=neutro obtido="<resposta>" ❌
- **self-consistency** `Achei que ia ser ruim, mas me surpreendeu muito po…` esperado=positivo obtido="<resposta>" ❌
- **self-consistency** `Ótimo, mais uma semana esperando um reembolso que …` esperado=negativo obtido="<resposta>" ❌
- **self-consistency** `A cor é azul e o cabo tem dois metros.` esperado=neutro obtido="<resposta>" ❌
- **self-consistency** `Não é ruim, mas também não vale o preço que cobram…` esperado=negativo obtido="<resposta>" ❌
- **self-consistency** `Atendimento nota dez, resolveram meu problema em m…` esperado=positivo obtido="<resposta>" ❌


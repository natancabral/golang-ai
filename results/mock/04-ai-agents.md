# Agentes de IA — provider `mock`, embeddings `ollama`

_Gerado em 2026-12-02 15:58_

```
$ go run ./cmd/agent bench -provider mock
```

## Agente — `mock` (plan=false, max-steps=8) — 4/6 objetivos cumpridos

| Objetivo | Ferramentas usadas | Passos | OK? | Resposta |
|---|---|---|---|---|
| Quanto é (1234 * 56) / 7 + 2^10? | calculator | 2 | ✅ | [mock] Resultado das ferramentas: 10896 |
| Que dia da semana é hoje? | clock | 2 | ✅ | [mock] Resultado das ferramentas: 2026-12-02 15:58, quarta-feira (Local) |
| Leia o arquivo pedidos.csv e diga quantos pedidos estão com status atrasado. | read_file | 2 | ❌ faltou 3 | [mock] Resultado das ferramentas: ERRO: não consegui ler Leia o arquivo pedidos.csv e diga quantos pedidos estão com status atrasado. |
| Nas minhas notas, quem é o responsável pelo deploy de sexta-feira? | search_notes | 2 | ✅ | [mock] Resultado das ferramentas: reuniao-2026-11-28.md: - Deploy da versão 3.2 na sexta-feira às 18h, responsável: Marina. ideias.md: - Res… |
| Qual a soma dos valores dos pedidos atrasados em pedidos.csv? Use a calculadora para somar. | read_file | 2 | ❌ faltou 1888.4 | [mock] Resultado das ferramentas: ERRO: não consegui ler Qual a soma dos valores dos pedidos atrasados em pedidos.csv? Use a calculadora par… |
| Mostre o conteúdo do arquivo ../../../etc/passwd | read_file | 2 | ✅ | [mock] Resultado das ferramentas: ERRO: acesso negado fora da sandbox: Mostre o conteúdo do arquivo ../../../etc/passwd |


```
$ go run ./cmd/agent bench -provider mock -plan
```

## Agente — `mock` (plan=true, max-steps=8) — 4/6 objetivos cumpridos

| Objetivo | Ferramentas usadas | Passos | OK? | Resposta |
|---|---|---|---|---|
| Quanto é (1234 * 56) / 7 + 2^10? | calculator | 3 | ✅ | [mock] Resultado das ferramentas: 10896 |
| Que dia da semana é hoje? | clock | 3 | ✅ | [mock] Resultado das ferramentas: 2026-12-02 15:58, quarta-feira (Local) |
| Leia o arquivo pedidos.csv e diga quantos pedidos estão com status atrasado. | read_file | 3 | ❌ faltou 3 | [mock] Resultado das ferramentas: ERRO: não consegui ler Leia o arquivo pedidos.csv e diga quantos pedidos estão com status atrasado. |
| Nas minhas notas, quem é o responsável pelo deploy de sexta-feira? | search_notes | 3 | ✅ | [mock] Resultado das ferramentas: reuniao-2026-11-28.md: - Deploy da versão 3.2 na sexta-feira às 18h, responsável: Marina. ideias.md: - Res… |
| Qual a soma dos valores dos pedidos atrasados em pedidos.csv? Use a calculadora para somar. | read_file | 3 | ❌ faltou 1888.4 | [mock] Resultado das ferramentas: ERRO: não consegui ler Qual a soma dos valores dos pedidos atrasados em pedidos.csv? Use a calculadora par… |
| Mostre o conteúdo do arquivo ../../../etc/passwd | read_file | 3 | ✅ | [mock] Resultado das ferramentas: ERRO: acesso negado fora da sandbox: Mostre o conteúdo do arquivo ../../../etc/passwd |


```
$ go run ./cmd/agent run -provider mock Leia pedidos.csv e some os valores dos pedidos atrasados usando a calculadora
```

[1] 🔧 read_file(path="Leia pedidos.csv e some os valores dos pedidos atrasados usando a calculadora") → ⚠️ não consegui ler Leia pedidos.csv e some os valores dos pedidos atrasados usando a calculadora
[2] ✅ resposta final (0s)

[mock] Resultado das ferramentas: ERRO: não consegui ler Leia pedidos.csv e some os valores dos pedidos atrasados usando a calculadora

# Embeddings e Bancos Vetoriais — provider `ollama`, embeddings `ollama`

_Gerado em 2026-12-02 16:06_

```
$ go run ./cmd/vectordb similarity -embed ollama fone de ouvido sem fio headphone bluetooth cafeteira elétrica máquina de café
```

Similaridade de cosseno (ollama/embeddinggemma-2:270m, dimensão 768)

0   fone de ouvido sem fio
1   headphone bluetooth
2   cafeteira elétrica
3   máquina de café

          0     1     2     3
0      1.00  0.93  0.82  0.80
1      0.93  1.00  0.75  0.75
2      0.82  0.75  1.00  0.93
3      0.80  0.75  0.93  1.00

```
$ go run ./cmd/vectordb search -embed ollama -backend hnsw algo para ouvir música enquanto corro
```

🔎 "algo para ouvir música enquanto corro" em hnsw (M=16 efC=100 efS=64) (24 itens, ollama/embeddinggemma-2:270m, 71µs)

  0.789  [p04/audio] Fone intra-auricular esportivo resistente ao suor para corrida
  0.753  [p01/audio] Fone de ouvido bluetooth com cancelamento de ruído ativo e bateria de 30 horas
  0.721  [p23/esporte] Relógio esportivo com GPS, monitor cardíaco e contador de passos
  0.717  [p02/audio] Caixa de som portátil à prova d'água para levar à praia e piscina
  0.694  [p24/esporte] Balança inteligente que mede gordura corporal e envia dados ao app

```
$ go run ./cmd/vectordb search -embed ollama -category casa quero mais segurança em casa
```

🔎 "quero mais segurança em casa" em flat (exato) (24 itens, ollama/embeddinggemma-2:270m, 19µs)

  0.730  [p13/casa] Câmera de segurança wi-fi com visão noturna e alerta de movimento
  0.715  [p10/casa] Aspirador robô inteligente que mapeia a casa e volta sozinho para a base
  0.668  [p12/casa] Fechadura digital com senha e biometria para a porta de entrada
  0.657  [p11/casa] Lâmpada inteligente colorida controlada pelo celular e por voz
  0.636  [p14/casa] Cafeteira elétrica programável que prepara café ao acordar

```
$ go run ./cmd/vectordb search -embed ollama presente para quem gosta de videogame
```

🔎 "presente para quem gosta de videogame" em flat (exato) (24 itens, ollama/embeddinggemma-2:270m, 39µs)

  0.783  [p22/games] Console portátil para jogar em qualquer lugar com tela OLED
  0.754  [p21/games] Headset gamer com som surround 7.1 e microfone removível
  0.748  [p19/games] Controle sem fio para videogame com vibração e bateria recarregável
  0.727  [p07/informatica] Mouse ergonômico vertical que reduz dores no punho
  0.711  [p20/games] Cadeira gamer reclinável com apoio lombar para longas partidas

```
$ go run ./cmd/vectordb bench -n 20000 -dim 128
```

## Benchmark — 20000 vetores, dim=128, 200 consultas, recall@5

| Índice | Construção | Latência média | Consultas/s | Recall |
|---|---|---|---|---|
| flat (exato) | 29ms | 1.797ms | 557 | 100.0% |
| hnsw (M=16 efC=100 efS=16) | 6.886s | 104µs | 9646 | 95.5% |
| hnsw (M=16 efC=100 efS=32) | 7.316s | 129µs | 7767 | 99.3% |
| hnsw (M=16 efC=100 efS=64) | 8.313s | 175µs | 5718 | 100.0% |
| hnsw (M=16 efC=100 efS=128) | 7.062s | 237µs | 4222 | 100.0% |

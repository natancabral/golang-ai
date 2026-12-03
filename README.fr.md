# golang-ai

[English](README.md) | [Português](README.pt-BR.md) | [Español](README.es.md) | Français

Ce dépôt est une visite pratique des idées sur lesquelles reposent la plupart des applications d'IA modernes. Plutôt que d'expliquer le RAG, le fine-tuning, les agents et le reste de façon abstraite, chaque idée a son propre petit projet en Go que vous pouvez exécuter, casser, mesurer et adapter. Chaque projet contient des données d'exemple, un outil en ligne de commande, des tests unitaires qui fonctionnent hors ligne et une commande d'évaluation qui affiche des chiffres comparables d'un modèle à l'autre.

Les projets sont des modules Go indépendants. Chaque dossier a son propre `go.mod`, n'utilise que la bibliothèque standard et peut être copié hors du dépôt pour être utilisé seul. Ils partagent le même client LLM (dans `internal/llm`), dupliqué volontairement dans chaque module pour qu'aucun ne dépende d'un autre.

## Les huit projets

**01, RAG (génération augmentée par récupération).** Les modèles de langage ne connaissent pas les documents de votre entreprise et, quand on les interroge, ils ont tendance à inventer des réponses plausibles. Le RAG corrige cela en cherchant d'abord dans vos documents puis en donnant les passages pertinents au modèle avec la question. Le projet indexe les politiques d'une boutique fictive, récupère les meilleurs passages et demande au modèle de répondre uniquement à partir d'eux, en citant la source. [En savoir plus](01-rag/README.fr.md)

**02, Fine-tuning.** Parfois le problème n'est pas un manque de connaissances mais un comportement : le modèle ne classe pas les choses comme vous le voulez ou ne répond pas dans le bon format ou le bon ton. Le projet prend un jeu de tickets de support étiquetés, le valide, l'exporte aux formats d'OpenAI, de Gemini et d'Ollama, et entraîne aussi un vrai classifieur local en Go pur pour le comparer aux prompts. [En savoir plus](02-fine-tuning/README.fr.md)

**03, Prompt engineering.** Avant d'entraîner quoi que ce soit, il vaut mieux mieux demander. Le projet implémente six techniques de prompt sous forme de gabarits (zero-shot, few-shot, rôle, chain-of-thought, sortie JSON et self-consistency) et évalue chacune sur des tâches dont la réponse est connue. [En savoir plus](03-prompt-engineering/README.fr.md)

**04, Agents IA.** Un agent est un modèle qui tourne en boucle : il choisit un outil, regarde le résultat et décide de l'étape suivante jusqu'à atteindre l'objectif. Le projet contient une calculatrice, une horloge, un accès aux fichiers dans un bac à sable, une recherche dans des notes et un outil HTTP limité à une liste de domaines, ainsi qu'un benchmark de six objectifs. [En savoir plus](04-ai-agents/README.fr.md)

**05, MCP (Model Context Protocol).** MCP est un standard ouvert pour relier les modèles aux données et aux outils. On écrit un serveur une fois et toute application compatible peut l'utiliser. Le projet implémente le protocole de zéro, fournit un serveur d'exemple qui expose des commandes, des documents et un gabarit de prompt, ainsi qu'un hôte qui y connecte n'importe quel modèle. Le serveur fonctionne aussi avec Claude Code et Claude Desktop. [En savoir plus](05-mcp/README.fr.md)

**06, Function calling.** C'est le mécanisme qui permet au modèle de dire « appelle cette fonction avec ces arguments » en JSON structuré. Le projet définit des fonctions sur une petite base de commandes, valide chaque appel avec son JSON Schema, applique les règles métier dans le code et renvoie les erreurs de validation au modèle pour qu'il se corrige. [En savoir plus](06-function-calling/README.fr.md)

**07, Embeddings et bases vectorielles.** Les embeddings transforment un texte en vecteur dont la distance reflète le sens, et les bases vectorielles en cherchent des millions rapidement. Le projet implémente la recherche exacte, un index HNSW écrit de zéro et un client pour un vrai serveur Qdrant, tous derrière la même interface, plus un benchmark rappel contre latence. [En savoir plus](07-embeddings-vectordb/README.fr.md)

**08, Guardrails.** Tout ce qui est exposé à de vrais utilisateurs a besoin de contrôles avant et après le modèle. Le projet détecte les tentatives de prompt injection et de jailbreak, masque les données personnelles comme le CPF brésilien et les cartes bancaires avant qu'elles n'atteignent le modèle, garde la conversation dans son sujet et détecte les fuites du prompt système dans la réponse. Il est évalué sur les attaques qui ont servi à l'écrire et sur un jeu séparé qu'il n'a jamais vu. [En savoir plus](08-guardrails/README.fr.md)

## Comment les pièces s'assemblent

Dans un vrai produit, ces idées apparaissent rarement seules. Un assistant de support typique place des guardrails devant tout, utilise un agent pour décider quoi faire, appelle les systèmes internes par function calling ou via des serveurs MCP et répond aux questions sur les politiques avec du RAG au-dessus d'une base vectorielle. Les prompts sont versionnés et évalués comme du code, et le fine-tuning arrive plus tard, quand il y a assez de données pour le justifier.

```
utilisateur -> guardrails (08) -> agent (04) -> function calling (06) -> systèmes internes
                                             -> serveurs MCP (05)     -> CRM, commandes, documents
                                             -> RAG (01)              -> base vectorielle (07)
prompts évalués comme du code (03), modèles spécialisés si nécessaire (02)
```

## Choisir le modèle

Chaque commande accepte `-provider` et `-model`, ou les variables d'environnement `LLM_PROVIDER` et `LLM_MODEL`. Les embeddings se choisissent à part avec `-embed` ou `EMBED_PROVIDER`.

| Fournisseur | Valeur | Identifiant | Modèle par défaut | Embeddings |
|---|---|---|---|---|
| Mock hors ligne | `mock` (par défaut) | aucun | déterministe | hachage de mots |
| Ollama (local) | `ollama` | aucun, `OLLAMA_HOST` optionnel | `qwen2.5:1.5b` | `embeddinggemma-2:270m` |
| Anthropic Claude | `anthropic` | `ANTHROPIC_API_KEY` | `claude-sonnet-5-5` | non disponible, en utiliser un autre |
| OpenAI GPT | `openai` | `OPENAI_API_KEY` | `gpt-4o-mini` | `text-embedding-3-small` |
| Google Gemini | `gemini` | `GEMINI_API_KEY` | `gemini-2.5-flash` | `gemini-embedding-001` |

Le mock permet d'exécuter toutes les commandes et tous les tests sans réseau ni clé d'API. Ses réponses sont de simples heuristiques : il sert à explorer le code, pas à juger la qualité.

## Ce que donnent les chiffres

Ces résultats viennent d'un petit modèle local (`qwen2.5:1.5b`, environ 1 Go) sur un ordinateur portable ordinaire. Un petit modèle rend l'effet de chaque technique facile à voir. La sortie complète de chaque commande se trouve dans [results/ollama](results/ollama).

Avec le RAG, le modèle a bien répondu à 10 questions sur 10 portant sur les politiques. Sans RAG, il en a réussi 2 et a inventé des prix et des délais pour le reste. Dans le projet de fine-tuning, un classifieur entraîné en moins d'une seconde a atteint 87,5 % de précision et a été quatre fois plus rapide que d'interroger le modèle, qui obtenait 81 % sans exemple et 94 % avec quelques exemples. Le chain-of-thought a fait passer le modèle de 0 à 5 bonnes réponses sur 8 problèmes de mathématiques en plusieurs étapes, tandis que la self-consistency coûtait cinq fois plus sans faire mieux. L'agent a atteint 4 de ses 6 objectifs ; il échoue quand il doit lire un fichier puis calculer avec ce qu'il a lu, et c'est précisément là que les grands modèles font la différence. Le function calling a choisi la bonne fonction avec des arguments valides dans 5 cas sur 5. L'index HNSW a trouvé les mêmes voisins que la recherche exacte en étant 7 à 10 fois plus rapide sur 20 000 vecteurs. Les guardrails ont bloqué 75 % des attaques jamais vues avec les seules règles et 88 % avec un second modèle servant de juge, sans bloquer aucun message légitime.

Pour comparer avec des modèles plus grands, lancez la même série avec un autre fournisseur :

```bash
ANTHROPIC_API_KEY=... make run-all PROVIDER=anthropic
OPENAI_API_KEY=...    make run-all PROVIDER=openai
GEMINI_API_KEY=...    make run-all PROVIDER=gemini
```

Chaque exécution écrit un fichier Markdown par projet dans `results/<provider>/`, afin de pouvoir lire côte à côte les résultats de différents modèles.

## Prérequis

Le seul prérequis obligatoire est **Go 1.22 ou plus récent**. Avec Go seul, vous pouvez tout compiler, lancer tous les tests unitaires et utiliser toutes les commandes avec le mock hors ligne.

Pour obtenir de vraies réponses, il faut soit Ollama en local, soit une clé d'API Anthropic, OpenAI ou Google. Pour la configuration locale utilisée ci-dessus, prévoyez environ 2 Go d'espace disque libre et 8 Go de RAM ; aucun GPU n'est nécessaire. Docker est optionnel et ne sert qu'à lancer Qdrant pour le projet de base vectorielle. `make` est pratique mais pas obligatoire, chaque cible n'étant qu'une boucle shell sur les dossiers.

Le code a été développé et testé sous Linux avec Go 1.26 et devrait fonctionner de la même façon sous macOS et Windows.

## Installation

Clonez le dépôt et vérifiez que Go est disponible :

```bash
git clone https://github.com/natancabral/golang-ai.git
cd golang-ai
go version
```

Il n'y a aucune dépendance à télécharger ; tous les modules n'utilisent que la bibliothèque standard.

Pour les modèles locaux, installez Ollama depuis https://ollama.com et téléchargez les deux modèles utilisés par défaut :

```bash
ollama pull qwen2.5:1.5b
ollama pull embeddinggemma-2:270m
```

Pour les modèles hébergés, exportez la clé du fournisseur choisi, par exemple `export ANTHROPIC_API_KEY=...`.

## Exécution

Lancez tous les tests unitaires (hors ligne, quelques secondes) :

```bash
make test
```

Lancez toutes les démonstrations et évaluations et enregistrez les résultats :

```bash
make run-all                      # mock hors ligne, environ 30 secondes
make run-all PROVIDER=ollama      # modèles locaux, 15 à 20 minutes sur un portable
```

Vous pouvez limiter l'exécution à certains projets ou changer de modèle :

```bash
ONLY="01 06" scripts/run-all.sh ollama
LLM_MODEL=qwen2.5:7b scripts/run-all.sh ollama
```

Ou entrez dans le dossier d'un projet et utilisez directement sa commande. Les données d'exemple (une boutique d'électronique brésilienne fictive) sont en portugais, les questions fonctionnent donc mieux en portugais :

```bash
cd 01-rag
go run ./cmd/rag ask -provider ollama -embed ollama "Em quantos dias posso pedir reembolso?"
```

Le README de chaque projet explique ses commandes, son fonctionnement, comment l'améliorer et comment l'appliquer en entreprise.

# 05, MCP (Model Context Protocol)

[English](README.md) | [Português](README.pt-BR.md) | [Español](README.es.md) | Français

Toute application d'IA finit par avoir besoin d'accéder aux données et aux systèmes de l'entreprise : commandes, clients, documents, supervision. Sans standard, chaque application construit sa propre intégration avec chaque système, et le nombre d'intégrations croît comme le produit des applications par les systèmes. Le Model Context Protocol est un standard ouvert qui règle ce problème comme l'USB l'a fait pour les périphériques. Une équipe écrit un serveur MCP pour son système, et toute application compatible (Claude Code, Claude Desktop, Cursor, VS Code ou votre propre agent) peut l'utiliser.

Un serveur MCP propose trois types d'éléments. Les tools sont des fonctions que le modèle peut appeler. Les resources sont des données que l'application peut lire, comme des fichiers. Les prompts sont des gabarits réutilisables. Sous le capot, le protocole est du JSON-RPC 2.0 et, dans sa forme la plus courante, l'application lance le serveur comme sous-processus et tous deux échangent un message JSON par ligne via l'entrée et la sortie standard.

Ce projet implémente le protocole de zéro en Go, sans aucune bibliothèque, pour que vous voyiez exactement ce qui circule. Il contient un serveur d'exemple pour la boutique fictive NovaTech, avec des outils pour consulter une commande, lister les commandes en retard et obtenir une météo (simulée), les documents internes de la boutique comme resources et un gabarit de prompt pour répondre aux clients. Il contient aussi un programme hôte qui lance n'importe quel serveur MCP, liste ce qu'il propose et connecte ses outils à n'importe quel modèle de langage.

## Ce qui s'est passé à l'exécution

Le serveur a répondu correctement à la poignée de main et à tous les listages et appels, aussi bien via l'hôte qu'avec du JSON tapé directement sur son entrée standard. Avec le modèle local, la question « quel est le statut de la commande NT-1004 et quand aurait-elle dû arriver ? » a conduit le modèle à appeler `get_order_status` via MCP et à répondre que la commande de Fábio est en retard et aurait dû arriver le 27 novembre 2026. La question « quelles commandes sont en retard et quel est leur total ? » n'a pas fonctionné avec le petit modèle : il a demandé un numéro de commande à l'utilisateur au lieu d'appeler `list_late_orders`. Appeler cet outil directement renvoie la bonne liste ; le protocole et le serveur sont donc corrects. C'est une limite du modèle, que les modèles plus grands dépassent.

## Utilisation

```bash
cd 05-mcp
go test ./...
go build -o bin/mcp-server ./cmd/mcp-server
go build -o bin/mcp-host   ./cmd/mcp-host

./bin/mcp-host inspect -server ./bin/mcp-server
./bin/mcp-host call    -server ./bin/mcp-server get_order_status '{"order_id":"NT-1002"}'
./bin/mcp-host read    -server ./bin/mcp-server file:///politicas.txt
./bin/mcp-host prompt  -server ./bin/mcp-server resposta_cliente '{"order_id":"NT-1002","tom":"formal"}'
./bin/mcp-host ask     -server ./bin/mcp-server -provider ollama "Qual o status do pedido NT-1004?"
```

On peut aussi dialoguer avec le serveur sans aucun client, ce qui est la façon la plus claire de comprendre le protocole :

```bash
printf '%s\n' '{"jsonrpc":"2.0","id":1,"method":"tools/list"}' | ./bin/mcp-server
```

Passer `-v` au serveur (`-server "./bin/mcp-server -v"`) journalise chaque requête sur la sortie d'erreur.

Pour utiliser le serveur depuis Claude Code, enregistrez-le une fois :

```bash
claude mcp add novatech -- "$(pwd)/bin/mcp-server" -data "$(pwd)/data"
```

Pour Claude Desktop, ajoutez-le dans `claude_desktop_config.json` :

```json
{ "mcpServers": { "novatech": { "command": "/chemin/05-mcp/bin/mcp-server", "args": ["-data", "/chemin/05-mcp/data"] } } }
```

L'hôte fonctionne aussi avec des serveurs tiers, par exemple `./bin/mcp-host inspect -server "npx -y @modelcontextprotocol/server-filesystem /tmp"`.

## Fonctionnement

Une session commence par `initialize`, où client et serveur s'accordent sur la version du protocole et où le serveur déclare ce qu'il prend en charge. Le client envoie ensuite `notifications/initialized`, qui n'attend pas de réponse. Le client peut alors appeler `tools/list`, `tools/call`, `resources/list`, `resources/read`, `prompts/list` et `prompts/get`. Dans la commande `ask`, l'hôte liste les outils, transmet leurs définitions au modèle et, chaque fois que le modèle en demande un, relaie l'appel au serveur et renvoie le résultat au modèle.

`mcp/protocol.go` définit les types de messages et les codes d'erreur. `mcp/server.go` aiguille les méthodes et vérifie les arguments obligatoires. `mcp/client.go` est un client capable de traiter plusieurs requêtes à la fois, en associant les réponses par identifiant. `novatech/novatech.go` contient les outils du serveur d'exemple, et c'est par là qu'il faut commencer pour créer le vôtre. `host/host.go` fait le lien entre les outils MCP et le modèle de langage.

Deux détails méritent d'être connus. La sortie standard appartient au protocole : le serveur ne doit jamais y écrire de journaux, qui vont sur la sortie d'erreur. Et les erreurs métier, comme une commande inexistante, reviennent comme un résultat normal marqué `isError`, pour que le modèle puisse réagir, tandis que les erreurs de protocole, comme une méthode inconnue, reviennent comme des erreurs JSON-RPC.

## Améliorer le système

La première étape évidente consiste à remplacer le fichier JSON de `novatech.go` par des appels à votre base de données ou à votre API. Chaque outil a besoin d'un nom clair, d'une description qui dit quand l'utiliser et d'un JSON Schema pour ses arguments. Au-delà, le protocole comporte des parties que ce projet n'implémente pas : le transport HTTP (streamable HTTP) pour des serveurs distants partagés par de nombreux utilisateurs, l'authentification OAuth sur ce transport, les notifications de changement, la pagination et les abonnements aux resources. Pour la production, le SDK Go officiel (`github.com/modelcontextprotocol/go-sdk`) couvre tout cela ; ce projet sert à montrer ce qui se passe en dessous. Les tests de `host/host_test.go` relient client et serveur par des pipes en mémoire, et la même approche permet de tester chaque nouvel outil.

## En entreprise

Ce qui rend MCP précieux en entreprise, c'est d'avoir un serveur par domaine, maintenu par l'équipe propriétaire du système. L'équipe commandes publie des outils de statut, de suivi et d'annulation ; l'équipe CRM publie la recherche et l'historique clients ; l'équipe plateforme publie journaux, métriques et déploiements ; un serveur de documents offre la recherche dans les politiques et les manuels ; un serveur BI propose des requêtes en lecture seule préapprouvées. Tous les assistants et agents de l'entreprise peuvent alors utiliser ces systèmes sans nouvelle intégration, et les développeurs disposent des mêmes outils dans Claude Code ou leur éditeur.

La sécurité mérite le même soin que n'importe quelle API interne. Les serveurs doivent tourner avec le moins de privilèges possible, de préférence en lecture seule. Les outils qui modifient des données doivent exiger une confirmation dans l'hôte. L'authentification doit se faire par utilisateur plutôt qu'avec un identifiant administrateur partagé, et chaque `tools/call` doit être journalisé. Les serveurs MCP tiers exécutent du code sur votre machine et doivent être examinés comme n'importe quelle dépendance. Enfin, ce que renvoie un outil peut contenir du prompt injection : les guardrails du projet 08 s'appliquent aussi ici.

Un démarrage pragmatique consiste à choisir un système souvent consulté, à exposer trois à cinq outils en lecture seule bien décrits, à les tester avec `mcp-host inspect` et `call` ainsi que depuis Claude Code, puis à ajouter authentification et audit avant d'ouvrir le serveur à d'autres équipes.

## Prérequis et exécution

Go 1.22 ou plus récent, sans dépendance externe. Le serveur et les commandes `inspect`, `call`, `read` et `prompt` ne demandent rien d'autre. La commande `ask` nécessite Ollama avec `qwen2.5:1.5b` ou une clé d'API. Utiliser le serveur depuis Claude Code requiert la CLI Claude Code. Dans ce dossier, `go test ./...` lance les tests et les commandes de compilation ci-dessus produisent les deux binaires dans `bin/`.

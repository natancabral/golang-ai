# 04, Agents IA

[English](README.md) | [Português](README.pt-BR.md) | [Español](README.es.md) | Français

Un chatbot répond ; un agent agit. Un agent est un modèle de langage qui tourne dans une boucle. Il reçoit un objectif, choisit un outil, regarde le résultat, décide de l'étape suivante et continue jusqu'à pouvoir donner une réponse finale. Pour additionner les commandes en retard d'un tableur, par exemple, il lit d'abord le fichier, transmet ensuite les bons nombres à une calculatrice, et seulement alors il répond.

Ce projet implémente cette boucle en Go avec quelques outils : une calculatrice dotée de son propre analyseur d'expressions, une horloge, la lecture et le listage de fichiers limités à un dossier isolé, une recherche dans des comptes rendus de réunion et un client HTTP qui n'accède qu'aux domaines d'une liste autorisée. Il garde la trace de chaque étape, impose une limite d'étapes, peut se souvenir des tours précédents d'une conversation et propose un mode de planification facultatif dans lequel le modèle écrit un plan avant d'agir. Un benchmark de six objectifs, dont un qui tente de lire `/etc/passwd`, vérifie la réponse et les outils réellement utilisés.

## Ce qui s'est passé à l'exécution

Avec le petit modèle local (`qwen2.5:1.5b`), l'agent a atteint 4 objectifs sur 6. Il a résolu le calcul avec la calculatrice, utilisé l'horloge pour donner le jour de la semaine, lu le CSV et compté les commandes en retard, trouvé dans les notes la personne responsable du déploiement du vendredi, et il a été empêché de sortir du dossier isolé. Il a échoué quand il devait lire le CSV puis additionner les valeurs trouvées : au lieu de lire d'abord, il a envoyé à la calculatrice quelque chose qui ressemblait à du SQL. Enchaîner deux étapes dépendantes est précisément là où les grands modèles font la différence ; cet objectif est donc un bon étalon pour essayer d'autres fournisseurs.

Les exécutions ont aussi révélé deux problèmes dans le code, tous deux corrigés. Le petit modèle écrivait parfois l'appel d'outil sous forme de texte JSON au lieu d'utiliser le champ prévu, et l'agent le prenait pour la réponse finale. Le client LLM reconnaît désormais ce motif, mais uniquement pour les outils réellement déclarés. Et quand la calculatrice échouait, son message d'erreur ne disait pas ce qu'elle accepte, si bien que le modèle abandonnait. Le message contient maintenant un exemple d'expression valide.

## Utilisation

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

`run` affiche dans le terminal une trace comme `[1] read_file(path="pedidos.csv") -> id,cliente,valor,status...`, le meilleur moyen de comprendre ce que fait le modèle. `chat` maintient une conversation avec mémoire. `bench` exécute les six objectifs et affiche un tableau. Les options utiles sont `-plan`, `-max-steps`, `-workspace` pour le dossier isolé et `-allow` pour les domaines que `http_get` peut joindre.

Ajouter un outil revient à implémenter une petite interface dans `agent/tools.go` :

```go
type Tool interface {
    Def() llm.Tool                                          // nom, description et JSON Schema
    Run(ctx context.Context, args map[string]any) (string, error)
}
```

puis à l'enregistrer dans `DefaultTools`. La description est ce que le modèle lit pour décider quand utiliser l'outil ; écrivez-la comme vous l'expliqueriez à un collègue, en précisant quand il faut s'en servir.

## Fonctionnement

`agent/agent.go` contient la boucle. À chaque tour, il envoie au modèle la conversation et les définitions des outils. Si le modèle demande des outils, l'agent les exécute, ajoute les résultats à la conversation et repart pour un tour ; s'il répond par du texte, c'est la réponse finale. Les erreurs d'outils ne sont pas des exceptions : elles reviennent au modèle comme observations commençant par `ERRO:`, pour qu'il puisse corriger ses arguments. La boucle s'arrête après un nombre fixe d'étapes pour éviter les coûts incontrôlés. `agent/tools.go` contient les outils, y compris la vérification qui rejette `../` et les chemins absolus, et `agent/bench.go` contient le benchmark.

## Améliorer le système

Le modèle compte ici plus que partout ailleurs dans ce dépôt, car les agents cumulent toutes les difficultés : comprendre l'objectif, choisir les outils, lire les résultats et planifier. Utilisez le meilleur modèle que votre budget permet pour le raisonnement et, si besoin, un modèle moins cher pour les étapes simples.

Après le modèle, les leviers suivants sont les descriptions et les messages d'erreur, puisque le modèle les lit et qu'ils font de fait partie du prompt. Quelques outils clairs fonctionnent mieux que beaucoup d'outils semblables. Les outils de haut niveau sont plus fiables que ceux de bas niveau : un `sum_orders(status)` règle en une étape ce que `read_file` et `calculator` font en deux. Le mode de planification est un début ; une étape de réflexion finale, où le modèle vérifie sa réponse par rapport à l'objectif, en est le prolongement naturel. Pour les longues conversations, résumez les anciens tours ou stockez les faits dans une base vectorielle comme celle du projet 07. Et enrichissez le benchmark avec de vrais objectifs tirés de votre travail, en le relançant après chaque changement de modèle ou de prompt.

## En entreprise

Les bons premiers candidats sont des tâches répétitives aux critères de réussite clairs : vérifier les commandes en retard et ouvrir des tickets auprès du transporteur, support technique de premier niveau qui consulte l'état des services et la base de connaissances, réponses aux questions sur les données transformées en requêtes approuvées, rapprochement d'enregistrements entre systèmes, tri des alertes et incidents.

Ici, les règles de sécurité ne sont pas optionnelles. Donnez à chaque outil le moindre privilège nécessaire, en commençant par la lecture seule. Exigez l'approbation d'une personne pour tout ce qui est irréversible, comme les paiements, les suppressions ou les e-mails aux clients. Utilisez des dossiers isolés et des listes autorisées pour les fichiers, les domaines et les commandes. Fixez des limites d'étapes, de temps et de coût par tâche. Conservez la trace complète de chaque exécution : qui a demandé, ce que l'agent a fait et avec quelles données. Et placez des guardrails (projet 08) en entrée et en sortie, en gardant à l'esprit que le texte lu par les outils, comme un e-mail ou une page web, peut lui aussi contenir du prompt injection.

Une architecture typique comprend un orchestrateur qui exécute la boucle, des outils exposés par function calling (projet 06) ou par des serveurs MCP (projet 05), une couche de règles pour les approbations et les limites, et des journaux qui alimentent l'observabilité et l'évaluation. Les chiffres à suivre sont le taux de réussite par type de tâche, le nombre moyen d'étapes, le coût par tâche, la fréquence d'intervention humaine et les incidents de sécurité, qui doivent rester à zéro. Commencez par un petit flux peu risqué, des outils en lecture seule, un benchmark d'au moins vingt objectifs réels et une revue hebdomadaire des traces pendant le pilote.

## Prérequis et exécution

Go 1.22 ou plus récent, sans dépendance externe. Pour de vraies exécutions, Ollama avec `qwen2.5:1.5b` (ou un modèle plus grand comme `qwen2.5:7b`) ou une clé d'API Anthropic, OpenAI ou Google. Dans ce dossier, `go test ./...` lance les tests et `go run ./cmd/agent` affiche les commandes.

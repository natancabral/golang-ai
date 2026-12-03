# 07, Embeddings et bases vectorielles

[English](README.md) | [Português](README.pt-BR.md) | [Español](README.es.md) | Français

Un modèle d'embeddings transforme un texte en une liste de nombres, un vecteur, organisée de sorte que les textes de sens proche se retrouvent proches les uns des autres. « Écouteurs sans fil » et « casque bluetooth » n'ont presque aucun mot en commun, et pourtant leurs vecteurs pointent quasiment dans la même direction. C'est ce qui permet de chercher par le sens plutôt que par les mots exacts, et c'est le moteur du RAG, de la recherche sémantique, des recommandations et de la détection de doublons.

Une fois les vecteurs obtenus, il faut trouver rapidement les plus proches. Comparer la requête à tous les vecteurs stockés fonctionne pour quelques milliers d'éléments, mais devient lent avec des millions. Les bases vectorielles règlent ce problème avec des index approximatifs, dont le plus répandu est HNSW, un graphe en couches. Les couches supérieures ont peu de nœuds et des liens longs, utiles pour traverser l'espace rapidement ; la couche inférieure contient tous les nœuds avec des liens courts, utiles pour la précision. La recherche commence en haut, avance de façon gloutonne vers la requête et se termine par une recherche locale soignée en bas.

Ce projet propose trois implémentations derrière la même interface : une recherche exacte qui compare tout, un index HNSW écrit de zéro et un client pour un vrai serveur Qdrant. Il gère les filtres sur les métadonnées et l'enregistrement sur disque, et fournit une démonstration de recherche sémantique sur un petit catalogue de produits ainsi qu'un benchmark qui mesure combien de vrais voisins chaque index retrouve (le rappel) et combien de temps prend chaque recherche.

## Ce qui s'est passé à l'exécution

Avec le modèle d'embeddings local (`embeddinggemma-2:270m`), « fone de ouvido sem fio » et « headphone bluetooth » ont obtenu une similarité de 0,93, tout comme « cafeteira elétrica » et « máquina de café », tandis qu'écouteurs et cafetières restaient autour de 0,80. Chercher dans le catalogue « de quoi écouter de la musique en courant » a renvoyé en premier les écouteurs de sport résistants à la transpiration, alors que les deux textes ne partagent aucun mot significatif. Une recherche « plus de sécurité à la maison » limitée à la catégorie maison a renvoyé d'abord la caméra de sécurité, puis le robot aspirateur et la serrure numérique.

Sur 20 000 vecteurs aléatoires de 128 dimensions, la recherche exacte a pris entre 1 et 1,8 milliseconde par requête. HNSW avec `efSearch` à 64 a retrouvé exactement les cinq mêmes plus proches voisins pour chaque requête en environ 0,15 milliseconde, soit sept à dix fois plus vite. Avec `efSearch` à 16, il a été encore plus rapide et en a retrouvé 95,5 %. Le prix à payer est le temps de construction (cinq à huit secondes) et la mémoire supplémentaire occupée par le graphe.

La première version de l'index n'atteignait que 86 % de rappel sur des données regroupées, car chaque nouveau nœud se reliait simplement à ses plus proches voisins et les groupes denses finissaient isolés les uns des autres. Passer à l'heuristique de sélection des voisins de l'article original sur HNSW a réglé le problème : un candidat n'est relié que s'il est plus proche du nouveau nœud que de n'importe quel voisin déjà choisi, ce qui répartit les liens dans différentes directions. Avec ce changement, le rappel est monté à 100 %.

## Utilisation

```bash
cd 07-embeddings-vectordb
go test ./...
go test -bench . -run '^$' ./vector

go run ./cmd/vectordb similarity -embed ollama "fone sem fio" "headphone bluetooth" "cafeteira" "máquina de café"
go run ./cmd/vectordb search -embed ollama "algo para ouvir música enquanto corro"
go run ./cmd/vectordb search -embed ollama -backend hnsw -k 3 "presente para gamer"
go run ./cmd/vectordb search -embed ollama -category casa "quero mais segurança"
go run ./cmd/vectordb bench -n 100000 -dim 256 -efs 16,64,256 -m 32
```

`similarity` affiche une matrice de similarité entre les textes fournis, le moyen le plus rapide de se faire une intuition sur un modèle d'embeddings. `search` calcule une fois les embeddings du catalogue, les met en cache et y cherche avec le backend choisi et un filtre de catégorie optionnel. `bench` génère des vecteurs aléatoires regroupés et compare la recherche exacte à HNSW pour plusieurs valeurs d'`efSearch`.

Pour utiliser Qdrant à la place de l'index en mémoire, lancez un serveur avec Docker et passez `-backend qdrant` :

```bash
docker run -d -p 6333:6333 qdrant/qdrant
go run ./cmd/vectordb search -backend qdrant -embed ollama "presente para gamer"
QDRANT_URL=http://localhost:6333 go test -run Qdrant -v ./vector
```

Vous pouvez changer de modèle d'embeddings avec `-embed mock`, `ollama`, `openai` ou `gemini`. Le mock se contente de hacher les mots et ignore donc que deux mots différents peuvent avoir le même sens ; le comparer à un vrai modèle rend la valeur des embeddings très concrète.

## Fonctionnement

`vector/store.go` définit l'interface `Store` (insertion ou mise à jour, recherche avec filtre, comptage) et la recherche exacte, qui ne garde que les k meilleurs résultats pendant le parcours au lieu de tout trier. `vector/hnsw.go` est le graphe HNSW. Ses trois paramètres sont `M`, le nombre de liens par nœud (plus de liens, meilleur rappel, plus de mémoire) ; `efConstruction`, l'effort de recherche pendant la construction ; et `efSearch`, l'effort de recherche au moment de répondre, le bouton qui échange vitesse contre qualité. Les filtres sont appliqués après une recherche élargie et, quand trop peu de résultats survivent au filtre, le code bascule vers une recherche exacte sur les éléments filtrés. `vector/qdrant.go` implémente la même interface au-dessus de l'API REST de Qdrant, avec la distance cosinus et les métadonnées stockées comme payload. Tous les vecteurs sont normalisés, la similarité cosinus se réduit donc à un produit scalaire.

## Améliorer le système

Le choix du modèle d'embeddings compte plus que tout le reste. Testez-en deux ou trois sur vos propres données et, pour le français, le portugais ou toute autre langue que l'anglais, vérifiez qu'ils sont multilingues. Utilisez toujours le même modèle pour indexer et pour interroger ; les mélanger rend les distances dénuées de sens, et c'est pourquoi ce projet met en cache le catalogue séparément pour chaque modèle. Ajustez `efSearch` jusqu'à obtenir un rappel suffisant, en mesurant avec des données proches des vôtres. La recherche hybride, qui combine vecteurs et score par mots-clés, aide pour les codes, les noms et les sigles.

Plusieurs améliorations sont laissées en exercice. La quantification stocke chaque nombre sur un octet au lieu de quatre et divise la mémoire par environ quatre. Le graphe HNSW est reconstruit au démarrage à partir des éléments enregistrés ; enregistrer le graphe lui-même rendrait le démarrage instantané. Et l'index ne permet pas de supprimer ni de remplacer un vecteur, ce que Qdrant permet.

## En entreprise

Les usages les plus courants sont la recherche sémantique sur une boutique en ligne ou un intranet, l'étape de récupération d'un système RAG (projet 01), les recommandations de « produits similaires », la recherche de tickets ou de fiches clients en double en repérant les paires au-dessus d'un seuil de similarité, la classification bon marché avec un classifieur sur des embeddings (projet 02) et la détection d'anomalies, en signalant les éléments éloignés de tous les groupes.

Le choix de la base dépend surtout du volume et de ce que vous exploitez déjà. Si vous utilisez déjà PostgreSQL et prévoyez jusqu'à quelques millions de vecteurs, pgvector garde tout au même endroit, avec transactions et SQL. Pour des dizaines de millions de vecteurs, des filtres riches et une montée en charge horizontale, des moteurs dédiés comme Qdrant, Weaviate ou Milvus conviennent mieux. Les services gérés comme Pinecone suppriment le travail d'exploitation. Un index en mémoire comme celui de ce projet suffit pour des prototypes, quelques milliers d'éléments ou des appareils en périphérie.

Quelques réalités d'exploitation méritent d'être anticipées. Générer des embeddings coûte de l'argent par token, ou du temps CPU et GPU en local ; ne retraitez donc que ce qui a changé. La mémoire vaut à peu près le nombre de vecteurs multiplié par les dimensions et par quatre octets, plus le graphe : un million de vecteurs de 768 dimensions occupe environ 3 Go. Changer de modèle d'embeddings oblige à tout réindexer ; versionnez donc vos index. Et stockez dès le départ les métadonnées de droits pour pouvoir filtrer les recherches par client ou par utilisateur.

## Prérequis et exécution

Go 1.22 ou plus récent, sans dépendance externe. Le benchmark et les tests ne demandent rien d'autre. La recherche sémantique nécessite un modèle d'embeddings : Ollama avec `embeddinggemma-2:270m`, ou une clé OpenAI ou Gemini ; le mock fonctionne hors ligne mais ne comprend pas les synonymes. Qdrant est optionnel et nécessite Docker. Dans ce dossier, `go test ./...` lance les tests et `go run ./cmd/vectordb` affiche les commandes.

# 01, RAG (génération augmentée par récupération)

[English](README.md) | [Português](README.pt-BR.md) | [Español](README.es.md) | Français

Un modèle de langage ne sait que ce qui figurait dans ses données d'entraînement. Interrogez-le sur la politique de remboursement de votre entreprise et il ne dira pas « je ne sais pas » ; il produira quelque chose qui semble juste. Le RAG est la solution fiable la plus simple : avant de répondre, le système cherche dans vos propres documents, choisit les passages utiles et les place dans le prompt, avec la consigne de ne répondre qu'à partir de ce contenu et d'en citer la source.

Ce projet fait exactement cela avec les politiques d'une boutique d'électronique fictive appelée NovaTech. Les documents de `data/docs` décrivent les remboursements, la livraison, la garantie, les horaires du service client et un programme de fidélité, avec des chiffres précis qu'aucun modèle ne peut connaître à l'avance. On voit ainsi facilement quand le modèle lit et quand il devine.

## Ce qui s'est passé à l'exécution

Avec un petit modèle local (`qwen2.5:1.5b`) et des embeddings locaux (`embeddinggemma-2:270m`), nous avons posé dix questions dont la réponse est connue, d'abord sans RAG puis avec. Sans RAG, le modèle en a réussi 2. Il a affirmé que la garantie étendue coûte 199,90 R$ (elle coûte 9 % du prix du produit), que la livraison gratuite vers le Nordeste commence à 100 R$ (c'est 499 R$) et que la garantie couvre les chutes (ce n'est pas le cas). Avec RAG, il a tout réussi, et la recherche a trouvé le bon document parmi les trois premiers résultats à chaque fois.

## Utilisation

```bash
cd 01-rag
go test ./...                                         # hors ligne, aucun modèle requis

go run ./cmd/rag ingest -embed ollama                 # découpe les documents et calcule les embeddings
go run ./cmd/rag search -embed ollama "frete grátis nordeste"
go run ./cmd/rag ask -provider ollama -embed ollama -show-context "Quanto custa a garantia NovaCare?"
go run ./cmd/rag ask -provider ollama -embed ollama -no-rag "Quanto custa a garantia NovaCare?"
go run ./cmd/rag eval -provider ollama -embed ollama  # dix questions, avec et sans RAG
```

`search` montre ce que trouve la recherche sans appeler de modèle ; c'est la première chose à vérifier quand une réponse est fausse. `ask -no-rag` pose la même question sans contexte, pour voir le modèle inventer. `eval` exécute toutes les questions des deux façons et affiche un tableau.

Les mêmes commandes fonctionnent avec des modèles hébergés, par exemple `-provider anthropic -embed ollama` ou `-provider openai -embed openai`. On peut aussi changer le découpage des documents avec `-chunk` et `-overlap`, le nombre de passages mis dans le prompt avec `-k`, et mélanger recherche par mots-clés et recherche vectorielle avec `-hybrid 0.3`.

Pour utiliser vos propres documents, placez des fichiers `.md` ou `.txt` dans un dossier et passez `-docs votre-dossier -index votre-dossier/index.json` à chaque commande. Les PDF et fichiers Word doivent d'abord être convertis en texte, avec des outils comme `pdftotext` ou `pandoc`. Écrivez quelques questions avec les réponses attendues au même format que `data/eval.jsonl` et lancez `eval -eval-file` pour disposer d'un chiffre à améliorer.

## Fonctionnement

L'indexation se fait une seule fois. Chaque document est découpé en morceaux de phrases entières, d'environ soixante mots, et les dernières phrases d'un morceau sont répétées au début du suivant pour qu'une information située à la frontière ne soit jamais coupée en deux. Chaque morceau devient un vecteur enregistré dans `data/index.json`. La première version du projet découpait le texte au nombre de mots, et le modèle recevait parfois « ...jusqu'à 21 » dans un morceau et « jours » dans le suivant ; le découpage par phrases a réglé le problème.

Au moment de la question, celle-ci est aussi transformée en vecteur, les morceaux les plus proches par similarité cosinus sont retenus et le prompt est construit avec les règles, puis un bloc CONTEXTE où chaque morceau porte une étiquette comme `[garantia.md#0]`, puis la question. Les règles demandent au modèle de n'utiliser que le contexte, de citer l'étiquette du passage utilisé et de dire qu'il ne sait pas quand la réponse n'y est pas. C'est cette dernière consigne qui transforme les hallucinations en « je ne sais pas » honnêtes.

Le code se trouve dans `rag/rag.go` (découpage, indexation, recherche et prompt), `rag/eval.go` (l'évaluation) et `cmd/rag/main.go` (la ligne de commande). Les fournisseurs de modèles et d'embeddings viennent de `internal/llm`.

## Améliorer le système

Mesurez toujours avant et après une modification ; la commande `eval` est là pour ça. Si le bon document n'apparaît pas dans les résultats, le problème vient de la récupération, et les leviers habituels sont un meilleur modèle d'embeddings, un `-k` plus grand ou la recherche hybride. La recherche hybride aide beaucoup pour les codes, les noms de produits et les sigles, que les embeddings gèrent mal. Si le bon passage est récupéré mais que la réponse reste fausse, le problème vient du modèle ou du prompt, et un modèle plus grand ou des consignes plus strictes suffisent souvent.

Quelques améliorations ne sont pas implémentées ici et constituent de bonnes étapes suivantes. Le re-ranking récupère vingt passages et demande à un modèle de choisir les trois meilleurs. La reformulation transforme un « et pour le Nordeste ? » en question complète avant la recherche, ce qui devient important dès qu'il y a un historique de conversation. Les filtres sur les métadonnées limitent la recherche par produit, par date ou selon les droits de l'utilisateur. Une vraie base vectorielle, comme celle du projet 07, devient nécessaire au-delà de quelques dizaines de milliers de morceaux. Enfin, l'évaluation ne vérifie ici que des mots-clés ; elle a donc accepté « Non, la garantie couvre les chutes » simplement parce que la phrase contient « non ». Un second modèle servant de juge, qui vérifie que chaque réponse est appuyée par le passage cité, donne un chiffre bien plus honnête.

## En entreprise

Le RAG est souvent le premier projet d'IA en entreprise parce que la valeur est immédiate et le risque faible. Les assistants du service client répondent à partir de la FAQ et des politiques officielles. Les assistants internes répondent aux questions RH et informatiques à partir du guide des collaborateurs. Les équipes commerciales consultent fiches techniques et grilles tarifaires. Le juridique et la conformité cherchent dans les contrats et les règlements et obtiennent la clause exacte. Les équipes techniques interrogent les runbooks et les documents d'architecture.

En production, la chaîne ressemble généralement à ceci : une tâche planifiée récupère les documents là où ils se trouvent (Drive, Confluence, SharePoint, une base de données), extrait le texte, le découpe, calcule les embeddings et les stocke dans une base vectorielle avec des métadonnées comme la source, la date et les personnes autorisées à les lire. Le service de chat applique les guardrails d'entrée, reformule la question si besoin, cherche avec un filtre de droits, réordonne, appelle le modèle, contrôle la sortie et renvoie la réponse avec des liens vers les sources. Chaque question, les passages utilisés, la réponse et l'avis de l'utilisateur sont journalisés.

Certains problèmes reviennent dans presque tous les déploiements réels. Les droits d'accès doivent être appliqués dans la recherche elle-même, sinon l'assistant citera sans hésiter un document que l'utilisateur n'a pas le droit d'ouvrir. D'anciennes versions d'une politique oubliées dans l'index produisent des réponses contradictoires ; les documents ont donc besoin d'une date d'application et les anciennes versions doivent être retirées. Les données personnelles ne devraient pas être indexées sans raison ni base légale. Les tokens de contexte dominent le coût, si bien que la taille des morceaux et `k` pèsent directement sur la facture. Et le RAG ne répond que ce qui est écrit ; si la politique est ambiguë, la réponse le sera aussi.

Une façon réaliste de commencer consiste à choisir un cas d'usage dont les documents sont déjà organisés, à réunir trente à cinquante vraies questions avec leurs bonnes réponses, à lancer ce projet avec deux ou trois modèles, à ajuster découpage et recherche jusqu'à dépasser 90 % de récupération, puis à mener un pilote interne avec retours et journaux avant de penser au passage à l'échelle.

## Prérequis et exécution

Go 1.22 ou plus récent est le seul prérequis pour compiler et lancer les tests ; le module n'a aucune dépendance externe. Pour de vraies réponses, il faut Ollama avec `qwen2.5:1.5b` et `embeddinggemma-2:270m` téléchargés (environ 1,3 Go de disque, 8 Go de RAM conseillés) ou une clé d'API Anthropic, OpenAI ou Google. Dans ce dossier, `go test ./...` lance les tests et `go run ./cmd/rag` affiche les commandes disponibles.

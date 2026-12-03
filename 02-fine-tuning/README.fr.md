# 02, Fine-tuning

[English](README.md) | [Português](README.pt-BR.md) | [Español](README.es.md) | Français

Le fine-tuning consiste à enseigner un comportement à un modèle en lui montrant des exemples. On rassemble des paires « entrée » et « sortie idéale », et l'entraînement ajuste le modèle pour qu'il reproduise ce schéma : une façon de classer, un format de réponse, un ton. La règle à retenir est que le fine-tuning enseigne la forme et que le RAG enseigne les faits. Si vous voulez que le modèle connaisse votre politique de remboursement, utilisez le RAG. Si vous voulez qu'il réponde toujours en JSON, avec le ton de votre marque, en triant les tickets comme le fait votre équipe support, c'est un travail pour le fine-tuning.

Ce projet parcourt tout le cycle avec 48 tickets de support de la boutique fictive NovaTech, étiquetés en quatre catégories : facturation (`cobranca`), livraison (`entrega`), technique (`tecnico`) et annulation (`cancelamento`). Il valide le jeu de données, l'exporte aux formats d'OpenAI, de Gemini et d'Ollama, peut soumettre un vrai entraînement à OpenAI et entraîne aussi localement, en Go pur, un petit classifieur pour comparer toutes les options sur le même jeu de test sans rien dépenser.

## Ce qui s'est passé à l'exécution

Les données ont été réparties en 32 tickets d'entraînement et 16 de test, en conservant la même proportion de chaque catégorie. Interroger le modèle local (`qwen2.5:1.5b`) avec la seule liste des catégories a donné 81 % de bonnes réponses. Ajouter huit exemples dans le prompt a fait monter le score à 94 %. Un modèle Ollama personnalisé contenant les mêmes exemples a aussi atteint 94 %. Le classifieur entraîné localement sur des embeddings a atteint 87,5 %, s'est entraîné en moins d'une seconde et a classé tout le jeu de test en une seconde au lieu de quatre.

Avec seulement 32 exemples, en placer quelques-uns dans le prompt suffit déjà, ce qui est une conclusion fréquente et utile : essayez d'abord l'option bon marché. Le classifieur entraîné devient intéressant quand le volume augmente, car une fois entraîné il ne coûte presque rien par appel et s'améliore à mesure que l'on ajoute des données.

## Utilisation

```bash
cd 02-fine-tuning
go test ./...

go run ./cmd/finetune validate                            # textes vides, doublons, étiquettes, équilibre
go run ./cmd/finetune train -embed ollama                 # entraîne le classifieur local et affiche la matrice de confusion
go run ./cmd/finetune predict -embed ollama "meu boleto não abre"
go run ./cmd/finetune ollama-create -name novatech-suporte
go run ./cmd/finetune compare -provider ollama -embed ollama -custom novatech-suporte
```

Pour préparer un vrai fine-tuning, exportez le jeu d'entraînement au format de votre fournisseur :

```bash
go run ./cmd/finetune export -format openai -out data/out/openai.jsonl
go run ./cmd/finetune export -format gemini -out data/out/gemini.jsonl
go run ./cmd/finetune export -format ollama -out data/out/Modelfile
```

Et pour entraîner réellement chez OpenAI (c'est payant) :

```bash
export OPENAI_API_KEY=...
go run ./cmd/finetune submit-openai -base-model gpt-4o-mini-2024-07-18
go run ./cmd/finetune status-openai -job ftjob-XXXX
go run ./cmd/finetune compare -provider openai -model ft:gpt-4o-mini-2024-07-18:votre-org::XXXX -embed openai
```

Pour utiliser vos propres données, remplacez `data/tickets.jsonl` par des lignes comme `{"text": "...", "label": "..."}` et adaptez la liste des étiquettes, leurs descriptions et les réponses de marque dans `finetune/dataset.go`. Lancez `validate` avant toute chose. Options utiles : `-epochs`, `-lr`, `-test` (la part réservée au test), `-seed` et `-shots`.

## Fonctionnement

`finetune/dataset.go` charge et valide les données et effectue la répartition stratifiée. `finetune/export.go` écrit les formats des fournisseurs ; la sortie que le modèle apprend à produire est un objet JSON contenant la catégorie et une courte réponse dans le ton de la marque, si bien que le même jeu enseigne à la fois la classification et le style. `finetune/classifier.go` est une régression logistique multinomiale entraînée par descente de gradient avec régularisation L2. `finetune/llmclassify.go` demande la catégorie au modèle, interprète la réponse et construit la matrice de confusion, et `finetune/remote.go` dialogue avec l'API de fine-tuning d'OpenAI et avec Ollama.

Le classifieur local est la forme de fine-tuning la moins chère qui soit, souvent appelée linear probing. Le modèle d'embeddings reste figé, puisqu'il comprend déjà le texte, et seule une dernière couche qui relie le vecteur à la catégorie est entraînée. Cela tourne sur n'importe quel processeur.

Un point mérite d'être clair : `ollama-create` ne modifie aucun poids. Il crée un modèle qui embarque le prompt système et les exemples. C'est utile pour standardiser le comportement en local et comme point de comparaison, mais ce n'est pas un vrai fine-tuning.

## Améliorer le système

Les plus grands progrès viennent des données. Cinquante à cent exemples réels par catégorie changent davantage le résultat que n'importe quel paramètre, et des exemples tirés de vrais tickets valent mieux que des exemples inventés. Lisez la matrice de confusion : elle montre précisément quelles catégories se mélangent, et la cause est souvent un étiquetage ambigu, comme « je veux être remboursé », qui se situe entre facturation et annulation. Rédigez un guide d'étiquetage avec exemples et contre-exemples pour ces cas limites.

De meilleurs embeddings (`-embed openai` ou `-embed gemini`) aident généralement le classifieur. Utilisez la confiance renvoyée par `predict` et transmettez à un humain tout ce qui passe sous environ 60 %. Lancez l'entraînement avec différentes valeurs de `-seed` pour voir à quel point la précision varie ; avec peu de données, la variation est plus forte qu'on ne le pense.

Un vrai fine-tuning vaut la peine quand les exemples dans le prompt ne suffisent plus, quand le prompt est devenu long et coûteux, quand le format de sortie doit être très strict ou quand vous voulez qu'un modèle plus petit et moins cher se comporte comme un grand. Pour les modèles ouverts, le JSONL exporté peut servir à des outils LoRA comme Unsloth ou Axolotl, et le résultat peut être rechargé dans Ollama.

## En entreprise

Les usages typiques sont le tri des tickets et des e-mails, les signalements de modération et de conformité, l'extraction de champs de factures et de contrats vers un JSON fixe et l'uniformisation du ton des réponses aux clients. Pour la connaissance de l'entreprise, utilisez plutôt le RAG ; un modèle ajusté ne mémorise pas les faits de manière fiable et devient obsolète dès qu'une politique change.

Une démarche raisonnable commence par des étiquettes claires et un guide d'étiquetage, puis des données réelles débarrassées des informations personnelles (le projet 08 masque CPF, e-mails et cartes), puis un jeu de test qui n'entre jamais dans l'entraînement. Mesurez d'abord la base sans exemple et avec quelques exemples, car elle suffit souvent. Entraînez, comparez sur le même jeu de test et ne promouvez le nouveau modèle que s'il gagne nettement. En production, contrôlez des échantillons de prédictions, surveillez les nouveaux types de tickets jamais vus et réentraînez régulièrement.

L'entraînement lui-même est bon marché ; le coût réside dans la préparation des données. Un modèle ajusté reste lié à son modèle de base : changer de fournisseur implique de réentraîner. Un score parfait à l'entraînement avec de mauvais résultats au test signale un surapprentissage, généralement dû à des données trop rares ou trop répétitives. Enfin, les données clients utilisées pour l'entraînement exigent une base légale au regard du RGPD ou de la LGPD, une raison de plus pour anonymiser d'abord.

## Prérequis et exécution

Go 1.22 ou plus récent, sans dépendance externe. Le classifieur local a besoin d'un modèle d'embeddings (Ollama avec `embeddinggemma-2:270m`, ou une clé OpenAI ou Gemini) ; l'embedder factice fonctionne aussi pour expérimenter. Les comparaisons avec un modèle de langage nécessitent Ollama avec `qwen2.5:1.5b` ou une clé d'API. Soumettre un vrai entraînement exige une clé OpenAI et a un coût. Dans ce dossier, `go test ./...` lance les tests et `go run ./cmd/finetune` affiche les commandes.

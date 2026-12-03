# 03, Prompt engineering

[English](README.md) | [Português](README.pt-BR.md) | [Español](README.es.md) | Français

Le prompt engineering consiste à écrire des instructions qui tirent de meilleures réponses du même modèle, sans rien entraîner. C'est le levier le moins coûteux dont on dispose et généralement le premier à actionner. Il est aussi facile de mal le faire au feeling, c'est pourquoi ce projet traite les prompts comme du code : chaque technique est un gabarit, et chacune est mesurée sur des tâches dont la réponse est connue.

Il y a six techniques. Le zero-shot ne donne que la consigne. Le few-shot ajoute des exemples résolus. La technique du rôle place un expert dans le prompt système. Le chain-of-thought demande au modèle de raisonner étape par étape et d'écrire la réponse finale sur une dernière ligne séparée. La sortie structurée demande un JSON avec un champ de raisonnement et un champ de réponse. La self-consistency lance le chain-of-thought cinq fois avec un peu d'aléatoire et procède à un vote. Les seize tâches de `data/tasks.jsonl` sont huit problèmes de mathématiques en plusieurs étapes avec de petits pièges et huit classifications de sentiment, dont certaines ironiques.

## Ce qui s'est passé à l'exécution

Avec le petit modèle local (`qwen2.5:1.5b`), le zero-shot, le few-shot et le rôle ont résolu 0 problème de mathématiques sur 8. Le chain-of-thought en a résolu 5 sur 8, tout comme la self-consistency. Le JSON structuré en a résolu 4, en bonne partie parce que son champ de raisonnement joue le rôle d'un chain-of-thought déguisé. Pour le sentiment, les techniques simples étaient déjà à 7 sur 8 et les techniques élaborées n'ont pas aidé.

Les leçons sont classiques. Les problèmes en plusieurs étapes demandent de la place pour réfléchir, et demander le raisonnement donne cette place au modèle. Des exemples de few-shot qui ne montrent que la réponse n'enseignent pas le chemin pour y arriver. La self-consistency a consommé environ cinq fois plus de tokens que le chain-of-thought simple et a pris trois minutes au lieu de quarante secondes, sans faire mieux sur ce modèle ; les techniques coûteuses doivent prouver leur valeur. Et pour les tâches simples, un raisonnement supplémentaire ne fait qu'ajouter du coût.

## Utilisation

```bash
cd 03-prompt-engineering
go test ./...

go run ./cmd/prompteng list                                          # techniques disponibles
go run ./cmd/prompteng show -technique chain-of-thought -kind math   # affiche le prompt exact
go run ./cmd/prompteng run -provider ollama -technique few-shot -kind sentiment "Chegou rápido, mas quebrado."
go run ./cmd/prompteng compare -provider ollama -v                   # tableau complet et chaque réponse
go run ./cmd/prompteng compare -provider anthropic -kind math
go run ./cmd/prompteng compare -provider ollama -technique self-consistency
```

`show` est le meilleur point de départ, car il affiche exactement ce que chaque technique envoie au modèle. `compare` produit un tableau avec le score par type de tâche, le nombre moyen de tokens et le temps total, pour peser qualité et coût ensemble.

Pour ajouter vos tâches, ajoutez des lignes à `data/tasks.jsonl` avec `kind`, `input` et `answer`. Pour un nouveau type de tâche, comme extraire des champs d'un e-mail, ajoutez sa consigne et ses exemples dans `prompt/prompt.go` et apprenez à la fonction `Parse` à lire la réponse.

## Fonctionnement

Chaque technique est une paire de gabarits `text/template` de Go (système et utilisateur) avec quelques réglages : demande de JSON, température et nombre d'échantillons. L'évaluateur construit le prompt, appelle le modèle, extrait la réponse finale et la compare à celle attendue, avec une petite tolérance pour les nombres écrits « 39,80 » ou « 39.8 ».

Extraire la réponse représente la moitié du travail. Demander au modèle de terminer par une ligne comme `Resposta: 85` rend le chain-of-thought à la fois mesurable et exploitable par un programme qui n'a besoin que du nombre. Le parseur cherche d'abord cette ligne, puis un champ `answer` en JSON, et à défaut le dernier nombre du texte.

## Améliorer le système

Soyez précis sur le destinataire de la réponse, son format, sa longueur, sa langue et ce qu'il faut faire quand l'information manque. Séparez instructions et données par des délimiteurs clairs, ce qui aide aussi contre le prompt injection. Donnez des exemples qui montrent le raisonnement, pas seulement le résultat. Demandez une sortie structurée chaque fois qu'un autre programme lira la réponse. Demandez un raisonnement pour les tâches en plusieurs étapes et omettez-le pour les tâches triviales. Utilisez une température nulle pour les tâches qui n'ont qu'une bonne réponse. Versionnez les prompts et relancez `compare` après chaque modification, car les prompts régressent d'une manière difficile à voir à la lecture. Et testez avec plusieurs modèles, ce qui marche sur un grand modèle pouvant échouer sur un petit.

Quelques expériences à mener ici : créer une technique qui combine few-shot et chain-of-thought, avec des exemples incluant le raisonnement, et voir si elle bat le chain-of-thought seul ; lancer `compare` avec deux ou trois fournisseurs et construire un tableau précision contre coût ; passer le nombre d'échantillons de la self-consistency à trois puis à neuf.

## En entreprise

C'est dans les prompts que se fait l'essentiel du travail quotidien sur la qualité des produits d'IA. Ils déterminent le ton et la structure des réponses du service client, l'extraction de données d'e-mails et de documents vers du JSON, la classification et le tri avant même d'envisager un fine-tuning, ainsi que les rapports et résumés qui doivent suivre une mise en forme fixe.

Les équipes qui font cela bien tiennent une bibliothèque de prompts versionnée, avec un responsable et un historique des modifications, un jeu d'évaluation de trente à cent cas réels pour chaque prompt important (`tasks.jsonl` en est un petit modèle), lancent cette évaluation automatiquement avant de publier un changement et mènent des tests A/B en production sur des indicateurs métier comme le taux de résolution et la satisfaction. Elles surveillent aussi le nombre de tokens par appel, car le chain-of-thought et la self-consistency multiplient la facture.

Deux mises en garde. Un prompt n'est pas une barrière de sécurité ; un utilisateur déterminé peut passer outre les instructions, et c'est l'objet du projet 08. Et les prompts très longs deviennent coûteux et fragiles ; quand un prompt atteint plusieurs pages, c'est souvent le signe que la connaissance devrait passer par le RAG ou le comportement par un fine-tuning. Les mises à jour de modèle peuvent aussi casser des prompts qui fonctionnaient, une raison de plus de garder l'évaluation en place.

## Prérequis et exécution

Go 1.22 ou plus récent, sans dépendance externe. Pour de vrais résultats, Ollama avec `qwen2.5:1.5b` ou une clé d'API Anthropic, OpenAI ou Google. Un `compare` complet sur le modèle local prend environ cinq minutes, surtout à cause de la self-consistency. Dans ce dossier, `go test ./...` lance les tests et `go run ./cmd/prompteng` affiche les commandes.

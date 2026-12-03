# 06, Function calling

[English](README.md) | [Português](README.pt-BR.md) | [Español](README.es.md) | Français

Le function calling, aussi appelé tool use, est la façon dont un modèle de langage dialogue avec votre système. Vous décrivez vos fonctions au modèle, chacune avec un nom, une description et un JSON Schema pour ses arguments. Quand une question nécessite l'une d'elles, le modèle ne répond pas en prose ; il renvoie une demande structurée comme `{"name": "get_order_status", "args": {"order_id": "NT-1002"}}`. Votre code vérifie cette demande, exécute la fonction et renvoie le résultat pour que le modèle rédige la réponse finale.

Le point essentiel est que le modèle n'exécute jamais rien. C'est votre code qui le fait, ce qui signifie que c'est lui qui décide de ce qui est permis, valide chaque argument et garde la trace de chaque appel. Le modèle ne fait que suggérer.

Ce projet construit ce cycle autour d'une petite base de commandes en mémoire pour la boutique fictive NovaTech, avec quatre fonctions : consulter une commande, annuler une commande, lister les commandes d'un client et calculer les frais de port pour un code postal et un poids. Chaque appel est validé par son JSON Schema avant de s'exécuter, les règles métier vivent dans le code (une commande déjà expédiée ne peut pas être annulée) et, quand le modèle envoie des arguments invalides, l'erreur lui est renvoyée avec une demande de correction.

## Ce qui s'est passé à l'exécution

Cinq questions posées au modèle local (`qwen2.5:1.5b`) : le statut d'une commande, un devis de livraison, une annulation avec motif, les commandes d'une cliente et une question sans rapport, sur la capitale de la France, qui ne devait déclencher aucune fonction. Au premier passage, le modèle a obtenu 4 sur 5. Pour la question sur la livraison, il a dit avoir besoin de plus de données au lieu d'appeler la fonction. La correction a tenu en une phrase dans la description de la fonction, « à utiliser dès qu'on demande combien coûte la livraison », après quoi il a obtenu 5 sur 5, y compris en convertissant « 2,5 kg » en nombre 2.5 et en choisissant la bonne valeur (« arrependimento ») dans la liste des motifs d'annulation autorisés. La description d'une fonction fait partie du prompt et mérite le même soin.

## Utilisation

```bash
cd 06-function-calling
go test ./...

go run ./cmd/funccall schemas -format openai        # les mêmes fonctions au format de chaque fournisseur
go run ./cmd/funccall schemas -format anthropic
go run ./cmd/funccall schemas -format gemini
go run ./cmd/funccall call calculate_shipping '{"cep":"123","weight_kg":50}'
go run ./cmd/funccall ask -provider ollama "Cancele o pedido NT-1003, me arrependi"
go run ./cmd/funccall ask -provider ollama "Cancele o pedido NT-1004"
go run ./cmd/funccall bench -provider ollama
```

`schemas` montre comment la même fonction est déclarée pour OpenAI, Anthropic, Gemini et Ollama, qui diffèrent par de petits détails agaçants. `call` exécute une fonction sans aucun modèle, ce qui permet de voir le validateur à l'œuvre : l'exemple ci-dessus échoue parce que le code postal est mal formé et que le poids dépasse la limite de 30 kg. `ask` affiche chaque appel du modèle et ce qu'il est devenu. Le second exemple de `ask` est refusé par une règle métier, car la commande est déjà en transit. `bench` exécute les cinq questions et affiche un tableau.

Pour ajouter votre propre fonction, enregistrez-la dans `fc/store.go` :

```go
r.Register(Function{
    Name:        "get_invoice",
    Description: "Récupère une copie du bordereau de paiement d'une commande. À utiliser quand le client demande un bordereau ou une facture.",
    Parameters: obj(map[string]any{
        "order_id": map[string]any{"type": "string", "pattern": `^NT-\d{4}$`},
    }, "order_id"),
    Handler: func(ctx context.Context, a map[string]any) (any, error) { /* appelez votre système */ },
})
```

## Fonctionnement

`fc/schema.go` est un petit validateur de JSON Schema qui couvre le type, les champs obligatoires, enum, pattern, minimum et maximum, la longueur minimale et `additionalProperties: false`. Il convertit aussi les valeurs que les modèles envoient presque correctement, comme un nombre transmis sous la forme de la chaîne « 2,5 », quand la conversion est sûre. `fc/registry.go` contient le registre, le répartiteur qui refuse les fonctions inconnues et les arguments invalides, et la boucle question, appel, validation, exécution et réponse. `fc/store.go` contient la base de commandes et les fonctions. `fc/bench.go` contient le benchmark.

La boucle d'autocorrection est simple et efficace. Si le modèle demande `get_order_status` avec `order_id: "1002"`, la validation échoue car le motif exige `NT-` suivi de quatre chiffres. Au lieu de planter, le système renvoie « order_id ne correspond pas à ^NT-\d{4}$, corrigez les paramètres et réessayez », et au tour suivant le modèle envoie `NT-1002`. Un des tests vérifie exactement ce scénario.

## Améliorer le système

Rédigez des descriptions qui disent quand utiliser chaque fonction, pas seulement ce qu'elle fait ; cela seul a fait passer le résultat de 4 à 5 sur 5. Rendez les schémas aussi stricts que possible, avec des enums, des motifs et des limites, car le modèle réussit mieux quand les options sont étroites et le validateur rattrape le reste. Quand il y a des dizaines de fonctions, sélectionnez d'abord celles qui sont pertinentes pour chaque question, par catégorie ou par similarité d'embeddings, plutôt que de toutes les envoyer à chaque fois. Rendez idempotentes les fonctions qui modifient des données, car les modèles répètent parfois un appel. La boucle accepte déjà plusieurs appels dans une même réponse, ce qui est utile pour des consultations indépendantes. Et enrichissez le benchmark avec de vraies questions, y compris les cas gênants : identifiants erronés, commandes inexistantes, demandes qui devraient être refusées.

## En entreprise

Les usages typiques sont les questions quotidiennes qui exigent une consultation ou une action dans un système : statut de commande, copie de bordereau, suivi et prise de rendez-vous pour un échange au service client ; vérification de stock et de prix ou création de devis dans l'ERP pour les ventes ; solde de congés et bulletins de paie aux RH ; état des services, réinitialisation de mot de passe avec vérification et ouverture de ticket à la DSI.

Il est utile de comprendre le lien avec les projets voisins. Le function calling est le mécanisme par lequel un modèle demande un appel. MCP (projet 05) est une manière standard de publier des outils pour que de nombreuses applications puissent les utiliser. Un agent (projet 04) est une boucle qui utilise des outils sur plusieurs étapes. En pratique, ils se combinent : un agent utilise le function calling pour appeler des outils qu'une équipe a publiés via MCP.

Côté sécurité, ne faites jamais confiance aux identifiants envoyés par le modèle. Le handler doit vérifier que l'utilisateur connecté a le droit de voir ou d'annuler cette commande précise. Les actions irréversibles exigent une confirmation explicite de l'utilisateur. Chaque appel doit être journalisé avec la fonction, les arguments, le résultat et l'utilisateur, et le nombre d'appels par conversation doit être limité. Pour commencer, listez les cinq questions les plus fréquentes qui demandent des données d'un système, créez une fonction pour chacune avec un schéma strict, ajoutez partout validation, autorisation et journalisation, puis lancez le benchmark avec de vraies questions sur deux ou trois modèles.

## Prérequis et exécution

Go 1.22 ou plus récent, sans dépendance externe. Les commandes `schemas` et `call` ne demandent rien d'autre ; `ask` et `bench` nécessitent Ollama avec `qwen2.5:1.5b` ou une clé d'API Anthropic, OpenAI ou Google. Dans ce dossier, `go test ./...` lance les tests et `go run ./cmd/funccall` affiche les commandes.

# PETCARE — Le compagnon des propriétaires

## Présentation du projet

PETCARE est une application web développée en Go, HTML et CSS. Elle permet de découvrir différentes races de chiens et de chats, de consulter leurs caractéristiques et de trouver un animal adapté à son mode de vie.

L'objectif est de proposer une plateforme intuitive et esthétique regroupant des informations utiles pour les propriétaires et les futurs adoptants.

## Fonctionnalités

### Catalogue des animaux
- Catalogue des races de chiens.
- Catalogue des races de chats.
- Affichage des informations principales de chaque race.
- Fiches détaillées pour découvrir davantage chaque animal.

### Recherche et navigation
- Recherche de races selon plusieurs caractéristiques.
- Filtres combinables pour affiner les résultats.
- Pagination des catalogues.
- Navigation entre les différentes fiches.

### Favoris
- Ajout d'une race aux favoris.
- Suppression d'une race des favoris.
- Consultation d'une page regroupant les favoris.
- Conservation des favoris dans un fichier JSON sur le serveur.

### Quiz
- Questionnaire permettant d'identifier les races pouvant correspondre au mode de vie de l'utilisateur.
- Calcul d'un score pour comparer les races.
- Présentation des résultats du questionnaire.

## Technologies utilisées

- **Go** : gestion du serveur, des requêtes HTTP et du traitement des données.
- **HTML** : structure des pages.
- **CSS** : mise en forme et identité visuelle.
- **JSON** : échange et stockage des données.
- **APIs REST** : récupération des informations sur les animaux.

Le projet ne repose pas sur JavaScript pour le traitement des données.

## APIs utilisées

PETCARE utilise trois sources de données.

### 1. The Dog API

Cette API permet de récupérer les informations relatives aux différentes races de chiens.

Endpoint utilisé :

`https://api.thedogapi.com/v1/breeds`

Une clé API est utilisée pour effectuer les requêtes.

### 2. The Cat API

Cette API permet de récupérer les informations relatives aux différentes races de chats.

Endpoint utilisé :

`https://api.thecatapi.com/v1/breeds`

Une clé API peut être utilisée pour effectuer les requêtes.

### 3. Dog API

Cette API permet de récupérer des informations complémentaires afin d'enrichir les fiches détaillées des chiens.

Endpoint utilisé :

`https://dogapi.dog/api/v2/breeds?page%5Bsize%5D=1000`

## Installation et lancement

### Prérequis

- Installer Go.
- Disposer d'une connexion Internet.
- Disposer des clés API nécessaires.

Téléchargement de Go : https://go.dev/dl/

### Configuration des clés API

Sous Windows PowerShell, configurer les variables d'environnement :

```powershell
$env:DOG_API_KEY="votre_cle_api"
$env:CAT_API_KEY="votre_cle_api"
```

Remplacer les valeurs par les clés API correspondantes.

### Lancement de l'application

1. Ouvrir un terminal dans le dossier du projet.
2. Exécuter la commande :

```bash
go run .
```

3. Ouvrir un navigateur web.
4. Accéder à l'adresse suivante :

`http://localhost:8080`

## Organisation du projet

```text
Petcare/
│
├── data/
│   └── favoris.json
│
├── handlers/
│   ├── cat_detail.go
│   ├── cat.go
│   ├── chiens.go
│   ├── detail_chien.go
│   ├── favorites_page.go
│   ├── favorites.go
│   └── quiz.go
│
├── models/
│   └── animal.go
│
├── services/
│   ├── cat_api_detail.go
│   ├── cat_api.go
│   ├── dog_api.go
│   └── dog_details_api.go
│
├── static/
│   └── style.css
│
├── templates/
│   ├── accueil.html
│   ├── chats.html
│   ├── chiens.html
│   ├── detail_chat.html
│   ├── detail.html
│   ├── favoris.html
│   └── quiz.html
│
├── go.mod
├── main.go
└── README.md
```

### Rôle des différents dossiers

- `handlers/` : contient les fonctions qui gèrent les requêtes HTTP et préparent les données destinées aux pages.
- `models/` : contient les structures utilisées pour représenter les données des animaux.
- `services/` : contient les fonctions permettant de communiquer avec les APIs.
- `templates/` : contient les pages HTML de l'application.
- `static/` : contient les fichiers CSS.
- `data/` : contient le fichier JSON utilisé pour enregistrer les favoris.

## Gestion des favoris

Les favoris sont enregistrés dans le fichier `data/favoris.json`.

Ce système permet :
- D'ajouter une race à la liste des favoris.
- De retirer une race de la liste.
- De retrouver les favoris après le redémarrage du serveur.

Les favoris sont stockés côté serveur et sont communs aux visiteurs de l'application. Aucun compte utilisateur n'est nécessaire.

## Contexte pédagogique

PETCARE a été réalisé dans le cadre du projet pédagogique **DataDex – Fetch & Show**.

Ce projet permet de mettre en pratique :
- La communication avec des APIs REST.
- La récupération et la désérialisation de données JSON.
- Le traitement de données en Go.
- La création de pages dynamiques avec les templates Go.
- La gestion des requêtes HTTP.
- Le stockage de données dans un fichier JSON.
- La séparation du code en plusieurs packages.



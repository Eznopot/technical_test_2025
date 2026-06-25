# Test Technique 
## Objectif

L'objectif de ce test technique est de faire évoluer une API minimale de gestion d'utilisateurs en y intégrant un **système d'authentification (login)** et une **gestion de groupes d'utilisateurs**, le tout connecté à une interface dynamique utilisant **HTMX**.

La base du code est déjà fournie. Vous êtes libre de la modifier en profondeur selon vos besoins (routes, contrôleurs, services, entités, bases de données) ; l'essentiel est d'obtenir un résultat fonctionnel et propre.

## Prérequis

- [Go](https://golang.org/dl/) 1.16+
- [Gin](https://gin-gonic.com/)
- [Gorm](https://gorm.io/docs/)
- [HTMX](https://htmx.org/) (intégré via CDN dans les templates fournis)
- Créer une base de données MariaDB avec le nom *backend_db* (un fichier `docker-compose.yml` est à votre disposition)

## Structure du Projet

Le projet est organisé de la manière suivante :

```
/your_project
├── config
│   ├── config.go
│   └── config.yml
├── database
│   ├── database.go
│   └── databaseMigration.go
├── docker-compose.yml
├── go.mod
├── go.sum
├── main.go
├── routes
│   └── routes.go
├── templates
│   ├── index.html       // Tableau de bord principal
│   ├── login.html       // Page de connexion (Authentification)
│   └── user_row.html    // Fragment pour une ligne utilisateur
├── src
│   ├── algo
│   │   ├── algo.go
│   │   └── algo_test.go
│   ├── entity
│   │   └── user.go
│   ├── groups
│   │   ├── controller.go
│   │   └── service.go
│   └── users
│       ├── controller.go
│       └── service.go
```

---

## Instructions & Fonctionnalités à implémenter

### 1. Authentification & Connexion (Login)
*   **Sécurisation** : L'accès à la page d'accueil `/` (dashboard) et aux fonctionnalités d'administration doit être restreint aux utilisateurs connectés.
*   **Page de Connexion** : Si un utilisateur non connecté tente d'accéder au dashboard, il doit être redirigé vers la page `/login` (qui sert le template `login.html`).
*   **Flux de Connexion HTMX** : 
    *   Le formulaire de connexion dans `login.html` doit envoyer les identifiants au backend de manière asynchrone (via HTMX).
    *   En cas de succès, l'utilisateur est redirigé (ou le contenu est interchangé via HTMX) vers le dashboard `/`.
    *   En cas d'erreur (identifiants incorrects), un message d'erreur clair doit s'afficher dynamiquement sur la page de connexion sans recharger cette dernière.
*   **Déconnexion** : Un bouton de déconnexion doit être présent sur le dashboard pour fermer la session (squelette de route `/logout`).

### 2. Gestion de Groupes d'Utilisateurs
*   **Modèle de données** : Créer une entité `Group` (ex. dans `src/entity/`) avec Gorm. Un groupe a au moins un nom.
*   **Relation** : Définir une relation (ex. Many-to-Many ou One-to-Many selon vos choix) entre les `User` et les `Group`.
*   **Interface & Package `groups`** : 
    *   Implémenter le code de création dans `src/groups/service.go` et `src/groups/controller.go`.
    *   Permettre la création dynamique de groupes depuis le dashboard (en utilisant HTMX).
    *   Afficher la liste des groupes créés.
    *   *(Optionnel)* Permettre d'associer des utilisateurs à des groupes.

### 3. Gestion des Utilisateurs (CRUD existant)
*   Finaliser ou adapter l'implémentation des routes de création, modification, suppression et récupération d'utilisateurs.
*   Assurer l'interopérabilité fluide avec les requêtes HTMX de `index.html` (recharger uniquement les fragments HTML modifiés, ex. `user_row.html` lors de l'ajout).

### 4. Défi d'Algorithmie : Le "Chemin Social" (Degrés de Séparation)
*   **Objectif** : Implémenter un algorithme de recherche de chemin (parcours de graphe) pour trouver le lien de relation le plus court reliant deux utilisateurs par le biais des groupes qu'ils partagent en commun.
    *   *Exemple* : Si `User A` est dans le `Groupe 1`, `User B` est dans le `Groupe 1` et le `Groupe 2`, et `User C` est dans le `Groupe 2` :
        *   `User A` et `User B` partagent le `Groupe 1` -> Connectés.
        *   `User B` et `User C` partagent le `Groupe 2` -> Connectés.
        *   Le chemin le plus court reliant `User A` à `User C` est : `[User A, User B, User C]`.
*   **Fonction à coder** : Compléter la fonction `FindShortestPath` dans `src/algo/algo.go` pour faire passer les tests unitaires.
*   **Lancement des tests** : Lancer la commande `go test ./src/algo/...` depuis le dossier `Test/`.
*   **Endpoint API** : Connecter cette fonction à l'endpoint `GET /user/relationship?from=<id_depart>&to=<id_arrivee>` (squelette de contrôleur fourni dans `GetRelationship` dans `src/users/controller.go`).

### 5. Sujet libre & Fonctionnalités Bonus (Fortement encouragé !)
Le test est volontairement ouvert. Toute initiative ou fonctionnalité supplémentaire sera grandement appréciée et valorisée dans l'évaluation. Quelques exemples :
*   Hachage des mots de passe en base de données (ex. bcrypt).
*   Validation avancée des formulaires (format d'email, longueur de mot de passe).
*   Gestion des rôles (ex. administrateur vs utilisateur classique).
*   Amélioration des retours d'erreurs UI via des toasts ou messages d'alerte HTMX.

---

## Code Squelette Fourni

#### src/groups/service.go
```go
package groups

func UpdateGroupService( /*arguments*/ ) error {
	// Implémentation de la mise à jour du groupe
	// Par exemple, mise à jour dans la base de données
	return nil
}

func DeleteGroupService( /*arguments*/ ) error {
	// Implémentation de la suppression du groupe
	// Par exemple, suppression dans la base de données
	return nil
}

func GetGroupService( /*arguments*/ ) (interface{}, error) {
	// Implémentation de la récupération du groupe
	// Par exemple, récupération dans la base de données
	return nil, nil
}

func CreateGroupService( /*arguments*/ ) error {
	// Implémentation de la création du groupe
	// Par exemple, création dans la base de données
	return nil
}
```

#### src/groups/controller.go
```go
package groups

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

func UpdateGroup(c *gin.Context) {
	if err := UpdateGroupService(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Group updated"})
}

func DeleteGroup(c *gin.Context) {
	if err := DeleteGroupService(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Group deleted"})
}

func GetGroup(c *gin.Context) {
	group, err := GetGroupService()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"group": group})
}

func CreateGroup(c *gin.Context) {
	if err := CreateGroupService(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Group created"})
}
```

#### routes/routes.go
```go
package routes

import (
	"api/src/users"
	"api/src/groups"
	"github.com/gin-gonic/gin"
)

func InitRoutes(router *gin.Engine) {
	// Routes principales...
	routingUser(router)
	routingGroup(router)
}

func routingUser(router *gin.Engine) {
	user := router.Group("/user")
	{
		user.POST("update/", users.UpdateUser)
		user.DELETE("delete/", users.DeleteUser)
		user.GET("get/", users.GetUser)
		user.PUT("create/", users.CreateUser)
	}
}

func routingGroup(router *gin.Engine) {
	group := router.Group("/group")
	{
		group.POST("update/", groups.UpdateGroup)
		group.DELETE("delete/", groups.DeleteGroup)
		group.GET("get/", groups.GetGroup)
		group.PUT("create/", groups.CreateGroup)
	}
}
```

---

## Livrable Attendu

1.  Le code source fonctionnel et compilable.
2.  Un petit fichier **`README.md` ou `EXPLICATIONS.md`** à la racine de votre projet expliquant :
    *   Comment lancer le projet et tester les fonctionnalités.
    *   Vos choix de conception (modèle de données pour les groupes, méthode d'authentification choisie, etc.).
    *   Les difficultés éventuelles rencontrées ou les compromis techniques que vous avez faits.

## Critères d'évaluation

1.  **Respect de l'architecture Modèle-Contrôleur-Service.**
2.  **Qualité et sécurité de l'authentification.**
3.  **Conception de la base de données (relations Gorm).**
4.  **Fluidité de l'expérience HTMX (absence de rechargement complet de page).**
5.  **Clarté, lisibilité et commentaires du code.**

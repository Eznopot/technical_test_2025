package users

import (
	"api/src/algo"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func UpdateUser(c *gin.Context) {
	if err := UpdateUserService(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "User updated"})
}

func DeleteUser(c *gin.Context) {
	if err := DeleteUserService(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "User deleted"})
}

func GetUser(c *gin.Context) {
	user, err := GetUserService()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": user})
}

func CreateUser(c *gin.Context) {
	if err := CreateUserService(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "User created"})
}

func GetRelationship(c *gin.Context) {
	fromStr := c.Query("from")
	toStr := c.Query("to")

	fromID, err1 := strconv.ParseUint(fromStr, 10, 32)
	toID, err2 := strconv.ParseUint(toStr, 10, 32)

	if err1 != nil || err2 != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Paramètres 'from' et 'to' invalides ou manquants"})
		return
	}

	// Squelette : le candidat devra charger les utilisateurs et leurs groupes depuis la DB,
	// les mapper en structures algo.UserNode, et appeler algo.FindShortestPath.
	// Pour l'instant, on retourne un tableau vide.
	path := algo.FindShortestPath(nil, uint(fromID), uint(toID))

	c.JSON(http.StatusOK, gin.H{
		"path": path,
	})
}

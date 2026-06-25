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

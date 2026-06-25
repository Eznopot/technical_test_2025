package routes

import (
	"api/src/groups"
	"api/src/users"
	"net/http"

	"github.com/gin-gonic/gin"
)

func InitRoutes(router *gin.Engine) {
	router.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"Users":  []interface{}{},
			"Groups": []interface{}{},
		})
	})

	router.GET("/login", func(c *gin.Context) {
		c.HTML(http.StatusOK, "login.html", gin.H{})
	})

	router.POST("/login", func(c *gin.Context) {
		// Squelette de route pour la connexion (à implémenter par le candidat)
		c.String(http.StatusOK, "Squelette de connexion")
	})

	router.GET("/logout", func(c *gin.Context) {
		// Squelette de route pour la déconnexion (à implémenter par le candidat)
		c.Redirect(http.StatusFound, "/login")
	})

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
		user.GET("relationship/", users.GetRelationship)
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

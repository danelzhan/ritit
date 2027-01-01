package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func getUser(c *gin.Context, db *DBManager) {
	user := db.getUser(c, c.Param("uuid"))
	c.JSON(http.StatusOK, user)
}

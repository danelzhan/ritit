package main

import (

    "github.com/gin-gonic/gin"
)

func main() {
    router := gin.Default()

	router.GET("/documents/:id", getUserFiles)
	router.GET("/ws", handleWS)

	//router.POST("/albums", addAlbum)
	router.Run(":8080")

}




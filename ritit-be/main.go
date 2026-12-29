package main

import (
	"context"
	"log"

    "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/config"
    "github.com/gin-gonic/gin"
)

func main() {
    router := gin.Default()



	router.GET("/documents/:id", getUserFiles)
	router.GET("/ws", handleWS)

	//router.POST("/albums", addAlbum)
	

	// dynamo db client instantiation
	cfg, err := config.LoadDefaultConfig(
		context.Background(),
		config.WithSharedConfigProfile("ritit"),
    	config.WithRegion("us-east-2"),
	)
	if err != nil {
		log.Fatal(err)
	}

	client := dynamodb.NewFromConfig(cfg)


	db := newDBManager(client)


	router.GET("/users/:uuid", db.getUser)



	router.Run(":8080")

}




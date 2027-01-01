package main

import (
	"context"
	"log"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:3000"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Content-Type", "Authorization"},
	}))

	cfg, err := config.LoadDefaultConfig(
		context.Background(),
		config.WithSharedConfigProfile("ritit"),
		config.WithRegion("us-east-2"),
	)
	if err != nil {
		log.Fatal(err)
	}

	dynamoDBClient := dynamodb.NewFromConfig(cfg)
	s3Client := s3.NewFromConfig(cfg)
	db := newDBManager(dynamoDBClient, s3Client)

	router.GET("/documents/:id", getUserFiles)
	router.GET("/ws", handleWS)
	router.GET("/users/:uuid", func(c *gin.Context) {
		getUser(c, db)
	})

	router.Run(":8080")
}

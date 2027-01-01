package main

import (
	"io"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-gonic/gin"
)

type DBManager struct {
	DynamoDBClient *dynamodb.Client
	S3Client       *s3.Client
}

func newDBManager(dynamoDBClient *dynamodb.Client, s3Client *s3.Client) *DBManager {
	log.Println("Database Instantiated")
	return &DBManager{
		DynamoDBClient: dynamoDBClient,
		S3Client:       s3Client,
	}
}

func (db DBManager) getUser(c *gin.Context, uuid string) User {
	user := User{UUID: uuid}
	response, err := db.DynamoDBClient.GetItem(c.Request.Context(), &dynamodb.GetItemInput{
		TableName: aws.String("users"),
		Key: map[string]types.AttributeValue{
			"uuid": &types.AttributeValueMemberS{Value: uuid},
		},
	})
	if err != nil {
		log.Printf("DynamoDB request error %v", err)
	} else if err := attributevalue.UnmarshalMap(response.Item, &user); err != nil {
		log.Println("Couldnt unmarshal response")
	}

	log.Println(user.Name)
	return user
}

func (db DBManager) getFile(c *gin.Context, uuid, filename string) string {
	response, err := db.S3Client.GetObject(c.Request.Context(), &s3.GetObjectInput{
		Key:    aws.String("image(10).png"),
		Bucket: aws.String("ritit-files"),
	})
	if err != nil {
		log.Println("S3 fetch error")
	}

	body, _ := io.ReadAll(response.Body)
	return string(body)
}

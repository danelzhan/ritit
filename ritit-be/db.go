package main

import (
    "log"
	"net/http"
	
	"github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
    "github.com/gin-gonic/gin"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)


type DBManager struct {
	DynamoDBClient *dynamodb.Client
}

func newDBManager(client *dynamodb.Client) *DBManager {
	log.Println("Database Instantiated")
	return &DBManager{DynamoDBClient: client}
}

func (db DBManager) getUser(c *gin.Context) {

	uuid := c.Param("uuid")

	user := User {
		UUID: uuid,
	}

	response, err := db.DynamoDBClient.GetItem(
		c.Request.Context(),
		&dynamodb.GetItemInput{
			Key: map[string]types.AttributeValue{
        		"uuid": &types.AttributeValueMemberS{
					Value: user.UUID,
				},
        	},
			TableName: aws.String("users"),
		},
	)

	if err != nil {
		log.Printf("DynamoDB request error %v", err)	
	} else {
		err = attributevalue.UnmarshalMap(response.Item, &user)
		if err != nil {
			log.Println("Couldnt unmarshal response")
		}

	}

	log.Println(user.Name)
	c.JSON(http.StatusOK, user)


}

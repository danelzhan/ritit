package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

var users = []User{
	{
		UUID:  "1",
		Name:  "Roy Xu",
		Files: []string{"1", "3"},
	},
	{
		UUID:  "2",
		Name:  "Jadon Lao",
		Files: []string{"2"},
	},
}

var documents = []Document{
	{
		ID:      "1",
		Title:   "Homework",
		UUID:    "1",
		Content: "I love league of legends",
	},
	{
		ID:      "2",
		Title:   "Diary",
		UUID:    "2",
		Content: "I love valorant",
	},
	{
		ID:      "3",
		Title:   "Paper",
		UUID:    "1",
		Content: "I'm the freaking goat",
	},
}

func getUserFiles(c *gin.Context) {
	id := c.Param("id")
	var userID string
	for _, user := range users {
		if user.UUID == id {
			userID = user.UUID
			break
		}
	}

	userFiles := []Document{}
	for _, doc := range documents {
		if doc.UUID == userID {
			userFiles = append(userFiles, doc)
		}
	}

	c.IndentedJSON(http.StatusOK, userFiles)
}

func getFileByID(c *gin.Context) {
	id := c.Param("id")

	for _, doc := range documents {
		if doc.ID == id {
			c.IndentedJSON(http.StatusOK, doc)
			return
		}
	}

	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "document not found"})
}

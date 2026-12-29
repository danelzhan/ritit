package main

import (
    "net/http"

    "github.com/gin-gonic/gin"
)

var users = []User {
	{
		UUID: "1",
		Name: "Roy Xu",
		Files: []string{"1","3"},
	},
	{
		UUID: "2",
		Name: "Jadon Lao",
		Files: []string{"2"},
	},
}

var documents = []Document {
	{
		ID: "1", 
		Title: "Homework", 
		UUID: "1", 
		Content: "I love league of legends",
	},
	{
		ID: "2", 
		Title: "Diary", 
		UUID: "2", 
		Content: "I love valorant",
	},
	{
		ID: "3", 
		Title: "Paper", 
		UUID: "1", 
		Content: "I'm the freaking goat",
	},
}

func getUserFiles(c *gin.Context) {

	id := c.Param("id")
	var user User
	userFiles := []Document{}
 
	for _, u := range users {
		if u.UUID == id {
			user = u
			break
		}
	}
	
	
	for _, f := range documents {
		if f.UUID == user.UUID {
			userFiles = append(userFiles, f)
		}
	}

	c.IndentedJSON(http.StatusOK, userFiles)

}

func getFileById(c *gin.Context) {
	id := c.Param("id")

	for _, doc := range documents {
		if doc.ID == id {
			c.IndentedJSON(http.StatusOK, doc)
			return
		}
	}

	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "document not found"})
}

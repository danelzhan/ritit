package main

type Document struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	UUID    string `json:"uuid"`
	Content string `json:"content"`
}

type User struct {
	UUID  string   `json:"uuid"`
	Name  string   `dynamodbav:"username" json:"username"`
	Files []string `json:"files"`
}

type State struct {
	Document    string `json:"documentId"`
	Content     string `json:"content"`
	CursorIndex int    `json:"cursorIndex"`
}

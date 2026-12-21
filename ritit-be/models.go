package main

type Document struct {
    ID     string  `json:"id"`
    Title  string  `json:"title"`
    User string  `json:"userId"`
	Content string `json:"content"`
}

type User struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Files []string `json:"files"`
}

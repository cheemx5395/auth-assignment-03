package main

type User struct {
	Username string
	Role     string
}

type Document struct {
	ID      int
	Owner   string
	Content string
}

var documents = []Document{
	{ID: 1, Owner: "sahil", Content: "doc sahil"},
	{ID: 2, Owner: "cheemx", Content: "doc cheemx"},
	{ID: 3, Owner: "jagdish", Content: "doc jagdish"},
}

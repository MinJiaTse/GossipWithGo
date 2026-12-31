package models

type Comment struct {
	ID int `json:"id"` //comment ID
	PostID int `json:"postId"` //tagged to which post
	Content string `json:"content"` //content of comment
	AuthorID int `json:"authorId"` //author id of comment
	Author string `json:"author"` //author of comment
	CreatedAt string `json:"createdAt"`
}
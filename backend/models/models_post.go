package models

type Post struct {
	ID int `json:"id"` //post id
	TopicID int `json:"topicId"` //refers to which topic the post belongs to
	Title string `json:"title"` //refers to post title
	Content string `json:"content"` //post content (descriptions)
	AuthorID int `json:"authorId"` //author ID of the post
	Author string `json:"author"` //author of the post (required to store in struct since its required in database)
	CreatedAt string `json:"createdAt"` //date and time post was created
}
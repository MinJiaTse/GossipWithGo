package models

type Topic struct {
	ID int `json:"id"` //topic ID
	Name string `json:"name"` //topic name
	Description string `json:"description"` //topic description
	CreatedBy int `json:"createdBy"` //refers to the user
}
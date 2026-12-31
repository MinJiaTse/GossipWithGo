package models //all structs belong to models package

type User struct { //new custom User type
	ID int `json:"id"` //unique ID of user
	Username string `json:"username"` //username of user
	//note: not to add password into User model as they are not to be returned to React
}
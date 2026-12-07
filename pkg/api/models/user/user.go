package usermodel

type User struct {
	IP   string `json:"ip"`
	Name string `json:"name"`
}

type UpsertUserRequest struct {
	Name string `json:"name"`
}

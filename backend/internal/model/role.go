 package model
 
 type Role struct {
 	ID          int64  `json:"id"`
 	RoleName    string `json:"role_name"`
 	Description string `json:"description"`
 	Permissions string `json:"permissions"`
 }

 package model
 
 import "time"
 
type User struct {
	ID           int64     `json:"id"`
 	Username     string    `json:"username"`
 	PasswordHash string    `json:"-"`
 	RoleID       int64     `json:"role_id"`
 	RealName     string    `json:"real_name"`
 	Phone        string    `json:"phone"`
 	Email        string    `json:"email"`
 	Status       int       `json:"status"`
 	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type AccountApplication struct {
	ID          int64      `json:"id"`
	Username    string     `json:"username"`
	RealName    string     `json:"real_name"`
	Phone       string     `json:"phone"`
	Email       string     `json:"email"`
	Status      string     `json:"status"`
	Remark      string     `json:"remark"`
	ProcessedBy *int64     `json:"processed_by"`
	ProcessedAt *time.Time `json:"processed_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

type ApplyRequest struct {
	Username string `json:"username" binding:"required"`
	RealName string `json:"real_name"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
}

type ApproveRequest struct {
	GeneratedPassword string `json:"generated_password"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
 }
 
 type LoginResponse struct {
 	AccessToken  string `json:"access_token"`
 	RefreshToken string `json:"refresh_token"`
	User         User   `json:"user"`
}

type UserCreateRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	RoleID   int64  `json:"role_id"`
	RealName string `json:"real_name"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
}

var DemoUsers = []SimulatedUser{
	{Username: "manager", Password: "manager123", RoleID: 2, RealName: "运营管理员", Status: 1},
	{Username: "operator", Password: "operator123", RoleID: 3, RealName: "操作员", Status: 1},
	{Username: "viewer", Password: "viewer123", RoleID: 4, RealName: "观察员", Status: 1},
}

type SimulatedUser struct {
	Username string
	Password string
	RoleID   int64
	RealName string
	Status   int
}

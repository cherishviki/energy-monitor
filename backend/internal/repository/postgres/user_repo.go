 package postgres
 
 import (
 	"database/sql"
 	"github.com/energy-monitor/backend/internal/model"
 )
 
 type UserRepo struct {
 	db *sql.DB
 }
 
 func NewUserRepo(db *sql.DB) *UserRepo {
 	return &UserRepo{db: db}
 }
 
 func (r *UserRepo) FindByUsername(username string) (*model.User, error) {
 	u := &model.User{}
 	err := r.db.QueryRow(
 		"SELECT id, username, password_hash, role_id, COALESCE(real_name,''), COALESCE(phone,''), COALESCE(email,''), status, created_at, updated_at FROM users WHERE username=$1",
 		username).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.RoleID, &u.RealName, &u.Phone, &u.Email, &u.Status, &u.CreatedAt, &u.UpdatedAt)
 	if err != nil {
 		return nil, err
 	}
 	return u, nil
 }
 
 func (r *UserRepo) FindByID(id int64) (*model.User, error) {
 	u := &model.User{}
 	err := r.db.QueryRow(
 		"SELECT id, username, password_hash, role_id, COALESCE(real_name,''), COALESCE(phone,''), COALESCE(email,''), status, created_at, updated_at FROM users WHERE id=$1",
 		id).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.RoleID, &u.RealName, &u.Phone, &u.Email, &u.Status, &u.CreatedAt, &u.UpdatedAt)
 	if err != nil {
 		return nil, err
 	}
 	return u, nil
 }
 
 func (r *UserRepo) Create(u *model.User) (int64, error) {
 	var id int64
 	err := r.db.QueryRow(
 		"INSERT INTO users(username, password_hash, role_id, real_name, phone, email) VALUES($1,$2,$3,$4,$5,$6) RETURNING id",
 		u.Username, u.PasswordHash, u.RoleID, u.RealName, u.Phone, u.Email).Scan(&id)
 	return id, err
 }
 
 func (r *UserRepo) List(page, pageSize int) ([]model.User, int, error) {
 	var total int
 	r.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&total)
 	offset := (page - 1) * pageSize
 	rows, err := r.db.Query(
 		"SELECT id, username, password_hash, role_id, COALESCE(real_name,''), COALESCE(phone,''), COALESCE(email,''), status, created_at, updated_at FROM users ORDER BY id LIMIT $1 OFFSET $2",
 		pageSize, offset)
 	if err != nil {
 		return nil, 0, err
 	}
 	defer rows.Close()
 	var users []model.User
 	for rows.Next() {
 		var u model.User
 		if err := rows.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.RoleID, &u.RealName, &u.Phone, &u.Email, &u.Status, &u.CreatedAt, &u.UpdatedAt); err != nil {
 			return nil, 0, err
 		}
 		users = append(users, u)
 	}
 	return users, total, nil
 }
 
 func (r *UserRepo) Delete(id int64) error {
 	_, err := r.db.Exec("DELETE FROM users WHERE id=$1", id)
 	return err
 }

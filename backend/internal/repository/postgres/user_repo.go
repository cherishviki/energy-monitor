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

func (r *UserRepo) CreateApplication(app *model.AccountApplication) (int64, error) {
	var id int64
	err := r.db.QueryRow(
		"INSERT INTO account_applications(username, real_name, phone, email) VALUES($1,$2,$3,$4) RETURNING id",
		app.Username, app.RealName, app.Phone, app.Email).Scan(&id)
	return id, err
}

func (r *UserRepo) ListApplications(status string) ([]model.AccountApplication, error) {
	var rows *sql.Rows
	var err error
	if status != "" {
		rows, err = r.db.Query("SELECT id, username, COALESCE(real_name,''), COALESCE(phone,''), COALESCE(email,''), status, COALESCE(remark,''), processed_by, processed_at, created_at FROM account_applications WHERE status=$1 ORDER BY created_at DESC", status)
	} else {
		rows, err = r.db.Query("SELECT id, username, COALESCE(real_name,''), COALESCE(phone,''), COALESCE(email,''), status, COALESCE(remark,''), processed_by, processed_at, created_at FROM account_applications ORDER BY created_at DESC")
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var apps []model.AccountApplication
	for rows.Next() {
		var a model.AccountApplication
		if err := rows.Scan(&a.ID, &a.Username, &a.RealName, &a.Phone, &a.Email, &a.Status, &a.Remark, &a.ProcessedBy, &a.ProcessedAt, &a.CreatedAt); err != nil {
			return nil, err
		}
		apps = append(apps, a)
	}
	return apps, nil
}

func (r *UserRepo) ApproveApplication(id int64, adminID int64) error {
	_, err := r.db.Exec("UPDATE account_applications SET status='approved', processed_by=$1, processed_at=NOW() WHERE id=$2 AND status='pending'", adminID, id)
	return err
}

func (r *UserRepo) RejectApplication(id int64, adminID int64, remark string) error {
	_, err := r.db.Exec("UPDATE account_applications SET status='rejected', processed_by=$1, processed_at=NOW(), remark=$2 WHERE id=$3 AND status='pending'", adminID, remark, id)
	return err
}

func (r *UserRepo) GetApplicationByID(id int64) (*model.AccountApplication, error) {
	a := &model.AccountApplication{}
	err := r.db.QueryRow("SELECT id, username, COALESCE(real_name,''), COALESCE(phone,''), COALESCE(email,''), status, COALESCE(remark,''), processed_by, processed_at, created_at FROM account_applications WHERE id=$1", id).
		Scan(&a.ID, &a.Username, &a.RealName, &a.Phone, &a.Email, &a.Status, &a.Remark, &a.ProcessedBy, &a.ProcessedAt, &a.CreatedAt)
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (r *UserRepo) Delete(id int64) error {
 	_, err := r.db.Exec("DELETE FROM users WHERE id=$1", id)
 	return err
 }

func (r *UserRepo) UpdateRole(id, roleID int64) error {
	_, err := r.db.Exec("UPDATE users SET role_id=$1, updated_at=NOW() WHERE id=$2", roleID, id)
	return err
}

func (r *UserRepo) FindPendingApplication(username string) (*model.AccountApplication, error) {
	a := &model.AccountApplication{}
	err := r.db.QueryRow("SELECT id, username, COALESCE(real_name,''), COALESCE(phone,''), COALESCE(email,''), status, COALESCE(remark,''), processed_by, processed_at, created_at FROM account_applications WHERE username=$1 AND status='pending'", username).
		Scan(&a.ID, &a.Username, &a.RealName, &a.Phone, &a.Email, &a.Status, &a.Remark, &a.ProcessedBy, &a.ProcessedAt, &a.CreatedAt)
	if err != nil {
		return nil, err
	}
	return a, nil
}
 
 func (r *UserRepo) UpdatePassword(id int64, passwordHash string) error {
 	_, err := r.db.Exec("UPDATE users SET password_hash=$1, updated_at=NOW() WHERE id=$2", passwordHash, id)
 	return err
 }
 
 func (r *UserRepo) DeleteApplication(id int64) error {
 	_, err := r.db.Exec("DELETE FROM account_applications WHERE id=$1", id)
 	return err
 }

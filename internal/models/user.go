package models

type User struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	DisplayName  string    `json:"display_name"`
	Role         string    `json:"role"`
	CreatedAt    Timestamp `json:"created_at"`
	UpdatedAt    Timestamp `json:"updated_at"`
}

func (u *User) IsAdministrator() bool { return u.Role == "administrator" || u.Role == "admin" }
func (u *User) IsEditor() bool {
	return u.Role == "editor" || u.Role == "administrator" || u.Role == "admin"
}
func (u *User) IsAuthor() bool          { return u.Role == "author" }
func (u *User) IsContributor() bool     { return u.Role == "contributor" || u.Role == "user" }
func (u *User) CanPublish() bool        { return !u.IsContributor() }
func (u *User) CanManageContent() bool  { return u.IsEditor() }
func (u *User) CanManageSettings() bool { return u.IsAdministrator() }

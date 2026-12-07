package models

//  основная доменная модель пользователя
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

//  базовая валидация обязательных полей
func (u User) Validate() error {
	if u.Name == "" {
		return ErrEmptyName
	}
	if u.Email == "" {
		return ErrEmptyEmail
	}
	return nil
}

type AppError string

func (e AppError) Error() string { return string(e) }

const (
	ErrEmptyName  AppError = "name is required"
	ErrEmptyEmail AppError = "email is required"
	ErrNotFound    AppError = "user not found"
)
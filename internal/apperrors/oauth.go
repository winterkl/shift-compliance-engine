package apperrors

import "fmt"

type ErrOAuthBadOrExpiredAccessToken struct {
}

func (e *ErrOAuthBadOrExpiredAccessToken) Error() string {
	return fmt.Sprintf("bad or expired access token")
}

type ErrInvalidAccessToken struct {
}

func (e *ErrInvalidAccessToken) Error() string {
	return fmt.Sprintf("Недействительный токен доступа")
}

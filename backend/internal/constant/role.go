// уже есть internal/model/role.go, можно сделать алиас
package constant

import "backend/internal/model"

const (
	RoleGuest = model.RoleGuest
	RoleUser  = model.RoleUser
	RoleAdmin = model.RoleAdmin
)

package models

import "slices"

type Permission string

const (
	PermissionWrite Permission = "write"
	PermissionRead  Permission = "read"
)

type Permissions []Permission

func (p Permissions) Include(code string) bool {
	return slices.Contains(p, Permission(code))
}

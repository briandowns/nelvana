package controllers

import "slices"

type RolesDefinition []string

var adminRoles = RolesDefinition{"admin"}

// Contains checks if the given roleName is present in the RolesDefinition slice.
func (r RolesDefinition) Contains(roleName string) bool {
	return slices.Contains(adminRoles, roleName)
}

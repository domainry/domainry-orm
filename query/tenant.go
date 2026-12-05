package query

import (
	"fmt"
	"strings"
)

const TenantIDColumn = "tenant_id"

func tenantID(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("SQL tenant builder requires tenantID")
	}
	return value, nil
}

// NewTenantSelectBuilder creates a tenant-scoped SELECT. The tenant
// predicate cannot be replaced by a later Where call.
func NewTenantSelectBuilder(renderer Renderer, table, value string) *SelectBuilder {
	builder := NewSelectBuilder(renderer, table)
	builder.tenantMode = true
	tenant, err := tenantID(value)
	if err != nil {
		builder.buildError = err
		return builder
	}
	builder.tenantID = tenant
	return builder
}

// NewTenantInsertBuilder creates a tenant-scoped INSERT and injects the
// tenant_id column/value into every VALUES row.
func NewTenantInsertBuilder(renderer Renderer, table, value string) *InsertBuilder {
	builder := NewInsertBuilder(renderer, table)
	builder.tenantMode = true
	tenant, err := tenantID(value)
	if err != nil {
		builder.buildError = err
		return builder
	}
	builder.tenantID = tenant
	return builder
}

func NewTenantUpdateBuilder(renderer Renderer, table, value string) *UpdateBuilder {
	builder := NewUpdateBuilder(renderer, table)
	tenant, err := tenantID(value)
	if err != nil {
		builder.buildError = err
		return builder
	}
	builder.required = append(builder.required, Equal(TenantIDColumn, tenant))
	return builder
}

func NewTenantDeleteBuilder(renderer Renderer, table, value string) *DeleteBuilder {
	builder := NewDeleteBuilder(renderer, table)
	tenant, err := tenantID(value)
	if err != nil {
		builder.buildError = err
		return builder
	}
	builder.required = append(builder.required, Equal(TenantIDColumn, tenant))
	return builder
}

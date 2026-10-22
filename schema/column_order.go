package schema

import (
	"sort"
	"strings"
)

// OrderColumnNames returns a stable physical layout: row identity, entity
// identity, scope, references, business data, state, audit, and large payloads.
// identityColumns are explicitly declared single-column business identities.
// Names within each group retain the source declaration order.
func OrderColumnNames(names []string, identityColumns ...string) []string {
	identities := make(map[string]bool, len(identityColumns))
	for _, name := range identityColumns {
		identities[strings.ToLower(name)] = true
	}
	ordered := append([]string(nil), names...)
	sort.SliceStable(ordered, func(left, right int) bool {
		return columnOrderRank(ordered[left], identities) < columnOrderRank(ordered[right], identities)
	})
	return ordered
}

func columnOrderRank(name string, identities map[string]bool) int {
	name = strings.ToLower(name)
	switch {
	case name == "id":
		return 0
	case identities[name]:
		return 1
	}
	switch name {
	case "workspace_id":
		return 10
	case "installation_id":
		return 11
	case "runtime_id":
		return 12
	case "scope_key":
		return 13
	case "application_key":
		return 14
	case "status", "state", "enabled", "deleted", "dirty", "version", "revision", "fencing_token", "attempt", "attempt_count", "retry_count", "next_attempt_at", "next_retry_at", "lease_owner", "lease_expires_at":
		return 40
	case "created_at":
		return 50
	case "updated_at":
		return 51
	case "deleted_at":
		return 52
	case "create_by", "created_by", "update_by", "updated_by", "delete_by", "deleted_by":
		return 60
	case "ext_info", "custom_fields", "payload", "request_payload", "content", "body", "transcript_content":
		return 90
	}
	if strings.HasSuffix(name, "_json") {
		return 90
	}
	if strings.HasSuffix(name, "_revision") || strings.HasSuffix(name, "_version") || strings.HasSuffix(name, "_status") {
		return 40
	}
	if strings.HasSuffix(name, "_id") || strings.HasSuffix(name, "_key") {
		return 20
	}
	return 30
}

func orderedColumns(columns []ColumnDefinition, constraints []tableConstraint, identityColumns []string) []ColumnDefinition {
	byName := make(map[string]ColumnDefinition, len(columns))
	names := make([]string, len(columns))
	hasPhysicalID := false
	for index, column := range columns {
		names[index] = column.name
		byName[column.name] = column
		hasPhysicalID = hasPhysicalID || strings.EqualFold(column.name, "id") && column.autoIncrement
	}
	if !hasPhysicalID {
		return columns
	}
	identities := append([]string(nil), identityColumns...)
	for _, constraint := range constraints {
		if constraint.kind == "UNIQUE" && len(constraint.columns) == 1 {
			name := constraint.columns[0]
			if strings.HasSuffix(name, "_id") && name != "workspace_id" && name != "installation_id" && name != "runtime_id" {
				identities = append(identities, name)
			}
		}
	}
	ordered := OrderColumnNames(names, identities...)
	result := make([]ColumnDefinition, len(ordered))
	for index, name := range ordered {
		result[index] = byName[name]
	}
	return result
}

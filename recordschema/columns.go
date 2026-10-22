package recordschema

import (
	"strings"

	"github.com/domainry/domainry-orm/schema"
)

const IDColumn = "id"

// EntityIDColumn returns the business-ID column owned by a Record object.
func EntityIDColumn(objectKey string) string {
	return strings.ToLower(strings.TrimSpace(objectKey)) + "_id"
}

func systemColumns(objectKey string) []schema.ColumnDefinition {
	return []schema.ColumnDefinition{
		schema.Column(IDColumn, schema.BigInt()).NotNull().AutoIncrement(),
		schema.Column("workspace_id", schema.TextKey(255)).NotNull(),
		schema.Column(EntityIDColumn(objectKey), schema.TextKey(255)).NotNull(),
		schema.Column("created_at", schema.BigInt()).NotNull().DefaultValue(0),
		schema.Column("updated_at", schema.BigInt()).NotNull().DefaultValue(0),
		schema.Column("deleted", schema.Boolean()).NotNull().Default("false"),
		schema.Column("ext_info", schema.JSON()).NotNull().Default("empty_json"),
		schema.Column("create_by", schema.TextKey(255)),
		schema.Column("update_by", schema.TextKey(255)),
		schema.Column("owner_user_id", schema.TextKey(255)),
		schema.Column("owner_org_id", schema.TextKey(255)),
	}
}

// SystemColumnNames returns the stable physical system-column inventory in
// migration order.
func SystemColumnNames(objectKey string) []string {
	return []string{IDColumn, "workspace_id", EntityIDColumn(objectKey), "created_at", "updated_at", "deleted", "ext_info", "create_by", "update_by", "owner_user_id", "owner_org_id"}
}

// SystemColumn returns the canonical definition for one Record system column.
func SystemColumn(objectKey, name string) (schema.ColumnDefinition, bool) {
	name = strings.ToLower(strings.TrimSpace(name))
	for index, candidate := range SystemColumnNames(objectKey) {
		if candidate == name {
			return systemColumns(objectKey)[index], true
		}
	}
	return schema.ColumnDefinition{}, false
}

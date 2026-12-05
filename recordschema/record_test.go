package recordschema_test

import (
	"strings"
	"testing"

	"github.com/domainry/domainry-orm/dialect"
	"github.com/domainry/domainry-orm/recordschema"
	"github.com/domainry/domainry-orm/schema"
)

func TestRecordTableInjectsCanonicalSystemColumns(t *testing.T) {
	renderer, err := dialect.ParseRenderer("sqlite", "", "")
	if err != nil {
		t.Fatal(err)
	}
	statement, _, err := recordschema.NewTable(renderer, "customers").
		Columns(schema.Column("display_name", schema.Text()).NotNull()).
		Build()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range append([]string{"display_name"}, recordschema.SystemColumnNames("customers")...) {
		if !strings.Contains(statement, renderer.Identifier(name)) {
			t.Fatalf("Record table is missing %q: %s", name, statement)
		}
	}
	if !strings.HasPrefix(statement, `CREATE TABLE "customers" ("id" `) || strings.Index(statement, `"tenant_id"`) > strings.Index(statement, `"display_name"`) || strings.Index(statement, `"display_name"`) > strings.Index(statement, `"created_at"`) {
		t.Fatalf("Record columns must follow identity, scope, business and audit order: %s", statement)
	}
}

func TestWorkspaceObjectKeepsTenantAndBusinessIdentityColumnsDistinct(t *testing.T) {
	renderer, err := dialect.ParseRenderer("sqlite", "", "")
	if err != nil {
		t.Fatal(err)
	}
	statement, _, err := recordschema.NewTable(renderer, "workspace").Build()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(statement, `"tenant_id" TEXT`) != 1 || strings.Count(statement, `"workspace_id" TEXT`) != 1 {
		t.Fatalf("workspace object must contain distinct tenant and business identities: %s", statement)
	}
}

func TestSystemColumnReturnsDefensiveValue(t *testing.T) {
	column, ok := recordschema.SystemColumn("customers", " UPDATED_AT ")
	if !ok {
		t.Fatal("expected canonical updated_at column")
	}
	renderer, _ := dialect.ParseRenderer("postgres", "", "")
	if _, _, err := schema.NewAddColumn(renderer, "customers", column).Build(); err != nil {
		t.Fatal(err)
	}
	if _, ok := recordschema.SystemColumn("customers", "unknown"); ok {
		t.Fatal("unexpected unknown system column")
	}
}

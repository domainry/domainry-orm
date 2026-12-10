package driver_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/domainry/domainry-orm/dialect"
	ormdriver "github.com/domainry/domainry-orm/driver"
	"github.com/domainry/domainry-orm/mysql"
	"github.com/domainry/domainry-orm/postgres"
	"github.com/domainry/domainry-orm/query"
	"github.com/domainry/domainry-orm/sqlite"
)

func TestProfilesOwnEngineSpecificUpsert(t *testing.T) {
	profiles := []ormdriver.Profile{sqlite.NewProfile(), mysql.NewProfile(), postgres.NewProfile()}
	for _, profile := range profiles {
		renderer, err := dialect.ParseRenderer(string(profile.Name()), "", "")
		if err != nil {
			t.Fatal(err)
		}
		insert := query.NewInsertBuilder(renderer, "jobs").Columns("id", "status").Values("j1", "queued")
		insert, err = profile.ApplyUpsert(insert, []string{"id"}, query.AssignExpression("status", query.InsertedValue("status")))
		if err != nil {
			t.Fatalf("%s upsert: %v", profile.Name(), err)
		}
		if _, _, err := insert.Build(); err != nil {
			t.Fatalf("%s build: %v", profile.Name(), err)
		}
	}
}

func TestProfilesOwnLockCapabilitiesAndErrorClassification(t *testing.T) {
	if _, err := sqlite.NewProfile().ApplyClaimLock(nil, true); !errors.Is(err, ormdriver.ErrSkipLockedUnsupported) {
		t.Fatalf("sqlite lock=%v", err)
	}
	if got := postgres.NewProfile().ClassifyError(&pgconn.PgError{Code: "40001"}); got != ormdriver.ErrorSerialization {
		t.Fatalf("postgres classification=%s", got)
	}
	if got := postgres.NewProfile().ClassifyError(&pgconn.PgError{Code: "55P03"}); got != ormdriver.ErrorTimeout {
		t.Fatalf("postgres lock timeout classification=%s", got)
	}
	if got := mysql.NewProfile().ClassifyError(errors.New("Deadlock found when trying to get lock")); got != ormdriver.ErrorDeadlock {
		t.Fatalf("mysql classification=%s", got)
	}
	if got := sqlite.NewProfile().ClassifyError(errors.New("database is locked")); got != ormdriver.ErrorUnavailable {
		t.Fatalf("sqlite classification=%s", got)
	}
}

func TestProfilesOwnTargetedClaimLockSyntax(t *testing.T) {
	tests := []struct {
		profile ormdriver.Profile
		want    string
	}{
		{profile: postgres.NewProfile(), want: `SELECT "ready_job"."id" FROM "jobs" AS "ready_job" LEFT JOIN "claim_turns" AS "ready_turn" ON "ready_turn"."job_id" = "ready_job"."id" FOR UPDATE OF "ready_job" SKIP LOCKED`},
		{profile: mysql.NewProfile(), want: "SELECT `ready_job`.`id` FROM `jobs` AS `ready_job` LEFT JOIN `claim_turns` AS `ready_turn` ON `ready_turn`.`job_id` = `ready_job`.`id` FOR UPDATE SKIP LOCKED"},
	}
	for _, test := range tests {
		t.Run(string(test.profile.Name()), func(t *testing.T) {
			renderer, err := dialect.ParseRenderer(string(test.profile.Name()), "", "")
			if err != nil {
				t.Fatal(err)
			}
			builder := query.NewSelectBuilder(renderer, "jobs").Alias("ready_job").
				Projections(query.Project(query.QualifiedColumn("ready_job", "id"))).
				Join(query.LeftJoin("claim_turns", "ready_turn", query.EqualExpressions(query.QualifiedColumn("ready_turn", "job_id"), query.QualifiedColumn("ready_job", "id"))))
			builder, err = test.profile.ApplyClaimLock(builder, true, "ready_job")
			if err != nil {
				t.Fatal(err)
			}
			statement, _, err := builder.Build()
			if err != nil {
				t.Fatal(err)
			}
			if statement != test.want {
				t.Fatalf("statement = %s, want %s", statement, test.want)
			}
		})
	}
}

package platform

import (
	"context"
	"errors"
	"testing"
)

func TestComponentStatusReportsMissingAgentBinary(t *testing.T) {
	deps := passingComponentDeps()
	deps.PathExists = func(path string) error {
		if path == "/app/agents/workstation-agent-linux-amd64" {
			return errors.New("missing")
		}
		return nil
	}

	items := CollectServerComponents(context.Background(), installStoreTestRuntimeEnvironment(), deps)

	agent := findComponentStatus(t, items, "linux_agent_binary")
	if agent.Status != "missing" || !agent.Required || agent.Message == "" {
		t.Fatalf("expected missing required linux agent component, got %+v", agent)
	}
}

func TestComponentStatusReportsMigrationStatus(t *testing.T) {
	deps := passingComponentDeps()
	deps.MigrationStatus = func(ctx context.Context) (string, string, error) {
		return "warning", "16/17 migrations applied", nil
	}

	items := CollectServerComponents(context.Background(), installStoreTestRuntimeEnvironment(), deps)

	migration := findComponentStatus(t, items, "database_migrations")
	if migration.Status != "warning" || migration.Message != "16/17 migrations applied" {
		t.Fatalf("expected migration warning component, got %+v", migration)
	}
}

func TestComponentStatusMarksRequiredAndOptionalComponents(t *testing.T) {
	items := CollectServerComponents(context.Background(), installStoreTestRuntimeEnvironment(), passingComponentDeps())

	k3s := findComponentStatus(t, items, "k3s")
	if !k3s.Required || k3s.Status != "available" {
		t.Fatalf("expected k3s to be required and available, got %+v", k3s)
	}
	serviceTemplates := findComponentStatus(t, items, "service_templates")
	if serviceTemplates.Required || serviceTemplates.Status != "available" {
		t.Fatalf("expected service templates to be optional and available, got %+v", serviceTemplates)
	}
}

func passingComponentDeps() ComponentDeps {
	return ComponentDeps{
		NowMillis: func() int64 { return 5678 },
		PathExists: func(path string) error {
			return nil
		},
		CommandVersion: func(ctx context.Context, command string, args ...string) (string, error) {
			return command + " v1.0.0", nil
		},
		MigrationStatus: func(ctx context.Context) (string, string, error) {
			return "available", "17/17 migrations applied", nil
		},
	}
}

func findComponentStatus(t *testing.T, items []ComponentStatus, key string) ComponentStatus {
	t.Helper()
	for _, item := range items {
		if item.Key == key {
			return item
		}
	}
	t.Fatalf("expected component %q in %+v", key, items)
	return ComponentStatus{}
}

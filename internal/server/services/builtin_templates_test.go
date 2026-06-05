package services

import (
	"database/sql"
	"encoding/json"
	"testing"

	_ "modernc.org/sqlite"
)

func TestDefaultServiceTemplatesUseDomesticImagesAndModelScopeDefaults(t *testing.T) {
	templates := DefaultServiceTemplates()
	byID := map[string]ServiceTemplateSeed{}
	for _, template := range templates {
		byID[template.ID] = template
	}

	ollama := byID["tpl_ollama"]
	if ollama.DefaultImage != DomesticOllamaImage || ollama.DefaultValues["model_name"] != SmallOllamaModel {
		t.Fatalf("unexpected ollama defaults: %+v", ollama)
	}
	openwebui := byID["tpl_openwebui"]
	if openwebui.DefaultImage != DomesticOpenWebUIImage || openwebui.DefaultValues["model_service_source"] != "internal_ollama" {
		t.Fatalf("unexpected openwebui defaults: %+v", openwebui)
	}
	embedding := byID["tpl_embedding"]
	if embedding.DefaultImage != DomesticPythonRuntime || embedding.DefaultValues["model_name"] != ModelScopeEmbedding || embedding.DefaultValues["pypi_index_url"] != DomesticPyPIIndex {
		t.Fatalf("unexpected embedding defaults: %+v", embedding)
	}
	rerank := byID["tpl_rerank"]
	if rerank.DefaultImage != DomesticPythonRuntime || rerank.DefaultValues["model_name"] != ModelScopeRerank || rerank.DefaultValues["model_source"] != "modelscope" {
		t.Fatalf("unexpected rerank defaults: %+v", rerank)
	}
}

func TestSeedServiceTemplatesUpsertsDefaultTemplates(t *testing.T) {
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if _, err := sqlDB.Exec(`
CREATE TABLE service_templates (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  type TEXT NOT NULL,
  version TEXT NOT NULL,
  description TEXT,
  default_image TEXT NOT NULL,
  device_requirements_json TEXT NOT NULL,
  parameters_schema_json TEXT NOT NULL,
  default_values_json TEXT NOT NULL,
  healthcheck_json TEXT NOT NULL,
  enabled INTEGER NOT NULL,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
)`); err != nil {
		t.Fatalf("create service_templates: %v", err)
	}

	if err := SeedServiceTemplates(sqlDB); err != nil {
		t.Fatalf("seed service templates: %v", err)
	}

	var count int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM service_templates`).Scan(&count); err != nil {
		t.Fatalf("count templates: %v", err)
	}
	if count != 4 {
		t.Fatalf("seeded template count=%d, want 4", count)
	}
	var image, valuesJSON string
	if err := sqlDB.QueryRow(`SELECT default_image, default_values_json FROM service_templates WHERE id='tpl_embedding'`).Scan(&image, &valuesJSON); err != nil {
		t.Fatalf("query embedding template: %v", err)
	}
	if image != DomesticPythonRuntime {
		t.Fatalf("embedding image=%q", image)
	}
	var values map[string]any
	if err := json.Unmarshal([]byte(valuesJSON), &values); err != nil {
		t.Fatalf("parse embedding defaults: %v", err)
	}
	if values["model_name"] != ModelScopeEmbedding || values["model_source"] != "modelscope" {
		t.Fatalf("embedding defaults=%+v", values)
	}
}

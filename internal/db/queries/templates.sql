-- name: ListServiceTemplates :many
SELECT id, name, type, version, description, default_image, device_requirements_json,
       parameters_schema_json, default_values_json, healthcheck_json, enabled,
       created_at, updated_at
FROM service_templates
WHERE enabled = 1
ORDER BY id;

-- name: GetServiceTemplate :one
SELECT id, name, type, version, description, default_image, device_requirements_json,
       parameters_schema_json, default_values_json, healthcheck_json, enabled,
       created_at, updated_at
FROM service_templates
WHERE id = ?;

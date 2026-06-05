const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const root = process.cwd();

function read(file) {
  return fs.readFileSync(path.join(root, file), "utf8");
}

test("final runtime tree no longer contains the temporary Node backend", () => {
  assert.equal(fs.existsSync(path.join(root, "backend")), false, "backend/ should be removed after Go migration");

  const packageJson = JSON.parse(read("package.json"));
  assert.equal(packageJson.scripts["dev:node"], undefined);
  assert.doesNotMatch(JSON.stringify(packageJson.scripts), /backend[\\/]/);
});

test("database migrations and sqlc queries live in final Go-oriented paths", () => {
  assert.equal(fs.existsSync(path.join(root, "migrations", "0001_init_schema.sql")), true);
  assert.equal(fs.existsSync(path.join(root, "internal", "db", "queries", "nodes.sql")), true);

  const sqlc = read("sqlc.yaml");
  assert.match(sqlc, /migrations\/0001_init_schema\.sql/);
  assert.match(sqlc, /internal\/db\/queries/);
  assert.doesNotMatch(sqlc, /backend[\\/]/);

  const store = read("cmd/workstation-server/store.go");
  const appMigrations = read("internal/server/app/migrations.go");
  assert.match(store, /serverapp\.ConfigureSQLite/);
  assert.match(store, /serverapp\.RunRepoMigrations/);
  assert.doesNotMatch(store, /backend[\\/]/);
  assert.match(appMigrations, /func RunRepoMigrations/);
  assert.match(appMigrations, /func RunMigrations/);
  assert.match(appMigrations, /migrations/);
  assert.doesNotMatch(appMigrations, /backend[\\/]/);
});

test("release packaging copies final frontend build and root migrations", () => {
  const source = read("scripts/package-release.ps1");
  assert.match(source, /frontend\\build|frontend\/build/);
  assert.match(source, /Root "migrations"|Root 'migrations'|Root "migrations"/);
  assert.doesNotMatch(source, /backend\\migrations|backend\/migrations/);
});

test("background dev server serves the built React app and replaces stale port owners", () => {
  const source = read("scripts/start-go-background.ps1");
  const launcher = read("scripts/run-control-plane.ps1");
  assert.match(source, /frontend\\build|frontend\/build/);
  assert.match(source, /Get-NetTCPConnection/);
  assert.match(source, /Stop-Process/);
  assert.match(source, /run-control-plane\.ps1/);
  assert.match(source, /Test-FrontendBuildFresh/);
  assert.match(source, /frontend\\src|frontend\/src/);
  assert.match(source, /frontend:build/);
  assert.match(source, /LastWriteTimeUtc/);
  assert.match(launcher, /WORKSTATION_PUBLIC_DIR/);
  assert.match(launcher, /WORKSTATION_ADDR/);
  assert.match(launcher, /PORT/);
});

test("control plane install scripts publish built static assets", () => {
  const windowsInstall = read("scripts/install-control-plane.ps1");
  const linuxInstall = read("scripts/install-control-plane.sh");

  assert.match(windowsInstall, /frontend\\build|frontend\/build/);
  assert.match(linuxInstall, /frontend\/build|frontend\\build/);
});

test("product can be built and deployed as a container image", () => {
  assert.equal(fs.existsSync(path.join(root, "Dockerfile")), true);
  assert.equal(fs.existsSync(path.join(root, ".dockerignore")), true);
  assert.equal(fs.existsSync(path.join(root, "docker-compose.yml")), true);

  const dockerfile = read("Dockerfile");
  const compose = read("docker-compose.yml");
  const packageScript = read("scripts/package-release.ps1");
  const readme = read("README.md");

  assert.match(dockerfile, /FROM node:/);
  assert.match(dockerfile, /npm ci --prefix frontend/);
  assert.match(dockerfile, /npm run build --prefix frontend/);
  assert.match(dockerfile, /FROM golang:/);
  assert.match(dockerfile, /go build .*\.\/cmd\/workstation-server/);
  assert.match(dockerfile, /COPY --from=frontend-build .*frontend\/build/);
  assert.match(dockerfile, /WORKSTATION_PUBLIC_DIR/);
  assert.match(dockerfile, /WORKSTATION_DB/);
  assert.match(dockerfile, /EXPOSE 63382/);

  assert.match(compose, /workstation-cfn:/);
  assert.match(compose, /build:\s*\./);
  assert.match(compose, /63382:63382/);
  assert.match(compose, /WORKSTATION_DB/);
  assert.match(compose, /workstation-cfn-data/);

  assert.match(packageScript, /Dockerfile/);
  assert.match(packageScript, /docker-compose\.yml/);
  assert.match(readme, /docker build -t workstation-cfn/);
  assert.match(readme, /docker compose up -d/);
});

const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const root = process.cwd();
const registry = "swr.cn-east-3.myhuaweicloud.com/cfn-ws";

function exists(file) {
  return fs.existsSync(path.join(root, file));
}

function read(file) {
  return fs.readFileSync(path.join(root, file), "utf8");
}

test("production image bundles control plane runtime, agents, and k3s assets", () => {
  assert.equal(exists("Dockerfile.production"), true);

  const dockerfile = read("Dockerfile.production");
  assert.match(dockerfile, /FROM node:/);
  assert.match(dockerfile, /npm ci --prefix frontend/);
  assert.match(dockerfile, /npm run build --prefix frontend/);
  assert.match(dockerfile, /FROM golang:/);
  assert.match(dockerfile, /go build .*\.\/cmd\/workstation-server/);
  assert.match(dockerfile, /GOOS=linux GOARCH=amd64 go build .*\.\/cmd\/workstation-agent/);
  assert.match(dockerfile, /GOOS=windows GOARCH=amd64 go build .*\.\/cmd\/workstation-agent/);
  assert.match(dockerfile, /COPY --from=server-build .*\/app\/workstation-server/);
  assert.match(dockerfile, /COPY --from=agent-build .*\/app\/agents/);
  assert.match(dockerfile, /COPY --from=frontend-build .*\/app\/frontend\/build/);
  assert.match(dockerfile, /COPY migrations \/app\/migrations/);
  assert.match(dockerfile, /COPY scripts \/app\/scripts/);
  assert.match(dockerfile, /COPY services \/app\/services/);
  assert.match(dockerfile, /COPY assets \/app\/assets/);
  assert.match(dockerfile, /k3s-linux-amd64/);
  assert.match(dockerfile, /\/usr\/local\/bin\/kubectl/);
  assert.match(dockerfile, /WORKSTATION_PUBLIC_DIR=\/app\/frontend\/build/);
  assert.match(dockerfile, /WORKSTATION_DB=\/data\/workstation-cfn-go\.db/);
  assert.match(dockerfile, /ARG K3S_VERSION=v1\.35\.5\+k3s1/);
  assert.match(dockerfile, /WORKSTATION_K3S_VERSION=\$\{K3S_VERSION\}/);
  assert.match(dockerfile, /EXPOSE 63382/);
});

test("production compose uses the Huawei registry image and persistent data volume", () => {
  assert.equal(exists("docker-compose.production.yml"), true);

  const compose = read("docker-compose.production.yml");
  assert.match(compose, new RegExp(`${registry.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}/workstation-cfn:\\$\\{WORKSTATION_VERSION:-0\\.1\\.0\\}`));
  assert.match(compose, /63382:63382/);
  assert.match(compose, /WORKSTATION_ADDR/);
  assert.match(compose, /WORKSTATION_DB/);
  assert.match(compose, /WORKSTATION_PUBLIC_DIR/);
  assert.match(compose, /WORKSTATION_K3S_VERSION/);
  assert.match(compose, /WORKSTATION_KUBECONFIG/);
  assert.match(compose, /workstation-cfn-data/);
});

test("production image scripts build, push, and package offline artifacts without embedded credentials", () => {
  const files = [
    "scripts/build-production-image.ps1",
    "scripts/push-production-image.ps1",
    "scripts/package-production-offline.ps1",
    "scripts/load-production-image.ps1",
    "scripts/load-production-image.sh",
    "docs/operations/production-offline-docker-deployment.md",
  ];

  for (const file of files) {
    assert.equal(exists(file), true, `${file} should exist`);
    const source = read(file);
    assert.match(source, new RegExp(registry.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")));
    assert.doesNotMatch(source, /docker login[^\n\r]*(?:\s-p\s|--password\s)/i, `${file} must not use plaintext docker login password flags`);
    assert.doesNotMatch(source, /[a-f0-9]{64}/i, `${file} must not contain long registry secrets`);
  }

  const buildScript = read("scripts/build-production-image.ps1");
  assert.match(buildScript, /Dockerfile\.production/);
  assert.match(buildScript, /docker build/);
  assert.match(buildScript, /workstation-cfn/);

  const pushScript = read("scripts/push-production-image.ps1");
  assert.match(pushScript, /WSCFN_REGISTRY_USER/);
  assert.match(pushScript, /WSCFN_REGISTRY_PASSWORD/);
  assert.match(pushScript, /--password-stdin/);
  assert.match(pushScript, /docker push/);

  const packageScript = read("scripts/package-production-offline.ps1");
  assert.match(packageScript, /docker save/);
  assert.match(packageScript, /docker-compose\.production\.yml/);
  assert.match(packageScript, /load-production-image\.ps1/);
  assert.match(packageScript, /load-production-image\.sh/);
  assert.match(packageScript, /offline-manifest\.json/);
  assert.match(packageScript, /Compress-Archive/);
});

test("release package includes production container delivery files", () => {
  const packageScript = read("scripts/package-release.ps1");
  assert.match(packageScript, /Dockerfile\.production/);
  assert.match(packageScript, /docker-compose\.production\.yml/);
  assert.match(packageScript, /build-production-image\.ps1/);
  assert.match(packageScript, /push-production-image\.ps1/);
  assert.match(packageScript, /package-production-offline\.ps1/);
  assert.match(packageScript, /load-production-image\.ps1/);
  assert.match(packageScript, /load-production-image\.sh/);
});

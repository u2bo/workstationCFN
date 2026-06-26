const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");

const source = fs.readFileSync(path.join(process.cwd(), "frontend", "src", "pages", "auth", "AuthCallbackPage.tsx"), "utf8");
const appSource = fs.readFileSync(path.join(process.cwd(), "frontend", "src", "App.tsx"), "utf8");

test("auth callback page exchanges identity login code for platform session", () => {
  assert.match(source, /URLSearchParams/);
  assert.match(source, /apiClient\.exchangeIdentityLogin/);
  assert.match(source, /setSession/);
  assert.match(source, /#\/dashboard/);
  assert.match(source, /#\/login/);
});

test("app exposes auth callback as a public route", () => {
  assert.match(appSource, /AuthCallbackPage/);
  assert.match(appSource, /#\/auth\/callback/);
});

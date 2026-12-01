#!/usr/bin/env node
const fs = require("node:fs");
const dotenv = require("dotenv");

const [fixture, baseEnvPath] = process.argv.slice(2);
if (!fixture || !baseEnvPath) {
  process.stderr.write("usage: node runner.cjs <fixture-file> <base-env.json>\n");
  process.exit(2);
}

const base = JSON.parse(fs.readFileSync(baseEnvPath, "utf8"));
for (const k of Object.keys(process.env)) delete process.env[k];
Object.assign(process.env, base);

const src = fs.readFileSync(fixture);
let out;
try {
  const parsed = dotenv.parse(src);
  const values = {};
  for (const [k, v] of Object.entries(parsed)) {
    values[k] = v === "" ? { state: "empty", value: "" } : { state: "string", value: v };
  }
  out = { accepted: true, values };
} catch (err) {
  out = { accepted: false, error: String((err && err.message) || err), values: {} };
}
process.stdout.write(JSON.stringify(out) + "\n");

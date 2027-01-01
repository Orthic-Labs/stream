#!/usr/bin/env node
// Compares two stream-server binaries (librqbit and Go) on the same torrents through the sidecar protocol.
//
//   node compare.mjs --rust <bin> --go <bin> [--torrents list.json] [--runs 3] [--seconds 60] [--out results.json]
//
// The default torrents are Blender Foundation open movies (Creative Commons). Only measure torrents you may
// legally download. Each run starts the binary with an empty cache, and the engines take turns going first.
import { spawn, execFileSync } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import http from "node:http";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { createInterface } from "node:readline";

const argv = process.argv.slice(2);
const args = {};
for (let i = 0; i < argv.length; i += 2) args[argv[i].replace(/^--/, "")] = argv[i + 1];
if (!args.rust || !args.go) {
  console.error("usage: node compare.mjs --rust <bin> --go <bin> [--torrents list.json] [--runs 3] [--seconds 60] [--out f]");
  process.exit(2);
}
const runs = Number(args.runs ?? 3);
const seconds = Number(args.seconds ?? 60);
const TRACKERS = [
  "udp://tracker.opentrackr.org:1337/announce",
  "udp://open.stealth.si:80/announce",
  "udp://exodus.desync.com:6969/announce",
];
const torrents = args.torrents
  ? JSON.parse(readFileSync(args.torrents, "utf8"))
  : [
      { name: "Big Buck Bunny", infoHash: "dd8255ecdc7ca55fb0bbf81323d87062db1f6d1c", trackers: TRACKERS },
      { name: "Sintel", infoHash: "08ada5a7a6183aae1e09d831df6748d566095a10", trackers: TRACKERS },
    ];

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

function residentBytes(pid) {
  if (process.platform === "win32") {
    const out = execFileSync("powershell", ["-NoProfile", "-Command", `(Get-Process -Id ${pid}).WorkingSet64`]);
    return Number(String(out).trim());
  }
  return Number(String(execFileSync("ps", ["-o", "rss=", "-p", String(pid)])).trim()) * 1024;
}

function start(binary, cacheDir) {
  const child = spawn(resolve(binary), ["--cache-dir", cacheDir], { stdio: ["pipe", "pipe", "ignore"] });
  const waiting = new Map();
  let ready;
  let failed;
  const port = new Promise((res, rej) => {
    ready = res;
    failed = rej;
  });
  const end = (reason) => {
    failed(new Error(reason));
    for (const answer of waiting.values()) answer({ error: { code: "exited", message: reason } });
    waiting.clear();
  };
  child.once("error", (e) => end(e.message));
  child.once("exit", (code) => end(`exited ${code}`));
  createInterface({ input: child.stdout }).on("line", (line) => {
    const v = JSON.parse(line);
    if (v.ready) ready(v.port);
    else {
      waiting.get(v.id)?.(v);
      waiting.delete(v.id);
    }
  });
  let next = 1;
  const ask = (request) =>
    new Promise((res) => {
      const id = next++;
      waiting.set(id, res);
      child.stdin.write(JSON.stringify({ ...request, id }) + "\n");
    });
  const stop = () =>
    new Promise((res) => {
      if (child.exitCode !== null || child.pid === undefined) return res();
      const kill = setTimeout(() => child.kill("SIGKILL"), 15000);
      child.once("exit", () => {
        clearTimeout(kill);
        res();
      });
      child.stdin.end();
    });
  return { child, port, ask, stop };
}

// Milliseconds to the first byte and to the first MiB of a ranged read; the connection is dropped after.
function timedRead(url, from) {
  return new Promise((res, rej) => {
    const started = performance.now();
    let first;
    let got = 0;
    const req = http.get(url, { agent: false, headers: { Range: `bytes=${from}-` } }, (response) => {
      if (response.statusCode !== 206) return rej(new Error(`status ${response.statusCode}`));
      response.on("data", (chunk) => {
        first ??= performance.now() - started;
        got += chunk.length;
        if (got >= 1 << 20) {
          res({ firstByteMs: first, firstMiBMs: performance.now() - started });
          req.destroy();
        }
      });
      response.on("end", () => rej(new Error("ended early")));
    });
    req.setTimeout(180000, () => req.destroy(new Error("stalled")));
    req.on("error", rej);
  });
}

// Reads at a playback-like rate and samples resident memory once a second; the median of the second half.
async function steadyMemory(url, pid) {
  const rate = 2.5 * 1024 * 1024;
  const started = performance.now();
  let got = 0;
  let paused;
  const req = http.get(url, { agent: false }, (response) => {
    response.on("error", () => {});
    response.on("data", (chunk) => {
      got += chunk.length;
      const ahead = (got / rate) * 1000 - (performance.now() - started);
      if (ahead > 0) {
        response.pause();
        paused = setTimeout(() => response.resume(), ahead);
      }
    });
  });
  req.on("error", () => {});
  const samples = [];
  for (let i = 0; i < seconds; i++) {
    await sleep(1000);
    samples.push(residentBytes(pid));
  }
  clearTimeout(paused);
  req.destroy();
  const tail = samples.slice(Math.floor(samples.length / 2)).sort((a, b) => a - b);
  return { steadyBytes: tail[Math.floor(tail.length / 2)], peakBytes: Math.max(...samples), bytesRead: got };
}

async function measure(engine, binary, torrent) {
  const cache = mkdtempSync(join(tmpdir(), `stream-measure-${engine}-`));
  const server = start(binary, cache);
  try {
    const port = await server.port;
    const asked = performance.now();
    const answer = await server.ask({
      cmd: "open",
      infoHash: torrent.infoHash,
      fileIdx: torrent.fileIdx ?? null,
      trackers: torrent.trackers ?? [],
    });
    const metadataMs = performance.now() - asked;
    if (answer.error) return { error: `${answer.error.code}: ${answer.error.message}` };
    const url = `http://127.0.0.1:${port}/s/${answer.ok.lease}`;
    const { length } = answer.ok;
    const first = await timedRead(url, 0);
    const seeks = [];
    for (const at of [0.5, 0.25, 0.9, 0.7]) seeks.push({ at, ...(await timedRead(url, Math.floor(length * at))) });
    const memory = await steadyMemory(url, server.child.pid);
    return { metadataMs, length, start: first, seeks, ...memory };
  } catch (error) {
    return { error: String(error.message ?? error) };
  } finally {
    await server.stop();
    rmSync(cache, { recursive: true, force: true, maxRetries: 10 });
  }
}

const median = (values) => {
  const v = values.filter(Number.isFinite).sort((a, b) => a - b);
  return v.length ? Math.round(v[Math.floor(v.length / 2)]) : null;
};

const results = [];
for (let run = 0; run < runs; run++) {
  for (const torrent of torrents) {
    const order = run % 2 ? ["go", "rust"] : ["rust", "go"];
    for (const engine of order) {
      const result = { run, torrent: torrent.name, engine, ...(await measure(engine, args[engine], torrent)) };
      results.push(result);
      console.log(JSON.stringify(result));
    }
  }
}
const summary = torrents.flatMap((torrent) =>
  ["rust", "go"].map((engine) => {
    const ok = results.filter((r) => r.torrent === torrent.name && r.engine === engine && !r.error);
    return {
      torrent: torrent.name,
      engine,
      okRuns: ok.length,
      metadataMs: median(ok.map((r) => r.metadataMs)),
      firstByteMs: median(ok.map((r) => r.start.firstByteMs)),
      seekFirstByteMs: median(ok.flatMap((r) => r.seeks.map((s) => s.firstByteMs))),
      seekFirstMiBMs: median(ok.flatMap((r) => r.seeks.map((s) => s.firstMiBMs))),
      steadyMiB: median(ok.map((r) => r.steadyBytes / 2 ** 20)),
    };
  }),
);
console.table(summary);
if (args.out) writeFileSync(args.out, JSON.stringify({ results, summary }, null, 2));

import { execFileSync } from "node:child_process";
import {
  mkdirSync,
  readFileSync,
  readdirSync,
  unlinkSync,
  writeFileSync,
} from "node:fs";
import { homedir } from "node:os";
import { join } from "node:path";

// A local record distinguishes builds on this computer from transferred images.
const dir = join(homedir(), ".witchup", "hub-builds");
const docker = (...args) =>
  execFileSync("docker", args, { encoding: "utf8" }).trim();
const { IMAGE, REVISION, RUN_ID } = process.env;
const pid = Number(process.env.BUILD_PID);
if (!Number.isSafeInteger(pid) || pid <= 0) throw Error("Invalid build PID");
process.kill(pid, 0);
const file = (run) => join(dir, run + ".json");
const valid = (run) => /^tmp\.[a-zA-Z0-9]+$/.test(run);
if (
  !valid(RUN_ID) ||
  !/^witchup:[\w.-]+$/.test(IMAGE) ||
  !/^[a-f0-9]{40}$/.test(REVISION)
)
  throw Error("Invalid build identity");
if (
  process.env.DOCKER_HOST ||
  !/^(npipe|unix):/.test(
    docker("context", "inspect", "--format", "{{.Endpoints.docker.Host}}"),
  )
)
  throw Error("Local Docker only");
mkdirSync(dir, { recursive: true, mode: 0o700 });

function finish(run, record) {
  const { image, revision } = record;
  if (!/^witchup:[\w.-]+$/.test(image) || !/^[a-f0-9]{40}$/.test(revision))
    throw Error("Invalid build record");
  const filters = [
    "--filter",
    "label=witchup.product=hub",
    "--filter",
    "label=witchup.temporary=true",
    "--filter",
    "label=witchup.run=" + run,
  ];
  const probes = docker(
    "ps",
    "-aq",
    "--no-trunc",
    ...filters,
    "--filter",
    "label=witchup.purpose=smoke",
  );
  for (const id of probes.split("\n").filter(Boolean)) docker("rm", "-fv", id);
  const tags = docker(
    "image",
    "ls",
    ...filters,
    "--filter",
    "label=witchup.purpose=release",
    "--format",
    "{{.Repository}}:{{.Tag}}",
  );
  if (tags.split("\n").includes(image)) {
    const id = docker("image", "inspect", "--format", "{{.Id}}", image);
    execFileSync("sh", ["deploy/pi/finish-image.sh"], {
      stdio: "inherit",
      env: {
        ...process.env,
        IMAGE: image,
        EXPECTED_ID: id,
        REVISION: revision,
        RUN_ID: run,
      },
    });
  }
  unlinkSync(file(run));
}

if (process.argv[2] === "begin") {
  for (const name of readdirSync(dir)) {
    const run = name.replace(/\.json$/, "");
    if (!name.endsWith(".json") || !valid(run)) continue;
    try {
      const record = JSON.parse(readFileSync(file(run), "utf8"));
      if (!Number.isSafeInteger(record.pid) || record.pid <= 0) continue;
      try {
        process.kill(record.pid, 0);
        continue;
      } catch (err) {
        if (err.code !== "ESRCH") continue;
      }
      finish(run, record);
    } catch (e) {
      if (e.code !== "ENOENT")
        console.warn("Deferred cleanup for", run, e.message);
    }
  }
  if (docker("image", "ls", "--format", "{{.Repository}}:{{.Tag}}", IMAGE))
    throw Error("Tag in use");
  writeFileSync(
    file(RUN_ID),
    JSON.stringify({ pid, image: IMAGE, revision: REVISION }),
    { flag: "wx", mode: 0o600 },
  );
} else if (process.argv[2] === "finish") {
  const record = JSON.parse(readFileSync(file(RUN_ID), "utf8"));
  if (
    record.pid !== pid ||
    record.image !== IMAGE ||
    record.revision !== REVISION
  )
    throw Error("Another build owns this run");
  finish(RUN_ID, record);
} else throw Error("Expected begin or finish");

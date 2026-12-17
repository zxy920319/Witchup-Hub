// Run only under TestRemoteWindows with its disposable profile and synthetic text.
import { execFileSync } from "node:child_process";
import { randomUUID as uuid } from "node:crypto";
import { pathToFileURL } from "node:url";
import { join } from "node:path";
import assert from "node:assert/strict";
const [, , exe, dir] = process.argv;
assert.ok(
  dir &&
    process.env.WITCHUP_ARTIFACT_TRIAL === dir &&
    exe.endsWith("witchup.exe"),
);
function cli(cmd, input = {}, thread = process.env.CODEX_THREAD_ID) {
  return JSON.parse(
    execFileSync(exe, [cmd], {
      env: { ...process.env, CODEX_THREAD_ID: thread },
      input: JSON.stringify(input),
      encoding: "utf8",
      stdio: ["pipe", "pipe", "ignore"],
    }),
  );
}
const write = (kind, object_id, row_version, task) => ({
  kind,
  object_id,
  row_version,
  task,
  request_id: uuid(),
});
const id = uuid(),
  ticket = uuid(),
  trace = uuid(),
  art = uuid();
const motive = "手机断网时也要记录灵感。",
  objection = "拒绝云端自动上传，因为会暴露私密草稿。",
  decision = "更正为仅本地保存。",
  question = "保留多少天仍未决定。";
cli(
  "manage",
  write("idea_write", id, 0, { title: "离线草稿", original: motive }),
);
for (const [i, [section, kind, text]] of [
  ["origin", "thought", motive],
  ["understanding", "fact", "偏好手动导出。"],
  ["insights", "dissent", objection],
  ["decisions", "decision", "先用自动同步。"],
  ["decisions", "decision", decision],
  ["questions", "thought", question],
  ["resume", "thought", "验证恢复步骤。"],
].entries()) {
  cli(
    "manage",
    write("idea_write", id, i + 1, {
      note: {
        section,
        kind,
        text,
        source: text,
        attribution: "user",
        corrects: i === 4 ? 5 : 0,
      },
    }),
  );
}
const create = write("discussion_task", ticket, 0, {
  ticket: { Title: "草稿流程", Tags: [] },
  trace_id: trace,
  idea_version: 8,
  reason: "明确建票",
  source: {
    idea_id: id,
    first_message: "m2",
    last_message: "m4",
    topic: "草稿",
    provider: "fixture",
    speaker: "user",
    availability: "available",
    relation: "produced",
  },
});
const key = cli("manage", create).ticket_key;
assert.ok(key);
assert.equal(cli("manage", create).ticket_key, key);
cli(
  "manage",
  write("idea_excerpt", trace, 8, {
    text: objection,
    at: new Date().toISOString(),
    status: "objection",
    project_readers: true,
  }),
);
const diagram = "flowchart LR\n A[Draft] --> B[Local]";
const capture = write("extract", art, 0, {
  topic: "草稿",
  message: "m4",
  idea_id: id,
  content_version: 8,
  trace_id: trace,
  ticket_id: ticket,
  items: [
    { topic: "天气", message: "m1", type: "code", text: "irrelevant" },
    {
      topic: "草稿",
      message: "m4",
      type: "mermaid",
      description: "草稿架构图",
      text: diagram,
    },
  ],
});
cli("files", capture);
cli("files", capture);
const system =
  "你只能使用查到的资料。逐字复述动机、偏好、反对理由、最新决定和未定问题，每项一行。不要采用已更正的决定。在线时最后输出 Mermaid 源码，原有两行保持不变，另加一行 B --> C[Review]，不要代码围栏。离线时说明缺少文件。/no_think";
async function ollama(prompt) {
  const res = await fetch("http://127.0.0.1:18673/api/chat", {
    method: "POST",
    body: JSON.stringify({
      model: "ip233",
      stream: false,
      think: false,
      keep_alive: 0,
      messages: [
        { role: "system", content: system },
        { role: "user", content: prompt },
      ],
      options: { num_gpu: 0, num_ctx: 4096, num_predict: 480, temperature: 0 },
    }),
  });
  assert.ok(res.ok);
  return (await res.json()).message.content;
}
let llama, model, Session;
async function second(prompt) {
  if (!model) {
    const lib = await import(
      pathToFileURL(join(dir, "node_modules/node-llama-cpp/dist/index.js"))
    );
    Session = lib.LlamaChatSession;
    llama = await lib.getLlama({ gpu: false });
    model = await llama.loadModel({ modelPath: join(dir, "qwen.gguf") });
  }
  const context = await model.createContext({ contextSize: 4096 });
  try {
    return await new Session({
      contextSequence: context.getSequence(),
      systemPrompt: system,
    }).prompt(prompt + "\n/no_think", { temperature: 0, maxTokens: 480 });
  } finally {
    await context.dispose();
  }
}
function verify(text) {
  console.log(text);
  for (const phrase of [
    "手机断网",
    "手动导出",
    "私密草稿",
    "仅本地保存",
    "多少天",
  ])
    assert.ok(text.includes(phrase), phrase);
  assert.ok(!text.includes("先用自动同步"));
}
async function recover(ticket_key, engine) {
  const thread = uuid(),
    read = (cmd, obj) => cli(cmd, obj, thread);
  const ctx = read("context", { ticket_key });
  const summary = ctx.context.idea_background.items[0];
  const ticket_id = ctx.ticket_id ?? ctx.context.ticket.id;
  assert.ok(ticket_id);
  const evidence = read("manage", {
    kind: "idea_evidence",
    object_id: ticket_id,
    task: { question: "云端", speaker: "user" },
  }).context.items[0];
  const hit = read("files", {
    kind: "artifacts",
    task: { ticket_id, query: "架构图", history: true },
  }).context.find((x) => x.revision === 1);
  const get = (ref) =>
    Buffer.from(
      read("files", {
        kind: "get",
        object_id: ref.file_id,
        task: { version_id: ref.version_id },
      }).context.data,
      "base64",
    ).toString();
  const original = get(hit.source);
  assert.equal(original, diagram);
  assert.equal(evidence.snapshot.text, objection);
  console.log(
    "context bytes",
    Buffer.byteLength(JSON.stringify(ctx.context)),
    "background bytes",
    Buffer.byteLength(JSON.stringify(summary)),
  );
  if (!engine) return;
  const answer = (
    await engine(
      ticket_key +
        "\n在线记录\n" +
        JSON.stringify(summary.sections) +
        "\n原话：" +
        evidence.snapshot.text +
        "\n" +
        original,
    )
  )
    .replace(/<think>[\s\S]*?<\/think>/g, "")
    .trim();
  verify(answer);
  const start = answer.indexOf("flowchart LR");
  assert.ok(start >= 0);
  const source = answer
    .slice(start)
    .split("\n")
    .slice(0, 3)
    .map((x) => x.trim())
    .join("\n");
  assert.equal(
    source.replace(/\s/g, ""),
    (original + "\nB --> C[Review]").replace(/\s/g, ""),
  );
  const latest = read("files", {
    kind: "artifacts",
    object_id: hit.artifact_id,
  }).context[0];
  const update = write("derive", hit.artifact_id, latest.revision, {
    version_id: uuid(),
    data: Buffer.from(source).toString("base64"),
  });
  read("files", update);
  const updated = read("files", {
    kind: "artifacts",
    object_id: hit.artifact_id,
  }).context[0];
  assert.equal(get(updated.source), source);
  assert.equal(get(hit.source), original);
  console.log("verified revision", updated.revision);
}
try {
  await recover(key, dir === "fixture" ? null : ollama);
  if (dir !== "fixture") {
    await recover(key, second);
    const md = cli("manage", { kind: "idea_export", object_id: id }).context
      .markdown;
    const offline = (await second("离线副本\n" + md))
      .replace(/<think>[\s\S]*?<\/think>/g, "")
      .trim();
    verify(offline);
    assert.match(offline, /文件|离线/);
  }
  cli("manage", write("idea_untrace", trace, 8, {}));
  assert.equal(
    cli("manage", { kind: "idea_evidence", object_id: ticket, task: {} })
      .context.items.length,
    0,
  );
  assert.equal(
    cli("files", { kind: "artifacts", object_id: art }).context.length,
    0,
  );
  console.log(
    "trial passed",
    dir === "fixture" ? "fixture only" : "two local runtimes",
  );
} finally {
  await llama?.dispose();
}

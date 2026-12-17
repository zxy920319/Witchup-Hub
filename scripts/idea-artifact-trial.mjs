// Run only under TestRemoteWindows with its disposable profile and synthetic text.
import { createInterface } from "node:readline";
import { writeFileSync, readFileSync, unlinkSync, existsSync } from "node:fs";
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
let transcript;
let diagram = "flowchart LR\n A[Draft] --> B[Local]";
if (dir !== "fixture") {
  transcript = join(dir, uuid() + ".json");
  const turns = [
    {
      role: "user",
      content: "天气不错。" + motive + "偏好手动导出。先用自动同步。",
    },
    { role: "user", content: objection + decision + question },
    {
      role: "user",
      content:
        "生成两行 Mermaid，第一行 flowchart LR，第二行 A[Draft] --> B[Local]，只输出两行，不要围栏。",
    },
  ];
  const response = await fetch("http://127.0.0.1:18673/api/chat", {
    method: "POST",
    body: JSON.stringify({
      model: "ip233",
      stream: false,
      think: false,
      keep_alive: 0,
      messages: turns,
      options: { num_gpu: 0, num_ctx: 4096, num_predict: 120, temperature: 0 },
    }),
  });
  const reply = (await response.json()).message;
  writeFileSync(transcript, JSON.stringify([...turns, reply]), { flag: "wx" });
  diagram = JSON.parse(readFileSync(transcript, "utf8"))
    .at(-1)
    .content.trim()
    .replace(/^\x60{3}mermaid\s*|\x60{3}$/g, "")
    .trim();
  assert.match(diagram, /^flowchart LR\n\s*A\[Draft\] --> B\[Local\]$/);
}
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
if (transcript) {
  unlinkSync(transcript);
  assert.equal(existsSync(transcript), false);
  console.log("A generated diagram and local transcript removed");
}
const pipe = createInterface({ input: process.stdin });
console.log("restart fixture");
for await (const line of pipe) {
  assert.equal(line, "ready");
  break;
}
pipe.close();
assert.ok(
  cli("manage", {
    kind: "idea_search",
    task: { query: "离线草稿" },
  }).context.items.some((x) => x.id === id),
);
const system =
  "你只能使用查到的资料。逐字复制每个字段冒号后完整的中文句子，按以下键名逐字复述五项内容，每项一行：动机只取 origin，偏好只取 understanding，反对理由只取 insights，最新决定只取 decisions，未定问题只取 questions。不要采用已更正的决定。离线时说明缺少文件。/no_think";
async function ollama(prompt, instruction = system) {
  const res = await fetch("http://127.0.0.1:18673/api/chat", {
    method: "POST",
    body: JSON.stringify({
      model: "ip233",
      stream: false,
      think: false,
      keep_alive: 0,
      messages: [
        { role: "system", content: instruction },
        { role: "user", content: prompt },
      ],
      options: { num_gpu: 0, num_ctx: 4096, num_predict: 480, temperature: 0 },
    }),
  });
  assert.ok(res.ok);
  return (await res.json()).message.content;
}
let llama, model, Session;
async function second(prompt, instruction = system) {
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
      systemPrompt: instruction,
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
  for (const sentence of [
    motive,
    "偏好手动导出。",
    objection,
    decision,
    question,
  ])
    assert.ok(text.includes(sentence), sentence);
  assert.ok(!text.includes("先用自动同步"));
}
const sessions = new Set([cli("status").session_id]);
async function recover(ticket_key, engine) {
  const thread = uuid(),
    read = (cmd, obj) => cli(cmd, obj, thread);
  const ctx = read("context", { ticket_key });
  assert.ok(ctx.session_id && !sessions.has(ctx.session_id));
  sessions.add(ctx.session_id);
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
        [
          "origin",
          "understanding",
          "insights",
          "decisions",
          "questions",
          "resume",
        ]
          .map(
            (k) =>
              k +
              ": " +
              summary.sections[k]
                .map((line) => line.replace(/^[a-z]+ · /, ""))
                .join(" "),
          )
          .join("\n") +
        "\n原话：" +
        evidence.snapshot.text +
        "\n" +
        original,
    )
  )
    .replace(/<think>[\s\S]*?<\/think>/g, "")
    .trim();
  verify(answer);
  const edited = (
    await engine(
      original + "\n\n请在图末尾增加 Review 步骤。",
      "You edit Mermaid graphs. Return one JSON patch only, with keys from, to, label. Read the source and use the ID of the last node as from. Use the next unused uppercase letter as to and the requested English name as label. No markdown. /no_think",
    )
  )
    .replace(/<think>[\s\S]*?<\/think>/g, "")
    .trim();
  console.log(edited);
  const patch = JSON.parse(edited.replace(/^\x60{3}json|\x60{3}$/g, "").trim());
  assert.deepEqual(patch, { from: "B", to: "C", label: "Review" });
  const source =
    original + "\n" + patch.from + " --> " + patch.to + "[" + patch.label + "]";
  assert.match(
    source,
    /^flowchart LR[ \t]*\n\s*A\[Draft\]\s*-->\s*B\[Local\](?:[ \t]*\n\s*B)?\s*-->\s*C\[Review\]$/,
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
    const offline = (
      await second(
        "离线副本\n" +
          md +
          "\n请按要求回答，最后单独列第六项：这份离线副本是否包含源文件？请引用成果下方的离线限制。",
        system.replace(
          "离线时说明缺少文件。",
          "必须回答最后一项关于文件的问题。",
        ),
      )
    )
      .replace(/<think>[\s\S]*?<\/think>/g, "")
      .trim();
    verify(offline);
    assert.match(
      offline,
      /文件.{0,8}否|不包?含.{0,6}文件|没有.{0,6}文件|缺少.{0,6}文件/,
    );
  }
  const portable = cli("manage", { kind: "idea_portable", object_id: id })
    .context.markdown;
  const archive = JSON.parse(portable.split("\n").slice(3, -2).join("\n"));
  assert.equal(archive.versions.length, 8);
  assert.equal(archive.versions.at(-1).context.length, 6);
  assert.equal(
    archive.versions.at(-1).context.find((n) => n.kind === "decision").corrects,
    5,
  );
  assert.equal(archive.artifacts.length, dir === "fixture" ? 1 : 3);
  assert.ok(
    archive.artifacts.every(
      (item) => item.trace_id === trace && item.source.version_id,
    ),
  );
  assert.ok(!portable.includes("project_readers"));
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

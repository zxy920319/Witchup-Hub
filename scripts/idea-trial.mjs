// Opt-in disposable fixture only. No raw CLI receipts or profile data are printed.
import { execFileSync } from "node:child_process";
import { randomUUID } from "node:crypto";
import { pathToFileURL } from "node:url";
import { join } from "node:path";
import { strict as assert } from "node:assert";
const [, , exe, dir] = process.argv;
if (!process.env.WITCHUP_IDEA_TRIAL || !exe.endsWith("witchup.exe"))
  throw Error("requires disposable test");
function cli(kind, fields) {
  const r = JSON.parse(
    execFileSync(exe, ["manage"], {
      input: JSON.stringify({ kind, ...fields }),
      stdio: ["pipe", "pipe", "ignore"],
      encoding: "utf8",
    }),
  );
  return r.context;
}
const id = randomUUID();
const write = (version, task) =>
  cli("idea_write", {
    object_id: id,
    row_version: version,
    request_id: randomUUID(),
    task,
  });
let start = Date.now();
write(0, {
  title: "Idea Pocket",
  original: "换一个 AI 还能接着昨天的想法聊吗？",
});
const notes = [
  ["origin", "thought", "想跨 AI 保留动机、分歧和决定，避免重述。"],
  [
    "understanding",
    "fact",
    "个人网站靠持续反馈完成，全程零 Ticket。快速迭代后改变了原来的思路。",
  ],
  [
    "insights",
    "dissent",
    "我质疑是否需要把 Experiment 做成独立实体，这仍待讨论。",
  ],
  ["decisions", "decision", "先做最小可用版本 MVP，依据实际使用再调整。"],
  ["questions", "thought", "连续摘要会不会让上下文失真？"],
  ["resume", "thought", "下次讨论如何验证恢复质量，保留哪些依据。"],
];
for (const [i, [section, kind, text]] of notes.entries())
  write(i + 1, {
    note: {
      section,
      kind,
      text,
      attribution: "user",
      source: "脱敏讨论 A · " + text,
    },
  });
console.log("A ms", Date.now() - start);
const prompt = "继续聊 Idea Pocket";
const system =
  "你是想法续谈助手。先取回记录。严格逐项输出以下七行。前六行逐字引用对应区域的原文，每一区都必须读出，缺少则写未知，不改变语气。1 动机 origin。2 案例及变化 understanding，保留具体名称、数量及过程。3 争议 insights，质疑不是决定。4 用户决定 decisions。5 未决问题 questions。6 续谈点 resume。7 你的新建议，提出一项原记录中没有的可操作验证方法。不要把建议当作决定。/no_think";
const messages = [
  { role: "system", content: system },
  { role: "user", content: prompt },
];
async function chat(tools) {
  const res = await fetch("http://127.0.0.1:18673/api/chat", {
    method: "POST",
    body: JSON.stringify({
      model: "ip233",
      stream: false,
      think: false,
      keep_alive: 0,
      messages,
      tools,
      options: { num_gpu: 0, num_ctx: 4096, num_predict: 600, temperature: 0 },
    }),
  });
  if (!res.ok)
    throw Error(
      "local model HTTP " + res.status + " " + (await res.text()).slice(0, 200),
    );
  return (await res.json()).message;
}
start = Date.now();
const ask = await chat([
  {
    type: "function",
    function: {
      name: "find_idea",
      description: "根据名称从 Witchup 查询想法并读取最新简版。续谈时先调用。",
      parameters: {
        type: "object",
        properties: { query: { type: "string" } },
        required: ["query"],
      },
    },
  },
]);
const tool = ask.tool_calls?.[0]?.function;
assert.equal(tool?.name, "find_idea");
const hits = cli("idea_search", { task: { query: tool.arguments.query } });
assert.equal(hits.total, 1);
const object_id = hits.items[0].id;
assert.equal(object_id, id);
const brief = cli("idea_brief", { object_id });
messages.push(ask, {
  role: "tool",
  tool_name: "find_idea",
  content: JSON.stringify(brief),
});
const online = (await chat()).content
  .replace(/<think>[\s\S]*?<\/think>/g, "")
  .trim();
console.log("B ms", Date.now() - start, tool.arguments.query, online);
function coverage(text) {
  for (const re of [
    /AI/,
    /个人网站/,
    /零\s*Ticket/i,
    /迭代/,
    /Experiment/,
    /待讨论|未定|质疑/,
    /MVP/,
    /失真/,
    /恢复质量/,
    /建议/,
  ])
    assert.match(text, re);
  assert.doesNotMatch(text, /禁止.{0,15}Experiment|Experiment.{0,15}禁止/);
}
coverage(online);
assert.equal(
  process.env.WITCHUP_IDEA_SAVE_SUGGESTION,
  "1",
  "test write-back requires explicit opt-in",
);
const offline = cli("idea_export", { object_id, exact_revision: 7 }).markdown;
// The test driver explicitly requests saving the response as an AI suggestion.
write(7, {
  note: {
    section: "insights",
    kind: "suggestion",
    text: online,
    attribution: "AI B",
  },
});
assert.equal(cli("idea_get", { object_id }).context.at(-1).text, online);
assert.equal(
  cli("idea_version", { object_id, exact_revision: 7 }).context[3].source,
  "脱敏讨论 A · " + notes[3][2],
);
assert.equal(cli("idea_history", { object_id }).length, 8);
start = Date.now();
const { getLlama, LlamaChatSession } = await import(
  pathToFileURL(join(dir, "node_modules/node-llama-cpp/dist/index.js"))
);
const llama = await getLlama({ gpu: false });
const model = await llama.loadModel({ modelPath: join(dir, "qwen.gguf") });
const context = await model.createContext({ contextSize: 4096 });
const session = new LlamaChatSession({
  contextSequence: context.getSequence(),
  systemPrompt: system,
});
const result = await session.prompt(prompt + "\n\n" + offline + "\n/no_think", {
  temperature: 0,
  maxTokens: 650,
});
console.log(
  "Markdown ms",
  Date.now() - start,
  result.replace(/<think>[\s\S]*?<\/think>/g, "").trim(),
);
coverage(result.replace(/<think>[\s\S]*?<\/think>/g, ""));
assert.equal(cli("idea_get", { object_id }).version, 8);
await llama.dispose();

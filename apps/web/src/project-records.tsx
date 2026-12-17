import { FileLibrary } from "./file-library";
import {useLive} from "./live";
import { useState, useEffect } from "react";
import { t } from "./pwa-language";
type Entry = {
  id: string;
  title: string;
  kind: string;
  body: string;
  source: string;
  version: number;
};
type Data = {
  items: Entry[];
  tasks: { title: string; state: string; id: string }[];
};
const base = "/app/board/workspace";
export function ProjectRecords({
  project,
  csrf,
  disabled,
  reports,
}: {
  project: string;
  csrf: string;
  disabled: boolean;
  reports: { id: string; title: string; revision: number }[];
}) {
  const fresh = (): Entry => ({
    id: crypto.randomUUID(),
    title: "",
    kind: "reference",
    source: "",
    body: "",
    version: 0,
  });
  const [data, set] = useState<Data>({ items: [], tasks: [] }),
    [d, edit] = useState(fresh),
    [problem, warn] = useState(false),
    [busy, wait] = useState(false);
  async function load() {
    const res = await fetch(base + "/records/" + project, {
      cache: "no-store",
    });
    if (!res.ok) throw Error();
    set(await res.json());
  }
  useEffect(() => {
    load().catch(() => warn(true));
  }, [project]);
  useLive("projects", () => { void load().catch(() => warn(true)); }, busy);
  async function save() {
    wait(true);
    warn(false);
    try {
      const res = await fetch(base, {
        method: "POST",
        headers: { "X-CSRF-Token": csrf, "Content-Type": "application/json" },
        body: JSON.stringify({
          Project: project,
          Action: "record",
          ID: d.id,
          Kind: d.kind,
          Title: d.title,
          Body: d.body,
          Note: d.source,
          Version: d.version,
        }),
      });
      if (!res.ok) throw Error();
      edit(fresh());
      await load();
    } catch {
      warn(true);
    } finally {
      wait(false);
    }
  }
  const kinds: Record<string, string> = {
    reference: t("Reference", "资料"),
    attachment: t("Attachment", "附件"),
    tool: t("Tool", "工具"),
    candidate: t("Proposal", "复盘候选"),
    approved: t("Approved", "已采纳"),
    rejected: t("Rejected", "已拒绝"),
    action: t("Follow-up", "行动"),
  };
  return (
    <details>
      <summary>
        {t("Resources, tools and follow-ups", "资料、工具与复盘行动")}
      </summary>
      {!disabled && <FileLibrary csrf={csrf} project={project} />}
      {problem && (
        <p role="alert">
          {t(
            "Check the source, version and file size. Reload before retrying.",
            "请检查来源、版本和文件大小，刷新后重试。",
          )}
        </p>
      )}
      <fieldset disabled={disabled || busy}>
        {!d.version ? (
          <label>
            {t("Record type", "类别")}
            <select
              value={d.kind}
              onChange={(e) => edit({ ...fresh(), kind: e.target.value })}
            >
              {Object.keys(kinds)
                .slice(0, 4)
                .map((k) => (
                  <option key={k} value={k}>
                    {kinds[k]}
                  </option>
                ))}
            </select>
          </label>
        ) : (
          <strong>
            {kinds[d.kind]} · v{d.version + 1}
          </strong>
        )}
        <label>
          {t("Record name", "名称")}
          <input
            value={d.title}
            disabled={["approved", "rejected", "action"].includes(d.kind)}
            onChange={(e) => edit({ ...d, title: e.target.value })}
          />
        </label>
        {d.kind === "candidate" || d.kind === "action" ? (
          <label>
            {t("Link original", "关联原件")}
            <select
              value={d.source}
              onChange={(e) => edit({ ...d, source: e.target.value })}
            >
              <option value="">—</option>
              {d.kind === "action"
                ? data.tasks.map((a) => (
                    <option key={a.id} value={a.id}>
                      {a.title} · {a.state}
                    </option>
                  ))
                : reports.map((r) => (
                    <option
                      key={r.id + r.revision}
                      value={r.id + "@" + r.revision}
                    >
                      {r.title} · v{r.revision}
                    </option>
                  ))}
            </select>
          </label>
        ) : (
          <label>
            {t("Source or verification evidence", "来源或验证依据")}
            <input
              value={d.source}
              disabled={["approved", "rejected"].includes(d.kind)}
              onChange={(e) => edit({ ...d, source: e.target.value })}
            />
          </label>
        )}
        {d.kind === "attachment" ? (
          <label>
            {t("File up to 768 KiB", "文件上限 768 KiB")}
            <input
              key={d.id}
              type="file"
              onChange={async (e) => {
                const f = e.target.files?.[0];
                if (!f || !f.size || f.size > 786432) {
                  warn(true);
                  edit({ ...d, body: "" });
                  return;
                }
                wait(true);
                try {
                  const bytes = new Uint8Array(await f.arrayBuffer());
                  let s = "";
                  for (const v of bytes) s += String.fromCharCode(v);
                  edit({ ...d, title: d.title || f.name, body: btoa(s) });
                  warn(false);
                } catch {
                  warn(true);
                } finally {
                  wait(false);
                }
              }}
            />
          </label>
        ) : d.kind === "tool" ? (
          <label>
            {t("Readiness", "就绪情况")}
            <select
              value={d.body}
              onChange={(e) => edit({ ...d, body: e.target.value })}
            >
              <option value="">—</option>
              <option value="ready">{t("Ready", "已就绪")}</option>
              <option value="missing">{t("Missing", "缺失")}</option>
            </select>
          </label>
        ) : (
          <label>
            {t("Details or decision reason", "说明或决定理由")}
            <textarea
              value={d.body}
              onChange={(e) => edit({ ...d, body: e.target.value })}
            />
          </label>
        )}
        <button
          type="button"
          disabled={!d.title.trim() || !d.source.trim() || !d.body.trim()}
          onClick={save}
        >
          {t("Save record", "保存记录")}
        </button>
        <button type="button" onClick={() => edit(fresh())}>
          {t("Clear form", "清空表单")}
        </button>
      </fieldset>
      {data.items.map((r, i) => {
        const task = data.tasks.find((a) => a.id === r.source);
        const latest = data.items.findIndex((a) => a.id === r.id) === i;
        return (
          <details key={r.id + r.version}>
            <summary>
              {r.title} · {kinds[r.kind]} · v{r.version}
            </summary>
            <p>{task ? task.title + " · " + task.state : r.source}</p>
            {r.kind === "attachment" ? (
              <a
                download={r.title}
                href={"data:application/octet-stream;base64," + r.body}
              >
                {t("Download file", "下载文件")}
              </a>
            ) : (
              <p>{r.body}</p>
            )}
            {latest &&
              !disabled &&
              !busy &&
              (r.kind === "candidate"
                ? ["approved", "rejected"]
                : r.kind === "approved"
                  ? ["action"]
                  : ["tool", "reference", "attachment"].includes(r.kind)
                    ? [r.kind]
                    : []
              ).map((k) => (
                <button
                  type="button"
                  key={k}
                  onClick={() =>
                    edit({
                      ...r,
                      kind: k,
                      source: k === "action" ? "" : r.source,
                      body: k === r.kind && k !== "attachment" ? r.body : "",
                    })
                  }
                >
                  {k === r.kind ? t("New revision", "新增版本") : kinds[k]}
                </button>
              ))}
          </details>
        );
      })}
    </details>
  );
}

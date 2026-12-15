import { useEffect, useState } from "react";
import { publicationDiff } from "./document-model.js";
import { t } from "./pwa-language";
type Charter = {
  slot: string;
  version: number;
  document_id: string;
  source_project: string;
  title: string;
  body: string;
  reason: string;
  revision: number;
};
type Doc = {
  id: string;
  title: string;
  published: number;
  revisions: { revision: number; body: string }[];
};
type Overview = {
  Principles: Charter[];
  Repository: {
    name?: string;
    branch?: string;
    success?: string;
    retry?: number;
    deferred?: number;
  };
};
const base = "/app/board/workspace";
async function get<T>(path: string): Promise<T> {
  const res = await fetch(base + path, {
    cache: "no-store",
    redirect: "error",
  });
  if (!res.ok) throw Error();
  return res.json();
}
export function ProjectCharter({
  project,
  projects,
  csrf,
}: {
  project: string;
  projects: { id: string; name: string; archived: boolean }[];
  csrf: string;
}) {
  const [overview, set] = useState<Overview>();
  const [source, pick] = useState(project);
  const [docs, list] = useState<Doc[]>([]);
  const [candidate, select] = useState<Doc>();
  const [failed, fail] = useState(false);
  const [busy, wait] = useState(false);
  const [reason, write] = useState("");
  const slot = source === project ? "local" : "inherited";
  const current = overview?.Principles.find((x) => x.slot === slot);
  const body =
    candidate?.revisions.find((v) => v.revision === candidate.published)
      ?.body || "";
  const diff = publicationDiff(current?.body || "", body);
  useEffect(() => {
    let alive = true;
    get<Overview>("/overview/" + project)
      .then((v) => {
        if (alive) set(v);
      })
      .catch(() => fail(true));
    return () => {
      alive = false;
    };
  }, [project]);
  useEffect(() => {
    let alive = true;
    list([]);
    select(undefined);
    get<Doc[]>("/specs/" + source)
      .then((rows) => {
        if (alive) list(rows);
      })
      .catch(() => fail(true));
    return () => {
      alive = false;
    };
  }, [source]);
  async function adopt() {
    if (!candidate || !body || busy || !overview) return;
    wait(true);
    fail(false);
    try {
      const res = await fetch(base, {
        method: "POST",
        cache: "no-store",
        redirect: "error",
        headers: { "X-CSRF-Token": csrf, "Content-Type": "application/json" },
        body: JSON.stringify({
          Action: "charter",
          Project: project,
          ID: crypto.randomUUID(),
          Version: current?.version || 0,
          Body: JSON.stringify({
            Project: source,
            Doc: candidate.id,
            Revision: candidate.published,
          }),
          Note: reason,
        }),
      });
      if (!res.ok) throw Error();
      set(await get<Overview>("/overview/" + project));
      select(undefined);
      write("");
    } catch {
      fail(true);
    } finally {
      wait(false);
    }
  }
  return (
    <details>
      <summary>
        {t("Charter & sync", "项目宪章与同步")} ·{" "}
        {overview?.Principles.length ?? "…"}
      </summary>
      {failed && (
        <p role="alert">{t("Refresh before retrying", "请刷新核对后重试")}</p>
      )}
      {overview?.Repository.name && (
        <p>
          {overview.Repository.name} · {overview.Repository.branch} ·{" "}
          {overview.Repository.success || t("Not reconciled", "尚未对账")} ·{" "}
          {t("Pending", "待处理")} {overview.Repository.retry} · {t("Deferred", "暂缓重试")} {overview.Repository.deferred ?? 0}
        </p>
      )}
      {overview?.Principles.map((x) => (
        <details key={x.slot}>
          <summary>
            {x.slot === "local" ? t("Local", "本项目") : t("Inherited", "继承")}{" "}
            · {projects.find((y) => y.id === x.source_project)?.name} ·{" "}
            {x.title} v{x.revision}
          </summary>
          <small>
            {x.reason} · {x.document_id}
          </small>
          <pre>{x.body}</pre>
        </details>
      ))}
      <label>
        {t("Source project", "宪章来源项目")}
        <select
          disabled={busy}
          value={source}
          onChange={(e) => pick(e.target.value)}
        >
          {projects
            .filter((x) => !x.archived)
            .map((x) => (
              <option key={x.id} value={x.id}>
                {x.name}
              </option>
            ))}
        </select>
      </label>
      <label>
        {t("Published spec", "已发布规格")}
        <select
          disabled={busy}
          value={candidate?.id || ""}
          onChange={async (e) => {
            const id = e.target.value;
            select(undefined);
            if (!id) return;
            wait(true);
            try {
              const [d] = await get<Doc[]>("/" + source + "/" + id);
              select(d);
            } catch {
              fail(true);
            } finally {
              wait(false);
            }
          }}
        >
          <option value="">—</option>
          {docs.map((x) => (
            <option key={x.id} value={x.id}>
              {x.title} v{x.published}
            </option>
          ))}
        </select>
      </label>
      {body && (
        <>
          <pre>
            <del>{diff.removed.join("\n")}</del>
            {"\n"}
            <ins>{diff.added.join("\n")}</ins>
          </pre>
          <label>
            {t(
              "Reason for sharing this revision with project readers",
              "向本项目读者共享此版本的理由",
            )}
            <input value={reason} onChange={(e) => write(e.target.value)} />
          </label>
          <button
            disabled={busy || !reason.trim() || !overview}
            onClick={adopt}
          >
            {t("Adopt this revision", "采用此版本")}
          </button>
        </>
      )}
    </details>
  );
}

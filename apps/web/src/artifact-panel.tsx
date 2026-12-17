import { useEffect, useState } from "react";
import { files, fetchBlob, type FileKey } from "./file-library";
import { t } from "./pwa-language";

type Props = { csrf: string; project: string; idea?: string; ticket?: string };
type Artifact = {
  artifact_id: string;
  revision: number;
  idea_id: string;
  content_version: number;
  description: string;
  type: string;
  trace_id?: string;
  source?: FileKey;
  preview?: FileKey;
  config?: FileKey;
  missing?: string;
};
export function Artifacts(p: Props) {
  const [open, toggle] = useState(false);
  return (
    <details
      className="file-library"
      onToggle={(e) => toggle(e.currentTarget.open)}
    >
      <summary>{t("Editable artifacts", "可编辑成果")}</summary>
      {open &&
        (p.project ? (
          <Results key={p.project + p.idea + p.ticket} {...p} />
        ) : (
          <p>
            {t(
              "Choose the reference project to view files.",
              "请在关联中选择引用项目以查看文件。",
            )}
          </p>
        ))}
    </details>
  );
}
function Results(p: Props) {
  const [items, set] = useState<Artifact[]>([]),
    [query, search] = useState(""),
    [offset, page] = useState(0),
    [history, include] = useState(false),
    [revision, reload] = useState(0),
    [failed, fail] = useState(false);
  useEffect(() => {
    let live = true;
    set([]);
    fail(false);
    files<Artifact[]>(
      p,
      "artifacts",
      undefined,
      { idea_id: p.idea, ticket_id: p.ticket, query, history },
      offset,
    )
      .then((rows) => {
        if (live) set(rows);
      })
      .catch(() => {
        if (live) fail(true);
      });
    return () => {
      live = false;
    };
  }, [revision, p.project, p.csrf, p.idea, p.ticket, query, offset, history]);
  return (
    <>
      <div className="file-actions">
        <input
          type="search"
          placeholder={t("Search artifacts", "搜索成果")}
          value={query}
          onChange={(e) => {
            search(e.target.value);
            page(0);
          }}
        />
        <label>
          <input
            type="checkbox"
            checked={history}
            onChange={(e) => {
              include(e.target.checked);
              page(0);
            }}
          />
          {t("Include previous versions", "包括历史版本")}
        </label>
        <button type="button" onClick={() => reload((v) => v + 1)}>
          {t("Refresh artifacts", "刷新成果")}
        </button>
      </div>
      {failed && (
        <p role="alert">{t("Check project access.", "请检查项目权限。")}</p>
      )}
      {!failed && !items.length && (
        <p>{t("No visible artifacts", "暂无可见成果")}</p>
      )}
      {items.map((a) => (
        <Editor
          key={a.artifact_id + a.revision}
          p={p}
          a={a}
          reload={() => reload((v) => v + 1)}
        />
      ))}
      {offset > 0 && (
        <button type="button" onClick={() => page(offset - 25)}>
          {t("Previous", "上一页")}
        </button>
      )}
      {items.length === 25 && (
        <button type="button" onClick={() => page(offset + 25)}>
          {t("Next", "下一页")}
        </button>
      )}
    </>
  );
}
function Editor({
  p,
  a,
  reload,
}: {
  p: Props;
  a: Artifact;
  reload: () => void;
}) {
  const [part, select] = useState<"source" | "preview" | "config">(),
    [text, edit] = useState<string>(),
    [url, setUrl] = useState(""),
    [image, picture] = useState(false),
    [error, warn] = useState(false),
    [busy, wait] = useState(false);
  const file = part && a[part];
  useEffect(() => {
    let live = true,
      link = "";
    edit(undefined);
    setUrl("");
    warn(false);
    picture(false);
    async function read() {
      if (!file) return;
      const blob = await fetchBlob(p, file);
      if (!live) return;
      link = URL.createObjectURL(blob);
      setUrl(link);
      if (blob.type.startsWith("image/")) {
        picture(true);
        return;
      }
      // Render untrusted Markdown, SVG, prototypes and scripts as literal text only.
      if (part !== "preview" && a.type !== "image" && blob.size <= 1048576) {
        const value = new TextDecoder("utf-8", { fatal: true }).decode(
          await blob.arrayBuffer(),
        );
        if (live) edit(value);
      }
    }
    read().catch(() => {
      if (live) warn(true);
    });
    return () => {
      live = false;
      if (link) URL.revokeObjectURL(link);
    };
  }, [file, p.csrf, p.project, part, a.type]);
  async function save() {
    if (text === undefined) return;
    wait(true);
    warn(false);
    try {
      const bytes = new TextEncoder().encode(text);
      let binary = "";
      for (let i = 0; i < bytes.length; i += 32768)
        binary += String.fromCharCode(...bytes.subarray(i, i + 32768));
      await files(
        p,
        "derive",
        a.artifact_id,
        { data: btoa(binary), version_id: crypto.randomUUID() },
        0,
        crypto.randomUUID(),
        a.revision,
      );
      reload();
    } catch {
      warn(true);
    } finally {
      wait(false);
    }
  }
  return (
    <section>
      <strong>{a.description}</strong> · {a.type} · r{a.revision} · Idea v
      {a.content_version}
      <p>
        {t("Source trace", "来源")} · {a.trace_id || t("Unknown", "未知")}
      </p>
      {a.missing && <p>{a.missing}</p>}
      <div className="file-actions">
        {(["source", "preview", "config"] as const).map(
          (k) =>
            a[k] && (
              <button type="button" key={k} onClick={() => select(k)}>
                {t(k, { source: "源文件", preview: "预览", config: "配置" }[k])}{" "}
                · {a[k].version_id.slice(0, 8)}
              </button>
            ),
        )}
      </div>
      {error && (
        <p role="alert">
          {t(
            "Check access and version before retrying.",
            "请核对权限、版本和文件格式。",
          )}
        </p>
      )}
      {file && url && (
        <>
          <code>
            {file.file_id} / {file.version_id}
          </code>
          {image && (
            <img
              style={{ maxWidth: "100%" }}
              src={url}
              alt={a.description}
              onError={() => warn(true)}
            />
          )}
          {text !== undefined && (
            <>
              <textarea
                aria-label={t("Artifact source", "成果源码")}
                rows={8}
                style={{ width: "100%", fontFamily: "monospace" }}
                readOnly={part !== "source" || busy}
                value={text}
                onChange={(e) => edit(e.target.value)}
              />
              {part === "source" && (
                <button
                  type="button"
                  disabled={busy}
                  onClick={() => void save()}
                >
                  {t("Save new version", "保存新版本")}
                </button>
              )}
            </>
          )}
          <a download={a.type + "-" + part} href={url}>
            {t("Download artifact", "下载成果")}
          </a>
        </>
      )}
    </section>
  );
}

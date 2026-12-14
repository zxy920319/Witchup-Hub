import { useEffect, useRef, useState } from "react";
import { t } from "./pwa-language";
type Review = {
  kind: string;
  note: string;
  at: string;
  version: number;
  id: string;
};
export function ResultReviews({
  project,
  ticket,
  csrf,
}: {
  project: string;
  ticket: string;
  csrf: string;
}) {
  const [rows, set] = useState<Review[]>([]),
    [busy, wait] = useState(true),
    [error, warn] = useState(false),
    [note, edit] = useState(""),
    [kind, choose] = useState("addition");
  const key = useRef("");
  const url = "/app/board/workspace";
  async function reload() {
    const res = await fetch(
      url +
        "/reviews?project=" +
        encodeURIComponent(project) +
        "&ticket=" +
        encodeURIComponent(ticket),
      { cache: "no-store", redirect: "error" },
    );
    if (!res.ok) throw Error();
    const history: Review[] = await res.json();
    set(history);
    if (history.some((r) => r.id === key.current)) {
      key.current = "";
      edit("");
      choose("addition");
    }
    warn(false);
  }
  useEffect(() => {
    reload()
      .catch(() => warn(true))
      .finally(() => wait(false));
  }, []);
  const labels: Record<string, string> = {
    addition: t("Separate request", "独立新增需求"),
    defect: t("Original requirement affected", "原要求存在缺陷"),
    verified: t("Correction verified", "整改已核验"),
  };
  const open =
    rows.filter((r) => r.kind !== "addition").at(-1)?.kind === "defect";
  return (
    <details className="detail-review" open={open}>
      <summary>
        {open
          ? t("Correction needed", "原卡待整改")
          : t("Result history and follow-up", "成果历史与后续")}
      </summary>
      {rows.map((r) => (
        <p key={r.id}>
          <strong>{labels[r.kind]}</strong> · {new Date(r.at).toLocaleString()}{" "}
          · v{r.version}
          <br />
          {r.note}
        </p>
      ))}
      {error ? (
        <button
          disabled={busy}
          onClick={() => void reload().catch(() => warn(true))}
        >
          {t("Reload to verify", "重新读取核对结果")}
        </button>
      ) : (
        <fieldset disabled={busy}>
          <select
            aria-label={t("Follow-up type", "后续类型")}
            value={kind}
            onChange={(e) => {
              choose(e.target.value);
              key.current = "";
            }}
          >
            {Object.entries(labels)
              .filter(([k]) => k !== "verified" || open)
              .map(([k, label]) => (
                <option key={k} value={k}>
                  {label}
                </option>
              ))}
          </select>
          <label>
            {kind === "addition"
              ? t("New task title", "新任务标题")
              : kind === "defect"
                ? t(
                    "Affected criteria and observed defect",
                    "受影响的验收项及缺陷",
                  )
                : t("Evidence for all corrections", "全部整改的验证证据")}
            <textarea
              value={note}
              maxLength={200}
              onChange={(e) => {
                edit(e.target.value);
                key.current = "";
              }}
            />
          </label>
          <button
            disabled={!note.trim()}
            onClick={async () => {
              wait(true);
              key.current ||= crypto.randomUUID();
              try {
                const res = await fetch(url, {
                  method: "POST",
                  redirect: "error",
                  headers: {
                    "Content-Type": "application/json",
                    "X-CSRF-Token": csrf,
                  },
                  body: JSON.stringify({
                    Action: "review",
                    Project: project,
                    ID: ticket,
                    Kind: kind,
                    Key: key.current,
                    Note: note.trim(),
                    Version: rows.length,
                  }),
                });
                if (!res.ok) throw Error();
                await reload();
              } catch {
                warn(true);
              } finally {
                wait(false);
              }
            }}
          >
            {kind === "addition"
              ? t("Create separate task", "另建任务")
              : t("Record review", "记录复核")}
          </button>
        </fieldset>
      )}
    </details>
  );
}

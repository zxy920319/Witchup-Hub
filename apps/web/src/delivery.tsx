import { useEffect, useState } from "react";
import { t } from "./pwa-language";
import { type Card, url } from "./board-client";
type Target = { Kind: string; Environment: string; Steps?: string[] };
const sequences: Record<string, string[]> = {
  service: ["deploy", "verify"],
  install: ["install", "verify"],
  desktop: ["build", "verify"],
  package: ["build", "publish", "verify"],
  site: ["publish", "verify"],
};
type Unit = {
  Step: number;
  Exceptions?: Record<number, string>;
  Target: Target;
  Stage: string;
  Exception: string;
  Version: string;
  Since: string;
  Next: string;
  Reason: string;
  Handler: string;
  Release: string;
  Evidence: string;
};
type Plan = {
  Git: string;
  Units: Record<string, Unit>;
  Reason: string;
  Branch: string;
  Next: string;
  Handler: string;
  Since: string;
  Abandoned: boolean;
};
type Ledger = {
  Revision: number;
  Plans: Record<string, Plan>;
  Templates: Record<string, Target>;
  Releases: Record<
    string,
    {
      Product: string;
      Version: string;
      Scope: string;
      Decision: string;
      Tickets: string[];
      Target: Target;
    }
  >;
  History: {
    Actor: string;
    Session: string | null;
    At: string;
    Change: { Tickets?: string[]; Action: string; Reason: string };
  }[];
};
const labels: Record<string, string> = {
  developing: "开发中",
  pr: "待提交 PR",
  merge: "待合并",
  parent: "已合入父分支，待合 main",
  main: "已合入 main",
  blocked: "受阻",
  waiting: "等待",
  deploy: "待部署",
  install: "待安装",
  publish: "待发布",
  verify: "待验证",
  build: "待构建",
  running: "执行中",
  pending: "待授权",
  paused: "已暂缓",
  failed: "交付失败",
  unknown: "待核实",
  rollback: "已回滚",
  reverted: "已撤销",
  excluded: "未包含",
  none: "无需部署",
  approved: "已授权",
  delivered: "已交付",
  service: "服务",
  desktop: "桌面应用",
  package: "软件包",
  site: "静态站点",
  custom: "自定义",
  git: "仅 Git 合并",
};
const label = (s: string) => labels[s] || s;
function stage(u: Unit) {
  if (u.Exception === "waive") return "已豁免";
  if (u.Stage === "delivered")
    return u.Target.Kind === "service"
      ? "已上线"
      : u.Target.Kind === "install"
        ? "已安装并验证"
        : "已交付";
  if (u.Stage === "running" && u.Target.Kind === "service")
    return u.Step === 0 ? "部署中" : "验证中";
  if (u.Stage === "failed" && u.Target.Kind === "service") return "部署失败";
  if (["waiting", "approved"].includes(u.Stage))
    return u.Next === "verify" && u.Target.Kind === "service"
      ? "待生产验证"
      : label(u.Next);
  return label(u.Stage);
}
const outstanding = (u: Unit) =>
  u.Exception !== "waive" && !["none", "delivered"].includes(u.Stage);
function lines(p?: Plan) {
  if (!p || p.Abandoned) return [];
  const a = Object.entries(p.Units || {})
    .filter(([, u]) => outstanding(u))
    .map(([k, u]) => ({
      kind: stage(u),
      text: [
        k,
        u.Version,
        stage(u),
        label(u.Next),
        u.Reason,
        u.Handler || "未分配",
      ]
        .filter(Boolean)
        .join(" · "),
      since: u.Since,
    }));
  if (p.Git && p.Git !== "main")
    a.unshift({
      kind: label(p.Git),
      text: [label(p.Git), p.Next, p.Reason, p.Handler || "未分配"].join(" · "),
      since: p.Since,
    });
  return a;
}
export function useDelivery(project: string, revision: number, csrf: string) {
  const [data, set] = useState<{ project: string; book: Ledger }>();
  const [error, warn] = useState("");
  const [seq, refresh] = useState(0);
  const book = data?.project === project ? data.book : undefined;
  useEffect(() => {
    if (!project) return;
    const abort = new AbortController();
    fetch(url + "/" + project + "/delivery", {
      cache: "no-store",
      signal: abort.signal,
      redirect: "error",
    })
      .then(async (r) => {
        if (!r.ok) throw Error();
        const book = await r.json();
        if (!abort.signal.aborted) {
          set({ project, book });
          warn("");
        }
      })
      .catch(() => {
        if (!abort.signal.aborted) warn("交付记录读取失败，请刷新");
      });
    return () => abort.abort();
  }, [project, revision, seq]);
  async function save(Change: object) {
    if (!book) return;
    try {
      const r = await fetch(url + "/delivery", {
        method: "POST",
        redirect: "error",
        headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
        body: JSON.stringify({
          Project: project,
          Request: crypto.randomUUID(),
          Revision: book.Revision,
          Change,
        }),
      });
      if (!r.ok) throw Error();
      refresh((x) => x + 1);
    } catch {
      warn("未确认保存，请刷新核对交付版本与权限");
    }
  }
  const plan = (c: Card) => book?.Plans?.[c.ID];
  function badge(c: Card) {
    if (!book) return "";
    const p = plan(c);
    if (!p)
      return c.Type === "code"
        ? c.State === "done"
          ? "历史状态未知"
          : "待判断交付"
        : "";
    if (p.Abandoned) return "已放弃";
    if (p.Git === "main" && !Object.keys(p.Units || {}).length)
      return "已合入 main · 无需部署";
    return (
      [
        label(p.Git),
        ...Object.entries(p.Units || {}).map(([k, u]) => k + " · " + stage(u)),
      ]
        .filter(Boolean)
        .join(" / ") || "无需额外交付"
    );
  }
  async function archive(c: Card) {
    try {
      const res = await fetch(url + "/edit", {
        method: "POST",
        redirect: "error",
        headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
        body: JSON.stringify({
          Project: project,
          Request: crypto.randomUUID(),
          ID: c.ID,
          Version: c.Version,
          Archived: !c.Archived,
        }),
      });
      if (res.status === 422) {
        warn("暂不能归档 · " + (await res.json()).delivery);
        return false;
      }
      if (!res.ok) throw Error();
      return true;
    } catch {
      warn("未确认归档，请刷新核对");
      return false;
    }
  }
  return {
    archive,
    book,
    plan,
    save,
    error,
    badge,
    reason: (c: Card) =>
      lines(plan(c))
        .map((x) => x.text)
        .join(" / "),
  };
}
type Delivery = ReturnType<typeof useDelivery>;
export function DeliverySummary({
  d,
  cards,
  open,
}: {
  d: Delivery;
  cards: Card[];
  open: (c: Card) => void;
}) {
  const [filter, choose] = useState("");
  const items = cards
    .map((c) => ({ c, rows: lines(d.plan(c)) }))
    .filter((x) => x.rows.length)
    .map((x) => ({
      ...x,
      at: Math.min(...x.rows.map((r) => Date.parse(r.since))),
    }))
    .sort((a, b) => a.at - b.at);
  const kinds = new Set(items.flatMap((x) => x.rows.map((r) => r.kind)));
  const matches = (kind: string) =>
    items.filter((x) => !kind || x.rows.some((r) => r.kind === kind));
  if (d.error) return <p role="alert">{d.error}</p>;
  if (!d.book) return null;
  return (
    <details className="delivery-summary">
      <summary>
        待交付 {items.length}　
        {[...kinds].map((k) => k + " " + matches(k).length).join(" · ")}
      </summary>
      {!items.length && !Object.keys(d.book.Releases || {}).length &&
        <p>{t("No delivery plans or releases recorded for this project.", "此项目尚未登记交付批次或待交付计划。")}</p>}
      {Object.entries(d.book.Releases || {}).reverse().map(([id, batch]) =>
        <section key={id}>
          <strong>{batch.Product} · {batch.Version} · {batch.Target.Environment}</strong>
          <p>{batch.Scope} · {labels[batch.Decision] || batch.Decision || t("Awaiting decision","等待决定")}</p>
          {batch.Tickets.map(ticket=>{
            const card=cards.find(c=>c.ID===ticket);
            return card ? <button type="button" key={ticket} onClick={()=>open(card)}>{card.Key} · {card.Title}</button> : <small key={ticket}>{ticket} </small>;
          })}
        </section>)}
      {["", ...kinds].map((k) => (
        <button
          type="button"
          key={k}
          aria-pressed={filter === k}
          onClick={() => choose(k)}
        >
          {k || "全部"} {matches(k).length}
        </button>
      ))}
      {matches(kinds.has(filter) ? filter : "").map(({ c, rows, at }, i) => (
        <button
          type="button"
          className="queue-row"
          key={c.ID}
          onClick={() => open(c)}
        >
          {i === 0 ? "最早等待 · " : ""}
          {c.Key} · {c.Title} · {d.plan(c)?.Branch || c.WorkBranch || "—"} ·{" "}
          {Math.max(0, Math.floor((Date.now() - at) / 60000))} 分钟 ·{" "}
          {rows.map((x) => x.text).join(" / ")}
        </button>
      ))}
      <details>
        <summary>项目交付模板</summary>
        {Object.entries(d.book.Templates || {}).map(([k, t]) => (
          <p key={k}>
            {k} · {label(t.Kind)} · {t.Environment}
          </p>
        ))}
        <form
          onSubmit={(e) => {
            e.preventDefault();
            const f = new FormData(e.currentTarget);
            const k = String(f.get("product")).trim();
            const Kind = f.get("kind");
            void d.save({
              Action: "template",
              Targets: {
                [k]: {
                  Kind,
                  Environment: f.get("env"),
                  Repository: Number(f.get("repo")),
                  FullName: f.get("fullName"),
                  Branch: f.get("branch"),
                  Steps:
                    Kind === "custom" ? String(f.get("steps")).split(",") : [],
                },
              },
            });
          }}
        >
          <input required name="product" placeholder="交付物名称" />
          <select name="kind" aria-label="模板">
            {[
              "service",
              "install",
              "desktop",
              "package",
              "site",
              "git",
              "none",
              "custom",
            ].map((k) => (
              <option key={k} value={k}>
                {label(k)}
              </option>
            ))}
          </select>
          <input name="env" placeholder="目标环境或位置" />
          <details>
            <summary>其他仓库</summary>
            <input name="repo" type="number" placeholder="GitHub 数字 ID" />
            <input name="fullName" placeholder="owner/repo" />
            <input name="branch" placeholder="工作分支" />
          </details>
          <input name="steps" placeholder="自定义阶段，英文逗号分隔" />
          <button>保存模板</button>
        </form>
      </details>
    </details>
  );
}
export function DeliveryDetail({
  d,
  c,
  cards,
  updated,
}: {
  d: Delivery;
  c: Card;
  cards: Card[];
  updated: () => void;
}) {
  const p = d.plan(c);
  if (!p)
    return c.State === "done" && c.Type === "code" && d.book ? (
      <details>
        <summary>历史交付状态未知 · 补录证据</summary>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            const f = new FormData(e.currentTarget);
            void d.save({
              Action: "history",
              Tickets: [c.ID],
              Stage: f.get("stage"),
              Evidence: f.get("evidence"),
              Next: f.get("next"),
              Branch: c.TargetBranch,
            });
          }}
        >
          <select name="stage">
            <option value="merge">待合并</option>
            <option value="parent">已合父分支</option>
            <option value="main">已合 main</option>
          </select>
          <input name="evidence" required placeholder="历史核对依据" />
          <input name="next" required placeholder="下一步" />
          <button>记录</button>
        </form>
      </details>
    ) : null;
  return (
    <section className="delivery-detail">
      <h3>交付 · {d.badge(c)}</h3>
      <p>{p.Reason}</p>
      {c.State === "done" && (
        <button
          type="button"
          onClick={async () => {
            if (await d.archive(c)) updated();
          }}
        >
          {c.Archived ? "恢复已归档票" : "归档已完成票"}
        </button>
      )}
      {!p.Abandoned && c.State === "cancelled" && (
        <button
          onClick={() => {
            const Reason = prompt("永久放弃交付的原因");
            if (Reason)
              void d.save({ Action: "abandon", Tickets: [c.ID], Reason });
          }}
        >
          登记永久放弃
        </button>
      )}
      {d.error && <p role="alert">{d.error}</p>}
      {Object.entries(p.Units || {}).map(([k, u]) => {
        const r = d.book?.Releases?.[u.Release];
        return (
          <div key={k}>
            <strong>
              {k} · {u.Version} · {u.Target.Environment} · {stage(u)}
            </strong>
            <p>
              {u.Exception === "defer" ? "先完成，稍后交付 · " : ""}
              {u.Reason} {u.Evidence}
            </p>
            {outstanding(u) && (
              <details>
                <summary>选择部分阶段</summary>
                {(u.Target.Steps?.length
                  ? u.Target.Steps
                  : sequences[u.Target.Kind] || []
                ).map((s, i) =>
                  i < u.Step ? null : (
                    <div key={i}>
                      {label(s)} {u.Exceptions?.[i]}{" "}
                      {["waive", "defer"].map((a) => (
                        <button
                          key={a}
                          onClick={() => {
                            const Reason = prompt(
                              k + " · " + label(s) + " · 请填写原因",
                            );
                            if (Reason)
                              void d.save({
                                Action: a,
                                Reason,
                                Product: k,
                                Tickets: [c.ID],
                                Steps: [i],
                              });
                          }}
                        >
                          {a === "waive" ? "豁免此阶段" : "延期此阶段"}
                        </button>
                      ))}
                    </div>
                  ),
                )}
              </details>
            )}
            {outstanding(u) &&
              ["waive", "defer"].map((a) => (
                <button
                  key={a}
                  onClick={() => {
                    const Reason = prompt(
                      (a === "waive" ? "永久豁免" : "先完成，稍后交付") +
                        " · " +
                        k +
                        " " +
                        u.Version +
                        " 剩余阶段，请填写原因",
                    );
                    if (Reason)
                      void d.save({
                        Action: a,
                        Reason,
                        Product: k,
                        Tickets: [c.ID],
                      });
                  }}
                >
                  {a === "waive" ? "永久豁免" : "先完成，稍后交付"}
                </button>
              ))}
            {r && r.Decision !== "approved" && outstanding(u) && (
              <details>
                <summary>批量发布授权 · {u.Release}</summary>
                <p>
                  {r.Product} · {r.Version} · {r.Target.Environment} · {r.Scope}
                </p>
                {r.Tickets.map((id) => (
                  <p key={id}>{cards.find((x) => x.ID === id)?.Key || id} · {cards.find((x) => x.ID === id)?.Title}</p>
                ))}
                {Object.entries(d.book?.Plans || {})
                  .filter(
                    ([, v]) => v.Abandoned && v.Git === "main" && v.Units?.[k],
                  )
                  .map(([id]) => (
                    <p key={id}>注意：已放弃的 {id} 可能被带入</p>
                  ))}
                {["approved", "paused"].map((Stage) => (
                  <button
                    key={Stage}
                    onClick={() =>
                      void d.save({
                        Action: "decision",
                        Release: u.Release,
                        Stage,
                      })
                    }
                  >
                    {Stage === "approved" ? "授权本批次" : "暂缓"}
                  </button>
                ))}
              </details>
            )}
          </div>
        );
      })}
      <details>
        <summary>交付历史</summary>
        {d.book?.History?.filter((e) => e.Change.Tickets?.includes(c.ID)).map(
          (e, i) => (
            <p key={i}>
              {new Date(e.At).toLocaleString()} ·{" "}
              {e.Change.Action === "verified"
                ? "系统核验"
                : e.Session
                  ? "Agent 报告"
                  : "用户决定"}{" "}
              · {e.Actor} {e.Session} · {JSON.stringify(e.Change)}
            </p>
          ),
        )}
      </details>
    </section>
  );
}

import { Inbox } from "./inbox";
import { HubIcon } from "./hub-icon";
import { useEffect, useState } from "react";
import { type Card, type Project, readBoard, url } from "./board-client";
import { t, language } from "./pwa-language";
import { HubRail } from "./hub-rail";
import "./home.css";

type Item = { p: Project; c: Card };
type Visit = { project: string; ticket: string };
type EventRow = {
  Start: string;
  End: string;
  Title: string;
  Status: string;
  AllDay: boolean;
  Kind: string;
};
function visits(session: string): Visit[] {
  try {
    const rows = JSON.parse(
      sessionStorage.getItem("wu-recent:" + session) || "[]",
    );
    return rows.filter((x: Visit) => x?.project);
  } catch {
    return [];
  }
}
export function remember(session: string, project: string, ticket: string) {
  try {
    const rows = visits(session).filter(
      (v) => v.project !== project || v.ticket !== ticket,
    );
    sessionStorage.setItem(
      "wu-recent:" + session,
      JSON.stringify([{ project, ticket }, ...rows].slice(0, 12)),
    );
  } catch {
    /* Optional history */
  }
}
const link = (p: string, id = "") =>
  "#board?project=" +
  encodeURIComponent(p) +
  (id ? "&ticket=" + encodeURIComponent(id) : "");
export function Home({
  session,
  csrf,
  logout,
  offline,
  today,
}: {
  session: string;
  csrf: string;
  logout: () => void;
  offline: boolean;
  today: string;
}) {
  const [projects, list] = useState<Project[]>([]),
    [items, set] = useState<Item[]>([]),
    [events, agenda] = useState<EventRow[]>([]);
  const [loading, wait] = useState(true),
    [failed, fail] = useState(false),
    [revision, reload] = useState(0);
  const [project, select] = useState(""),
    [title, edit] = useState(""),
    [busy, lock] = useState(false),
    [notice, say] = useState("");
  const [pending, hold] = useState(""),
    [all, expand] = useState(false);
  const [runningAll, showRunning] = useState(false);
  const recent = visits(session);
  useEffect(() => {
    if (offline) return;
    const ctrl = new AbortController(),
      signal = ctrl.signal;
    const error = () => {
      if (!signal.aborted) fail(true);
    };
    wait(true);
    fail(false);
    async function boards() {
      const ps: Project[] = await readBoard("", signal, logout);
      if (signal.aborted) return;
      list(ps);
      select(
        (old) =>
          old ||
          ps.find((p) => p.ID === recent[0]?.project)?.ID ||
          ps[0]?.ID ||
          "",
      );
      const rows: Item[] = [];
      const queue = ps.slice();
      async function worker() {
        while (queue.length && !signal.aborted) {
          const p = queue.shift()!;
          try {
            const cards: Card[] = await readBoard("/" + p.ID, signal, logout);
            for (const c of cards) if (!c.Archived) rows.push({ p, c });
          } catch {
            error();
          }
        }
      }
      await Promise.all(Array.from({ length: 3 }, worker));
      if (!signal.aborted) set(rows);
    }
    async function calendar() {
      const r = await fetch("/app/data/" + today, {
        signal,
        cache: "no-store",
      });
      if (r.status === 401) return logout();
      if (!r.ok) throw Error();
      const data: EventRow[] = await r.json();
      if (!signal.aborted)
        agenda(
          data
            .filter(
              (e) =>
                e.Kind !== "ticket" &&
                e.Start &&
                e.Start.slice(0, 10) <= today &&
                (e.Start.startsWith(today) || e.End > today + "T00:00:00") &&
                !["completed", "skipped", "cancelled"].includes(e.Status),
            )
            .sort((a, b) => a.Start.localeCompare(b.Start)),
        );
    }
    Promise.all([boards().catch(error), calendar().catch(error)]).then(() => {
      if (!signal.aborted) wait(false);
    });
    return () => ctrl.abort();
  }, [offline, revision, today]);
  const available = projects.some((p) => p.ID === project);
  async function save() {
    if (busy || offline || !available || !title.trim()) return;
    lock(true);
    say("");
    const id = pending || crypto.randomUUID();
    try {
      const exists = async () =>
        (
          (await readBoard(
            "/" + project,
            new AbortController().signal,
            logout,
          )) as Card[]
        ).some((c) => c.ID === id && c.Title === title.trim());
      if (!pending || !(await exists())) {
        const res = await fetch(url, {
          method: "POST",
          redirect: "error",
          headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
          body: JSON.stringify({
            ID: id,
            Project: project,
            Title: title.trim(),
          }),
        });
        if (res.status === 401) return logout();
        if (!pending && [400, 403, 409].includes(res.status)) {
          say(
            t("Check access, project and title.", "请检查权限、项目和标题。"),
          );
          return;
        }
        if (!(await exists())) throw Error();
      }
      remember(session, project, id);
      edit("");
      hold("");
      say(t("Task added", "已添加待办"));
      reload((v) => v + 1);
    } catch {
      hold(id);
      say(t("Save uncertain. Retry to verify.", "保存结果未知，请重试核对。"));
    } finally {
      lock(false);
    }
  }
  const active = items.filter(
    ({ c }) => !["done", "cancelled"].includes(c.State),
  );
  const needs = active
    .filter(({ c }) => c.State === "blocked" || (c.Due && c.Due <= today))
    .sort(
      (a, b) =>
        Number(b.c.State === "blocked") - Number(a.c.State === "blocked") ||
        (a.c.Due || "").localeCompare(b.c.Due || "") ||
        a.c.Title.localeCompare(b.c.Title),
    );
  const running = active.filter(
    (x) => x.c.State === "in_progress" && !needs.includes(x),
  );
  const hour = new Date().getHours();
  const row = ({ c, p }: Item) => (
    <a className="wh-row" key={p.ID + c.ID} href={link(p.ID, c.ID)}>
      <span>
        <b>{c.Title}</b>
        <small>{p.Name}</small>
      </span>
      <em
        className={
          c.State !== "blocked" && (!c.Due || c.Due > today) ? "quiet" : ""
        }
      >
        {c.State === "blocked"
          ? t("Blocked", "受阻")
          : c.Due && c.Due < today
            ? t("Overdue", "逾期") + " · " + c.Due
            : c.Due === today
              ? t("Today", "今天到期")
              : <HubIcon name="ArrowUpRight" />}
      </em>
    </a>
  );
  const history = recent.flatMap((v) => {
    const p = projects.find((p) => p.ID === v.project);
    const item = items.find((x) => x.p.ID === v.project && x.c.ID === v.ticket);
    return p && (!v.ticket || item)
      ? [
          <a
            className="wh-row"
            key={link(v.project, v.ticket)}
            href={link(v.project, v.ticket)}
          >
            <span>
              {item?.c.Title || p.Name}
              {item && <small>{p.Name}</small>}
            </span>
            <HubIcon name="ArrowUpRight" />
          </a>,
        ]
      : [];
  });
  return (
    <div className="hub-shell">
      <HubRail page="home" />
      <div className="wh">
        <div className="wh-body">
          {!offline && <Inbox csrf={csrf} />}
          <time>
            {new Date(today + "T12:00").toLocaleDateString(language(), {
              month: "long",
              day: "numeric",
              weekday: "long",
            })}
          </time>
          <h1>
            {hour < 12
              ? t("Good morning", "早上好")
              : hour < 18
                ? t("Good afternoon", "下午好")
                : t("Good evening", "晚上好")}
          </h1>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              void save();
            }}
          >
            <input
              aria-label={t("New task", "新待办")}
              placeholder={t("Capture a task…", "记下一件待办…")}
              maxLength={200}
              value={title}
              readOnly={busy || !!pending}
              onChange={(e) => edit(e.target.value)}
            />
            <select
              aria-label={t("Project", "项目")}
              value={project}
              disabled={busy || !!pending}
              onChange={(e) => select(e.target.value)}
            >
              {projects.map((p) => (
                <option key={p.ID} value={p.ID}>
                  {p.Name}
                </option>
              ))}
            </select>
            <button disabled={!title.trim() || offline || busy || !available}>
              {pending ? t("Retry", "重试") : t("Add", "添加")}
            </button>
          </form>
          <div role="status">
            {notice}{" "}
            {offline ? (
              t("Offline · data may be stale", "离线 · 内容可能已过期")
            ) : loading ? (
              t("Loading…", "正在读取…")
            ) : failed ? (
              <>
                {t("Partial data", "部分数据未能加载")}{" "}
                <button onClick={() => reload((v) => v + 1)}>
                  {t("Retry", "重试")}
                </button>
              </>
            ) : null}
          </div>
          <div className="wh-grid">
            <div>
              {!!needs.length && (
                <section>
                  <h2>
                    {t(
                      "Across projects · blocked or due",
                      "跨项目关注 · 受阻及到期",
                    )}{" "}
                    <small>{needs.length}</small>
                  </h2>
                  {needs.slice(0, all ? undefined : 5).map(row)}
                  {needs.length > 5 && (
                    <button onClick={() => expand(!all)}>
                      {all ? t("Less", "收起") : t("View all", "查看全部")}
                    </button>
                  )}
                </section>
              )}
              <section>
                <h2>{t("Projects", "项目")}</h2>
                {projects.map((p) => (
                  <a className="wh-row" key={p.ID} href={link(p.ID)}>
                    <b>{p.Name}</b><HubIcon name="ArrowUpRight" />
                  </a>
                ))}
                {!projects.length && !loading && !failed && (
                  <a href="#board">
                    {t("Open board to get started", "打开看板开始使用")} <HubIcon name="ArrowRight" />
                  </a>
                )}
              </section>
              {!!running.length && (
                <section>
                  <h2>
                    {t("Other work in progress", "其他进行中")} ·{" "}
                    {running.length}
                  </h2>
                  {running.slice(0, runningAll ? undefined : 5).map(row)}
                  {running.length > 5 && (
                    <button onClick={() => showRunning(!runningAll)}>
                      {runningAll
                        ? t("Show less", "收起")
                        : t("View all", "查看全部")}
                    </button>
                  )}
                </section>
              )}
            </div>
            <div>
              <section>
                <h2>
                  <a href="#calendar">{t("Today", "今日日程")} <HubIcon name="ArrowUpRight" /></a>
                </h2>
                {events.map((e, i) => (
                  <a key={i} href="#calendar" className="wh-row">
                    <time>
                      {e.AllDay ? t("All day", "全天") : e.Start.slice(11, 16)}
                    </time>
                    <span>{e.Title}</span>
                  </a>
                ))}
                {!events.length && !failed && !loading && !offline && (
                  <small>{t("No plans today", "今天暂无日程")}</small>
                )}
              </section>
              {!!history.length && (
                <section>
                  <h2>{t("Recent", "最近访问")}</h2>
                  {history.slice(0, 5)}
                </section>
              )}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

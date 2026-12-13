import { useEffect, useRef, useState } from "react";

const t = (en: string, cn: string) =>
  navigator.language.startsWith("zh") ? cn : en;
const url = "/app/board";
type Project = { ID: string; Name: string };
type Card = {
  ID: string;
  Key: string;
  Parent: string | null;
  Title: string;
  Description: string;
  State: string;
};
type Prompt = Event & { prompt(): Promise<void> };
let promptEvent: Prompt | undefined;
if (location.pathname === "/app/") {
  window.addEventListener("beforeinstallprompt", (event) => {
    event.preventDefault();
    promptEvent = event as Prompt;
  });
}

export function Install() {
  const [open, show] = useState(location.hash === "#install");
  const [done, finish] = useState(false);
  useEffect(() => {
    function complete() {
      finish(true);
    }
    window.addEventListener("appinstalled", complete);
    return () => window.removeEventListener("appinstalled", complete);
  }, []);
  if (
    done ||
    matchMedia("(display-mode: standalone)").matches ||
    (navigator as Navigator & { standalone?: boolean }).standalone
  )
    return null;
  const ios =
    /iPhone|iPad|iPod/.test(navigator.userAgent) ||
    (navigator.platform === "MacIntel" && navigator.maxTouchPoints > 1);
  return (
    <>
      <button
        type="button"
        aria-expanded={open}
        onClick={async () => {
          if (promptEvent) {
            const event = promptEvent;
            promptEvent = undefined;
            try {
              await event.prompt();
              return;
            } catch {
              show(true);
              return;
            }
          }
          show(!open);
        }}
      >
        {t("Install Witchup", "安装 Witchup")}
      </button>
      {open && (
        <p className="steps" role="status">
          {ios
            ? t(
                "In Safari, tap Share → Add to Home Screen. Turn on Open as Web App if shown, then tap Add.",
                "用 Safari 打开，点分享 → 添加到主屏幕。如果看到“作为网页 App 打开”，请开启，再点添加。",
              )
            : t(
                "Open the Chrome or Edge menu and choose Install Witchup or Add to Home screen. If missing, open this page in the full browser and check whether Witchup is already installed.",
                "在 Chrome 或 Edge 菜单里选择“安装 Witchup”或“添加到主屏幕”。找不到时，请用系统浏览器打开，并检查是否已安装。",
              )}
        </p>
      )}
    </>
  );
}

const labels: Record<string, string> = {
  todo: t("To do", "待办"),
  backlog: t("Backlog", "待规划"),
  in_progress: t("In progress", "进行中"),
  blocked: t("Blocked", "受阻"),
  done: t("Done", "已完成"),
  cancelled: t("Cancelled", "已取消"),
};
const columns = [
  ["todo", "backlog"],
  ["in_progress", "blocked"],
  ["done", "cancelled"],
];

export function OwnerBoard({
  csrf,
  offline,
  logout,
}: {
  csrf: string;
  offline: boolean;
  logout: () => void;
}) {
  const [projects, list] = useState<Project[]>([]);
  const [project, select] = useState("");
  const [cards, display] = useState<Card[]>([]);
  const [query, search] = useState("");
  const [focus, inspect] = useState("");
  const [title, edit] = useState("");
  const [busy, lock] = useState(false);
  const [loading, wait] = useState(true);
  const [error, warn] = useState("");
  const [revision, reload] = useState(0);
  const pending = useRef<{ ID: string; Project: string; Title: string } | null>(
    null,
  );
  const [retry, uncertain] = useState(false);
  const detail = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    if (offline) return;
    const controller = new AbortController();
    async function read(path: string) {
      const res = await fetch(url + path, {
        cache: "no-store",
        redirect: "error",
        signal: controller.signal,
      });
      if (res.status === 401) logout();
      if (!res.ok) throw Error();
      return await res.json();
    }
    wait(true);
    warn("");
    (async () => {
      const rows: Project[] = await read("");
      const id = rows.find((p) => p.ID === project)?.ID ?? rows[0]?.ID ?? "";
      const items: Card[] = id ? await read("/" + id) : [];
      if (controller.signal.aborted) return;
      list(rows);
      display(items);
      select(id);
    })()
      .catch(() => {
        if (!controller.signal.aborted)
          warn(
            t("Unable to load board. Try refresh.", "看板加载失败，请刷新。"),
          );
      })
      .finally(() => {
        if (!controller.signal.aborted) wait(false);
      });
    return () => controller.abort();
  }, [project, offline, revision, csrf]);
  async function save() {
    if (!project || busy || !title.trim()) return;
    const data = pending.current ?? {
      ID: crypto.randomUUID(),
      Project: project,
      Title: title.trim(),
    };
    pending.current = data;
    lock(true);
    warn("");
    try {
      const res = await fetch(url, {
        method: "POST",
        cache: "no-store",
        redirect: "error",
        headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
        body: JSON.stringify(data),
      });
      if (res.status === 401) return logout();
      if (res.status === 400 || res.status === 409) {
        pending.current = null;
        uncertain(false);
        warn(
          t(
            "Check the project and title, then try again.",
            "请检查项目与标题后重试。",
          ),
        );
        return;
      }
      if (res.status !== 204) throw Error();
      pending.current = null;
      uncertain(false);
      edit("");
      search("");
      reload((x) => x + 1);
    } catch {
      uncertain(true);
      warn(
        t(
          "Save unconfirmed. Retry this same request.",
          "保存结果尚未确认，请重试原请求。",
        ),
      );
    } finally {
      lock(false);
    }
  }
  const byID = new Map(cards.map((c) => [c.ID, c]));
  const current = byID.get(focus);
  const visible = cards.filter((c) =>
    (c.Key + " " + c.Title + " " + c.Description)
      .toLowerCase()
      .includes(query.trim().toLowerCase()),
  );
  function show(c: Card) {
    inspect(c.ID);
    if (!detail.current?.open) detail.current?.showModal();
  }
  return (
    <section className="hub">
      <header className="top">
        <div>
          <strong className="brand">Witchup</strong>
          <h1>{t("Board", "看板")}</h1>
        </div>
        <button
          disabled={busy || offline || loading}
          onClick={() => reload((x) => x + 1)}
        >
          {t("Refresh", "刷新")}
        </button>
      </header>
      <aside className="connection">
        <a href="#calendar">{t("Calendar", "日历")}</a>
        <a href="/owner/">{t("Account & sign out", "账户与退出登录")}</a>
        <Install />
      </aside>
      {offline ? (
        <p role="status">
          {t(
            "Offline. Reconnect to load the board.",
            "当前离线，联网后可查看看板。",
          )}
        </p>
      ) : (
        <>
          {error && <p role="alert">{error}</p>}
          {loading && <p role="status">{t("Loading…", "加载中…")}</p>}
          {!loading && !projects.length && !error && (
            <p>{t("No active projects", "没有可用项目")}</p>
          )}
          {project && (
            <>
              <div className="board-tools">
                <select
                  aria-label={t("Project", "项目")}
                  value={project}
                  disabled={loading || busy || retry || !!title}
                  onChange={(e) => {
                    display([]);
                    select(e.target.value);
                    search("");
                  }}
                >
                  {projects.map((p) => (
                    <option key={p.ID} value={p.ID}>
                      {p.Name}
                    </option>
                  ))}
                </select>
                <input
                  type="search"
                  aria-label={t("Search tickets", "搜索票据")}
                  placeholder={t("Search tickets…", "搜索票据…")}
                  value={query}
                  onChange={(e) => search(e.target.value)}
                />
              </div>
              <form
                className="capture"
                onSubmit={(e) => {
                  e.preventDefault();
                  void save();
                }}
              >
                <input
                  aria-label={t("New ticket", "新建票据")}
                  placeholder={t("Add a task…", "记录待办…")}
                  maxLength={200}
                  disabled={busy || retry}
                  value={title}
                  onChange={(e) => edit(e.target.value)}
                />
                <button
                  className="primary"
                  disabled={loading || busy || !title.trim()}
                >
                  {retry ? t("Retry", "重试") : t("Add", "添加")}
                </button>
              </form>
              <div className="lanes">
                {columns.map((group) => {
                  const lane = visible.filter((c) => group.includes(c.State));
                  return (
                    <section key={group[0]}>
                      <h2>
                        {labels[group[0]]} <small>{lane.length}</small>
                      </h2>
                      {lane.map((c) => (
                        <button
                          className="card"
                          key={c.ID}
                          onClick={() => show(c)}
                        >
                          <small>
                            {c.Key} · {labels[c.State]}
                          </small>
                          <strong>{c.Title}</strong>
                          {c.Parent && (
                            <small>
                              ↳{" "}
                              {byID.get(c.Parent)?.Title ??
                                t("Parent unavailable", "父卡不可用")}
                            </small>
                          )}
                        </button>
                      ))}
                    </section>
                  );
                })}
              </div>
              <dialog ref={detail} onClose={() => inspect("")}>
                {current && (
                  <>
                    <header>
                      <small>
                        {current.Key} · {labels[current.State]}
                      </small>
                      <button onClick={() => detail.current?.close()}>
                        {t("Close", "关闭")}
                      </button>
                    </header>
                    <h2>{current.Title}</h2>
                    <p>{current.Description}</p>
                    {current.Parent && byID.has(current.Parent) && (
                      <button
                        className="card"
                        onClick={() => show(byID.get(current.Parent!)!)}
                      >
                        ↑ {byID.get(current.Parent)?.Title}
                      </button>
                    )}
                    {cards
                      .filter((c) => c.Parent === current.ID)
                      .map((c) => (
                        <button
                          className="card"
                          key={c.ID}
                          onClick={() => show(c)}
                        >
                          ↳ {c.Title}
                        </button>
                      ))}
                  </>
                )}
              </dialog>
            </>
          )}
        </>
      )}
    </section>
  );
}

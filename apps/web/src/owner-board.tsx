/// <reference types="vite/client" />
import "./owner-board.css";
import { ResultReviews } from "./result-reviews";
import { TicketContributions } from "./delivery-facts";
import { WorkspacePanel } from "./workspace-panel";
import {Devices} from "./vault";
import {VaultTask} from "./vault-task";
import mark from "./assets/witchup.svg?raw";
import { stages, unfinishedParents } from "./board-model";
import { boardScope } from "./board-scope.js";
import { useEffect, useRef, useState } from "react";

import { t, language } from "./pwa-language";
const url = "/app/board";
type Project = { ID: string; Name: string };
type Card = {
  ID: string;
  Key: string;
  Activity?: string[];
  Native?: boolean;
  Prepared?: boolean;
  Specs?: string[];
  Dependencies?: string[];
  Resources?: string;
  Tools?: string;
  Parent: string | null;
  Title: string;
  Description: string;
  State: string;
  Version: number;
  Editable: boolean;
  Due: string;
  Rank: number;
  Restorable: boolean;
  Manual?: boolean;
  CanStop?: boolean;
  Assignee: string;
  Historical: boolean;
  Archived: boolean;
  Tags: string[];
  Evidence: string[];
  Priority: string;
  Attention: string;
  Reason: string;
  Summary: string;
  Criteria: string[];
  Commit: string;
  Progress: string;
};
type Prompt = Event & { prompt(): Promise<void> };
let promptEvent: Prompt | undefined;
if (location.pathname === "/app/") {
  window.addEventListener("beforeinstallprompt", (event) => {
    event.preventDefault();
    promptEvent = event as Prompt;
  });
}

export function Install({ onPrompt }: { onPrompt?: () => void } = {}) {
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
              onPrompt?.();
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

import { draftKey, readSession, creations } from "./board-drafts";
export function OwnerBoard({
  sessionID,
  csrf,
  offline,
  logout,
}: {
  csrf: string;
  offline: boolean;
  logout: () => void;
  sessionID: string;
}) {
  const [projects, list] = useState<Project[]>([]);
  const [project, select] = useState("");
  const initial = useRef(new URLSearchParams(location.hash.split("?")[1]));
  const [requested, choose] = useState(() => {
    const id = initial.current.get("project") || "";
    return /^[0-9a-f-]{36}$/i.test(id) ? id : "";
  });
  const quick = draftKey(sessionID, project, "quick");
  const last = useRef(
    readSession(draftKey(sessionID, requested, "quick"), sessionID) ??
      readSession("witchup-board-draft", sessionID),
  );
  const [state, setState] = useState(
    Object.hasOwn(labels, initial.current.get("state") || "")
      ? initial.current.get("state") || ""
      : "",
  );
  const [synced, sync] = useState(0);
  const [draft, newDraft] = useState<Card | null>(null);
  const [panel, manage] = useState(initial.current.has("change"));
  const [outline, tree] = useState(initial.current.has("tree"));
  const [dense, compact] = useState(initial.current.has("compact"));
  const [fold, collapse] = useState<string[]>([]);
  function create(parent: string | null, id = crypto.randomUUID() as string) {
    toggle(false);
    const next: Card = {
      ID: id,
      Parent: parent,
      Title: "",
      Description: "",
      Priority: "",
      Tags: [],
      State: "todo",
      Version: 1,
      Editable: true,
      Key: "",
      Assignee: "",
      Archived: false,
      Historical: false,
      Attention: "",
      Reason: "",
      Criteria: [],
      Evidence: [],
      Commit: "",
      Summary: "",
      Progress: "",
      Rank: 0,
      Due: "",
      Restorable: false,
    };
    newDraft(next);
    show(next);
    setEditing(true);
  }
  const [cards, display] = useState<Card[]>([]);
  const [query, search] = useState("");
  const [editing, setEditing] = useState(false);
  const [focus, inspect] = useState("");
  const [title, edit] = useState<string>(() =>
    last.current?.project === requested ? last.current.title : "",
  );
  const [busy, lock] = useState(false);
  const [loading, wait] = useState(true);
  const [notice, notify] = useState("");
  const [readError, readWarn] = useState("");
  const [error, warn] = useState("");
  const [revision, reload] = useState(0);
  const pending = useRef<{
    ID: string;
    Project: string;
    Title: string;
    Parent?: string;
    Request?: string;
    Create?: boolean;
    Version?: number;
    Move?: boolean;
    Tags?: string[];
  } | null>(last.current?.project === requested ? last.current.pending : null);
  const [retry, uncertain] = useState(!!pending.current);
  useEffect(() => {
    if (!project || loading) return;
    try {
      if (title)
        sessionStorage.setItem(
          quick,
          JSON.stringify({
            sessionID,
            project,
            title,
            pending: pending.current,
          }),
        );
      else if (readSession(quick, sessionID)?.project === project)
        sessionStorage.removeItem(quick);
    } catch {
      notify(
        t(
          "Keep this tab open. Draft storage is unavailable.",
          "无法暂存，请保留当前页面。",
        ),
      );
    }
  }, [title, busy, retry, project, loading]);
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
      if (res.status === 401 && !input.current?.value) logout();
      if (!res.ok) throw Error(String(res.status));
      return await res.json();
    }
    wait(true);
    readWarn("");
    (async () => {
      const rows: Project[] = await read("");
      if (controller.signal.aborted) return;
      const previous = requested || project;
      const missing = !!previous && !rows.some((p) => p.ID === previous);
      if (missing) {
        display([]);
        list(rows);
        reset();
        notify(
          t(
            "Project archived or no longer visible. Showing the next available project.",
            "项目已归档或不可见，已尝试切换到其他可用项目。",
          ),
        );
        if (input.current?.value || pending.current) {
          notify("");
          readWarn(
            t(
              "Project archived or unavailable. Copy or discard your draft before switching.",
              "项目已归档或不可见，请复制或放弃草稿后再切换。",
            ),
          );
          return;
        }
      }
      const id = missing ? rows[0]?.ID || "" : previous || rows[0]?.ID || "";
      if (missing) {
        select(id);
        if (requested && requested !== id) {
          choose(id);
          return;
        }
      }
      const items: Card[] = id ? await read("/" + id) : [];
      if (controller.signal.aborted) return;
      list(rows);
      display(items);
      sync(Date.now());
      select(id);
    })()
      .catch((e) => {
        if (!controller.signal.aborted)
          readWarn(
            e.message === "401"
              ? t(
                  "Session expired. Copy your draft before signing in again.",
                  "登录已过期，请复制草稿后重新登录。",
                )
              : e.message === "403"
                ? t("Access denied", "无权读取项目")
                : t(
                    "Unable to load board. Try refresh.",
                    "看板加载失败，请刷新。",
                  ),
          );
      })
      .finally(() => {
        if (!controller.signal.aborted) wait(false);
      });
    return () => controller.abort();
  }, [requested, offline, revision, csrf]);
  function abandon() {
    if (
      !window.confirm(
        retry
          ? t(
              "Stop checking? The task may already exist. Check the board before creating it again.",
              "停止核对？任务可能已经保存，重新创建前请先查看看板。",
            )
          : t("Discard this title?", "放弃这个标题？"),
      )
    )
      return;
    pending.current = null;
    uncertain(false);
    edit("");
    warn("");
    reload((n) => n + 1);
  }
  async function save() {
    if (!ready || busy || !title.trim()) return;
    const data = pending.current ?? {
      ID: crypto.randomUUID(),
      Project: project,
      Title: title.trim(),
      ...(scope
        ? {
            Parent: scope,
            Move: true,
            Create: true,
            Request: crypto.randomUUID(),
            Version: 1,
            Tags: [],
          }
        : {}),
    };
    pending.current = data;
    lock(true);
    warn("");
    try {
      async function reconcile() {
        const response = await fetch(url + "/" + data.Project, {
          cache: "no-store",
          redirect: "error",
        });
        if (response.status === 401 || response.status === 403)
          throw Error("denied");
        if (!response.ok) throw Error();
        const rows: Card[] = await response.json();
        if (!rows.some((c) => c.ID === data.ID && c.Title === data.Title))
          return false;
        display(rows);
        pending.current = null;
        uncertain(false);
        edit("");
        capture(data.Parent);
        return true;
      }
      if (retry && (await reconcile())) return;
      const res = await fetch(data.Create ? url + "/edit" : url, {
        method: "POST",
        cache: "no-store",
        redirect: "error",
        headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
        body: JSON.stringify(data),
      });
      if (res.status === 401 || res.status === 403) {
        if (!retry) pending.current = null;
        warn(
          t(
            "Access denied. Copy your title before signing in again.",
            "授权失效或权限不足，请复制标题后重新登录。",
          ),
        );
        return;
      }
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
      if (res.status !== 204 || !(await reconcile())) throw Error();
    } catch (e) {
      uncertain(true);
      if (e instanceof Error && e.message === "denied") {
        warn(
          t(
            "Access denied. Keep your draft until the save is verified.",
            "无权核对，请保留标题，等待确认保存结果。",
          ),
        );
        return;
      }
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
  const [stage, setStage] = useState(0),
    [owner, setOwner] = useState(""),
    [tag, setTag] = useState(initial.current.get("tag") || ""),
    [priority, setPriority] = useState(initial.current.get("priority") || "");
  const [scope, setScope] = useState(() => initial.current.get("scope") || ""),
    [history, setHistory] = useState(initial.current.has("history")),
    [all, setAll] = useState(initial.current.has("all"));
  const [menu, toggle] = useState(false),
    [expanded, expand] = useState(true);
  const input = useRef<HTMLInputElement>(null),
    finder = useRef<HTMLInputElement>(null);
  const trigger = useRef<HTMLElement | null>(null);
  const projectName = projects.find((p) => p.ID === project)?.Name;
  useEffect(() => {
    const old = document.title;
    document.title =
      (projectName || t("Project board", "项目看板")) + " · Witchup";
    function key(e: KeyboardEvent) {
      if (e.key === "Escape") toggle(false);
      if (
        e.key !== "/" ||
        e.ctrlKey ||
        e.altKey ||
        e.metaKey ||
        detail.current?.open ||
        (e.target as HTMLElement)?.closest(
          "input,textarea,select,[contenteditable]",
        )
      )
        return;
      e.preventDefault();
      finder.current?.focus();
    }
    function dismiss(event: Event) {
      if (event.target instanceof Element && !event.target.closest(".actions"))
        toggle(false);
    }
    window.addEventListener("pointerdown", dismiss);
    window.addEventListener("focusin", dismiss);
    window.addEventListener("keydown", key);
    return () => {
      window.removeEventListener("pointerdown", dismiss);
      window.removeEventListener("focusin", dismiss);
      window.removeEventListener("keydown", key);
      document.title = old;
    };
  }, [projectName]);
  function reset() {
    setState("");
    tree(false);
    setOwner("");
    setTag("");
    setPriority("");
    search("");
    setAll(false);
    setScope("");
    setHistory(false);
    setStage(0);
  }
  function capture(parent = scope) {
    reset();
    setScope(parent);
    toggle(false);
    requestAnimationFrame(() => {
      input.current?.focus();
      input.current?.scrollIntoView({ block: "nearest" });
    });
  }
  const byID = new Map(cards.map((c) => [c.ID, c]));
  const current = draft || byID.get(focus);
  useEffect(() => {
    if (!project || loading || readError || !synced) return;
    if (initial.current.has("ticket")) {
      const target = byID.get(initial.current.get("ticket")!);
      initial.current.delete("ticket");
      if (target) {
        show(target);
        return;
      }
      notify(t("Task unavailable", "任务不可用"));
    }
    const u = { searchParams: new URLSearchParams() };
    u.searchParams.set("project", project);
    if (
      panel &&
      initial.current.get("project") === project &&
      initial.current.has("change")
    )
      u.searchParams.set("change", initial.current.get("change")!);
    if (scope && !byID.has(scope)) {
      setScope("");
      return;
    }
    if (scope) u.searchParams.set("scope", scope);
    if (history) u.searchParams.set("history", "1");
    if (all) u.searchParams.set("all", "1");
    if (dense) u.searchParams.set("compact", "1");
    if (outline) u.searchParams.set("tree", "1");
    if (state) u.searchParams.set("state", state);
    if (priority) u.searchParams.set("priority", priority);
    if (tag) u.searchParams.set("tag", tag);
    if (focus && !draft) u.searchParams.set("ticket", focus);
    else u.searchParams.delete("ticket");
    window.history.replaceState(null, "", "#board?" + u.searchParams);
  }, [
    project,
    focus,
    loading,
    synced,
    draft,
    scope,
    state,
    all,
    dense,
    history,
    outline,
    priority,
    tag,
  ]);
  useEffect(() => {
    if (
      !project ||
      offline ||
      editing ||
      title ||
      busy ||
      loading ||
      focus ||
      menu ||
      panel ||
      readError
    )
      return;
    const id = setInterval(() => {
      if (!document.hidden) reload((v) => v + 1);
    }, 60000);
    return () => clearInterval(id);
  }, [
    project,
    offline,
    editing,
    title,
    busy,
    loading,
    focus,
    menu,
    panel,
    readError,
  ]);

  const [record, setRecord] = useState<Card | null>(null);
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    if (draft || !focus || !project || offline) return;
    const controller = new AbortController();
    setFailed(false);
    setRecord(null);
    async function readEvidence() {
      const res = await fetch(
        url + "/" + project + "/" + encodeURIComponent(focus),
        { cache: "no-store", redirect: "error", signal: controller.signal },
      );
      if (!res.ok) throw Error();
      const rows: Card[] = await res.json();
      if (rows.length !== 1 || rows[0].ID !== focus) throw Error();
      if (!controller.signal.aborted) setRecord(rows[0]);
    }
    readEvidence().catch(() => {
      if (!controller.signal.aborted) setFailed(true);
    });
    return () => controller.abort();
  }, [project, focus, offline, revision]);
  useEffect(() => {
    if (!title) return;
    const guard = (e: BeforeUnloadEvent) => {
      e.preventDefault();
      e.returnValue = true;
    };
    window.addEventListener("beforeunload", guard);
    return () => window.removeEventListener("beforeunload", guard);
  }, [title]);
  const children = (id: string) => cards.filter((c) => c.Parent === id);
  const chain: Card[] = [];
  for (let c = current; c?.Parent && byID.has(c.Parent); ) {
    c = byID.get(c.Parent);
    if (!c || chain.includes(c)) break;
    chain.unshift(c);
  }
  function show(c: Card) {
    setEditing(false);
    if (!detail.current?.open) {
      trigger.current = document.activeElement as HTMLElement;
      detail.current?.showModal();
    }
    inspect(c.ID);
    detail.current?.scrollTo(0, 0);
  }
  const name = (c: Card) =>
    c.Assignee === undefined
      ? t("Unavailable", "不可用")
      : c.Assignee === "Agent"
        ? t("Unknown agent", "未知 Agent")
        : c.Assignee
          ? (c.Historical ? t("Previous · ", "曾由 ") : "") + c.Assignee
          : t("Unassigned", "未分配");
  const needs = t("Needs you", "需要你"),
    board = t("Board", "看板");
  const unfinished = unfinishedParents(
    cards,
    (c) => c.State,
    (c) => c.Parent,
  );
  function reason(c: Card) {
    if (c.Archived || ["done", "cancelled"].includes(c.State)) return "";
    if (c.State === "blocked") return labels.blocked;
    if (c.Attention === "connection" && !c.Historical)
      return t("Connection issue", "连接异常");
    if (c.Attention === "decision" && !c.Historical)
      return t("Decision needed", "等待决定");
    if (
      c.Attention === "awaiting_human" &&
      !c.Historical &&
      !unfinished.has(c.ID)
    )
      return t("Ready for review", "等待人工验收");
    return "";
  }
  const queue = cards.filter(reason);
  const scoped = boardScope(
    cards.map((c) => ({
      ...c,
      id: c.ID,
      parent_ticket_id: c.Parent,
      state: c.State,
      archived: c.Archived,
    })),
    [],
    {
      parentId: scope || null,
      history,
      view:
        outline || state || all || query.trim() || owner || priority || tag
          ? "aggregate"
          : "level",
    },
  );
  const visible = scoped.filter(
    (c) =>
      (!state || c.State === state) &&
      (!owner || name(c) === owner) &&
      (!tag || c.Tags?.includes(tag)) &&
      (!priority || priority === c.Priority) &&
      [c.Key, c.Title, c.Description]
        .join(" ")
        .toLowerCase()
        .includes(query.trim().toLowerCase()),
  );
  const dragging = useRef("");
  const movable =
    !title &&
    !busy &&
    !loading &&
    !history &&
    !all &&
    !query &&
    !tag &&
    !priority &&
    !owner &&
    !state &&
    !offline;
  async function reorder(source: Card, target: Card, direction: number) {
    if (
      !movable ||
      !source.Editable ||
      source.Parent !== target.Parent ||
      source.State !== target.State ||
      source === target
    )
      return;
    const expected = cards
      .filter((x) => x.Parent === source.Parent && x.State === source.State)
      .map((x) => x.ID);
    lock(true);
    try {
      const response = await fetch(url + "/edit", {
        method: "POST",
        cache: "no-store",
        redirect: "error",
        headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
        body: JSON.stringify({
          ID: source.ID,
          Project: project,
          Request: crypto.randomUUID(),
          Version: source.Version,
          Title: source.Title,
          Description: source.Description,
          Priority: source.Priority,
          Tags: source.Tags,
          Placement: {
            Anchor: target.ID,
            After: direction > 0,
            Expected: expected,
          },
        }),
      });
      if (response.status !== 204) throw Error();
      notify(t("Order updated", "排序已更新"));
    } catch {
      notify(
        t(
          "Check the refreshed order before trying again.",
          "请核对刷新后的顺序再试。",
        ),
      );
    } finally {
      lock(false);
      reload((v) => v + 1);
    }
  }
  const hierarchy: Card[] = [];
  if (outline) {
    const groups = new Map<string, Card[]>(),
      seen = new Set<string>();
    for (const c of cards) {
      const key = c.Parent || "";
      const list = groups.get(key) || [];
      list.push(c);
      groups.set(key, list);
    }
    const selected = new Set(visible.map((c) => c.ID));
    const stack = [...(groups.get(scope) || [])].reverse();
    while (stack.length) {
      const c = stack.pop()!;
      if (seen.has(c.ID)) continue;
      seen.add(c.ID);
      if (selected.has(c.ID)) hierarchy.push(c);
      if (!fold.includes(c.ID) || !selected.has(c.ID))
        stack.push(...[...(groups.get(c.ID) || [])].reverse());
    }
  }
  const lanes = columns.map((group) =>
    visible.filter((c) => group.includes(c.State)),
  );
  function filter(
    label: string,
    values: string[],
    value: string,
    change: (v: string) => void,
  ) {
    return (
      <select
        aria-label={label}
        value={value}
        onChange={(e) => change(e.target.value)}
      >
        <option value="">{label}</option>
        {[...new Set(values.filter(Boolean))].sort().map((v) => (
          <option key={v}>{v}</option>
        ))}
      </select>
    );
  }
  useEffect(() => {
    if (!query.trim() && !owner && !priority && !tag && !state) return;
    const first = lanes.findIndex((lane) => lane.length > 0);
    if (first >= 0 && !lanes[stage].length) setStage(first);
  }, [query, owner, priority, tag, scope, all, history, state]);
  const ready = !offline && !loading && !!project && !readError;
  const count = ready ? queue.length + (retry ? 1 : 0) : "—";
  const logo = (prefix: string) => (
    <span
      aria-hidden="true"
      dangerouslySetInnerHTML={{
        __html: mark
          .replaceAll('id="', 'id="' + prefix)
          .replaceAll("url(#", "url(#" + prefix)
          .replace('aria-labelledby="logo-title"', ""),
      }}
    />
  );
  const calendar = (
      <a
        href={project ? "#calendar?project=" + project : "#calendar"}
        onClick={(e) => {
          if (
            title &&
            !window.confirm(
              t(
                "Leave the board and discard this unsaved title?",
                "离开看板并放弃未保存的标题？",
              ),
            )
          )
            e.preventDefault();
        }}
      >
        {t("Calendar", "日历")}
      </a>
    ),
    account = <a href="/owner/">{t("Account & sign out", "账户与退出登录")}</a>;
  function jump(id: string) {
    document.getElementById(id)?.scrollIntoView({ block: "start" });
  }
  function meta(c: Card) {
    const kids = children(c.ID);
    return (
      <span className="card-meta">
        <span className="assignee">
          <span className={"avatar " + (!c.Assignee ? "unassigned" : "")}>
            {(c.Assignee || t("U", "未"))[0].toUpperCase()}
          </span>
          {name(c)}
        </span>
        <span
          className={
            "badge " +
            (c.State === "blocked"
              ? "blocked"
              : c.State === "done"
                ? "complete"
                : "")
          }
        >
          {labels[c.State] || c.State}
        </span>
        {c.Tags?.map((tag) => (
          <span key={tag} className="badge">
            {tag}
          </span>
        ))}
        {c.Priority && <span>{c.Priority}</span>}
        {c.Archived && <span>{t("Archived", "已归档")}</span>}
        {!!kids.length && (
          <span>
            {t("Done", "完成")} {kids.filter((k) => k.State === "done").length}/
            {kids.length}
          </span>
        )}
      </span>
    );
  }
  return (
    <div className="project-board" data-dense={dense}>
      <aside className="rail">
        <div className="brand">{logo("rail")}witchup</div>
        <div className="rail-content">
          <div className="workspace">
            <span className="workspace-icon">◇</span>
            <div>
              {t("Personal workspace", "个人工作区")}
              <small>Witchup Hub</small>
            </div>
          </div>
          <nav>
            <p>{t("Project", "项目")}</p>
            <a
              className="selected"
              href="#board"
              onClick={(e) => {
                e.preventDefault();
                jump("work");
              }}
            >
              ◫　{board}
            </a>
            <a
              href="#board"
              onClick={(e) => {
                e.preventDefault();
                expand(true);
                jump("queue");
              }}
            >
              ▱　{needs}
              <span className="rail-count">{count}</span>
            </a>
            {calendar}
          </nav>
        </div>
        <div className="rail-bottom">
          <span className="avatar owner">O</span>
          <div>
            Owner<small>{account}</small>
          </div>
        </div>
      </aside>
      <section>
        <div className="topbar">
          <strong className="mobile-brand">{logo("mob")}Witchup</strong>
          <div className="crumb">
            <span>{t("Personal workspace", "个人工作区")}　›</span>
            <select
              aria-label={t("Project", "项目")}
              value={project}
              disabled={loading || busy || retry || !!title || offline}
              onChange={(e) => {
                reset();
                display([]);
                notify("");
                select(e.target.value);
                choose(e.target.value);
              }}
            >
              {project && !projects.some((p) => p.ID === project) && (
                <option value={project}>{t("Unavailable", "不可用")}</option>
              )}
              {projects.map((p) => (
                <option key={p.ID} value={p.ID}>
                  {p.Name}
                </option>
              ))}
            </select>
          </div>
          <div className="actions">
            <button
              disabled={busy || offline || loading}
              onClick={() => reload((v) => v + 1)}
            >
              {t("Refresh", "刷新")}
            </button>
            <button
              className="icon-button"
              aria-label={t("Menu", "菜单")}
              aria-expanded={menu}
              onClick={() => toggle(!menu)}
            >
              <svg
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.8"
                strokeLinecap="round"
              >
                <path d="M4 6h16M4 12h16M4 18h16" />
              </svg>
            </button>
            {menu && (
              <div className="pop">
                <div className="mobile-links">
                  {calendar}
                  {account}
                </div>
                <button
                  disabled={offline || busy || !!title}
                  onClick={() => {
                    toggle(false);
                    manage(true);
                  }}
                >
                  {t("Projects & documents", "项目与文档")}
                </button>
                <button
                  disabled={!ready || !!title}
                  onClick={() => create(scope || null)}
                >
                  {t("New task with details", "完整新建任务")}
                </button>
                {creations(sessionID, project).map((item) => (
                  <button
                    key={item.id}
                    disabled={busy || !!title}
                    onClick={() => create(item.parent || null, item.id)}
                  >
                    {t("Resume draft", "继续草稿")} ·{" "}
                    {item.title || item.id.slice(0, 8)}
                  </button>
                ))}
                <select
                  aria-label={t("Status", "状态")}
                  value={state}
                  onChange={(e) => {
                    setState(e.target.value);
                    if (e.target.value === "cancelled") setHistory(true);
                  }}
                >
                  <option value="">{t("All states", "全部状态")}</option>
                  {Object.entries(labels).map(([v, n]) => (
                    <option key={v} value={v}>
                      {n}
                    </option>
                  ))}
                </select>
                <label>
                  <input
                    type="checkbox"
                    checked={outline}
                    onChange={(e) => tree(e.target.checked)}
                  />
                  {t("Task tree", "任务树")}
                </label>
                <label>
                  <input
                    type="checkbox"
                    checked={dense}
                    onChange={(e) => compact(e.target.checked)}
                  />
                  {t("Compact", "紧凑显示")}
                </label>
                <button
                  onClick={() => {
                    const blob = URL.createObjectURL(
                      new Blob(
                        [
                          JSON.stringify(
                            { project: projectName, cards },
                            null,
                            2,
                          ),
                        ],
                        { type: "application/json" },
                      ),
                    );
                    const a = document.createElement("a");
                    a.href = blob;
                    a.download = "witchup-board.json";
                    a.click();
                    setTimeout(() => URL.revokeObjectURL(blob), 1000);
                  }}
                  disabled={!ready}
                >
                  {t("Export board JSON", "导出看板 JSON")}
                </button>
                {synced > 0 && (
                  <small>
                    {t("Synced ", "上次同步 ")}
                    {new Date(synced).toLocaleTimeString()}
                  </small>
                )}
                <select
                  aria-label={t("Language", "语言")}
                  value={language().startsWith("zh") ? "zh" : "en"}
                  disabled={!!title || busy}
                  onChange={(e) => {
                    localStorage.setItem("witchup-language", e.target.value);
                    location.reload();
                  }}
                >
                  <option value="zh">简体中文</option>
                  <option value="en">English</option>
                </select>
                <Install onPrompt={() => toggle(false)} />
                {filter(
                  t("All priorities", "所有优先级"),
                  cards.map((c) => c.Priority),
                  priority,
                  setPriority,
                )}
                {filter(
                  t("All tags", "所有标签"),
                  cards.flatMap((c) => c.Tags ?? []),
                  tag,
                  setTag,
                )}
                <label>
                  <input
                    type="checkbox"
                    checked={history}
                    onChange={(e) => setHistory(e.target.checked)}
                  />
                  {t("Archived & cancelled", "含归档与取消")}
                </label>
                <label>
                  <input
                    type="checkbox"
                    checked={all}
                    onChange={(e) => setAll(e.target.checked)}
                  />
                  {t("Include descendants", "包含下级")}
                </label>
                <button
                  onClick={() => {
                    reset();
                    toggle(false);
                  }}
                >
                  {t("Reset filters", "重置筛选")}
                </button>
              </div>
            )}
          </div>
        </div>
        <div className="content">
          <div className="heading">
            <h1>{t("Project board", "项目看板")}</h1>
            <button
              className="primary"
              disabled={!ready}
              onClick={() => capture()}
            >
              ＋ {t("Add task", "添加任务")}
            </button>
          </div>
          {project && !offline && <Devices key={project} csrf={csrf} project={project}/>}
          {offline && (
            <p role="status">
              {t(
                "Offline. Reconnect to load the board.",
                "当前离线，联网后可查看看板。",
              )}
            </p>
          )}
          {loading && !offline && (
            <p role="status">{t("Loading…", "加载中…")}</p>
          )}
          {notice && <p role="status">{notice}</p>}
          {readError && <p role="alert">{readError}</p>}
          {!project && !loading && !readError && (
            <p>{t("No active projects", "没有可用项目")}</p>
          )}
          {project && (
            <>
              <section className="attention" id="queue">
                <div className="attention-heading">
                  <span className="attention-icon">
                    <svg
                      viewBox="0 0 24 24"
                      fill="none"
                      stroke="currentColor"
                      strokeWidth="1.6"
                      strokeLinejoin="round"
                    >
                      <path d="M2 12l3-8h14l3 8v7H2zM2 12h6l2 3h4l2-3h6" />
                    </svg>
                  </span>
                  <h2>{needs}</h2>
                  <span className="badge attention-count">{count}</span>
                  <button
                    className="collapse icon-button"
                    aria-label={needs}
                    aria-expanded={expanded}
                    onClick={() => expand(!expanded)}
                  >
                    {expanded ? "⌄" : "›"}
                  </button>
                </div>
                {ready && expanded && (
                  <div className="queue">
                    {retry && (
                      <button className="queue-row" onClick={() => capture()}>
                        ⚠<strong>{t("Save unconfirmed", "保存待核对")}</strong>
                        {t("Retry", "重试")}
                      </button>
                    )}
                    {queue.map((c) => (
                      <button
                        key={c.ID}
                        className="queue-row"
                        onClick={() => show(c)}
                      >
                        <span
                          className={
                            "queue-symbol " +
                            (c.State === "blocked" ? "blocked" : "")
                          }
                        >
                          {c.State === "blocked" ? "⚠" : "✓"}
                        </span>
                        <span className="queue-text">
                          <strong>{c.Title}</strong>
                          <small>
                            {reason(c)} · {c.Reason || c.Key}
                          </small>
                        </span>
                        <span className="queue-action">
                          {c.State === "blocked"
                            ? t("Review blocker", "查看阻塞")
                            : t("Review evidence", "查看依据")}{" "}
                          ›
                        </span>
                      </button>
                    ))}
                  </div>
                )}
              </section>
              <section className="work" id="work">
                {(scope ||
                  all ||
                  priority ||
                  tag ||
                  history ||
                  state ||
                  outline) && (
                  <button className="primary" onClick={reset}>
                    ↑ {board} ·{" "}
                    {byID.get(scope)?.Title ||
                      [
                        labels[state],
                        outline ? t("Task tree", "任务树") : "",
                        priority,
                        tag,
                        history ? t("History", "历史") : "",
                        all ? t("All levels", "全部层级") : "",
                      ]
                        .filter(Boolean)
                        .join(" / ")}
                  </button>
                )}
                <div className="board-toolbar">
                  <div className="board-label">
                    <h2>{board}</h2>
                    <span id="board-count">
                      {ready ? visible.length : "—"} {t("tasks", "项")}
                    </span>
                  </div>
                  <div className="tools">
                    <label className="search">
                      <svg
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        strokeWidth="1.7"
                      >
                        <circle cx="10" cy="10" r="7" />
                        <path d="M15 15L21 21" />
                      </svg>
                      <input
                        type="search"
                        ref={finder}
                        aria-label={t("Search tickets", "搜索票据")}
                        placeholder={t("Find a task…", "搜索任务…")}
                        value={query}
                        onChange={(e) => search(e.target.value)}
                      />
                      <kbd>/</kbd>
                    </label>
                    <div className="filter">
                      <span>
                        <svg
                          viewBox="0 0 24 24"
                          fill="none"
                          stroke="currentColor"
                          strokeWidth="1.6"
                        >
                          <path d="M3 7h18M3 17h18M8 4v6M16 14v6" />
                        </svg>
                      </span>
                      {filter(
                        t("All owners", "全部负责人"),
                        cards.map(name),
                        owner,
                        setOwner,
                      )}
                    </div>
                  </div>
                </div>
                {outline && (
                  <div className="outline">
                    {!hierarchy.length && (
                      <p>{t("No matching tasks", "没有符合条件的任务")}</p>
                    )}
                    {hierarchy.map((c) => {
                      let p = c.Parent,
                        depth = 0;
                      const seen = new Set<string>();
                      while (p && byID.has(p) && !seen.has(p)) {
                        seen.add(p);
                        depth++;
                        p = byID.get(p)?.Parent || null;
                      }
                      return (
                        <div
                          key={c.ID}
                          style={{
                            paddingInlineStart: Math.min(depth, 6) * 12,
                          }}
                        >
                          {children(c.ID).length > 0 && (
                            <button
                              aria-expanded={!fold.includes(c.ID)}
                              onClick={() =>
                                collapse(
                                  fold.includes(c.ID)
                                    ? fold.filter((id) => id !== c.ID)
                                    : [...fold, c.ID],
                                )
                              }
                            >
                              {fold.includes(c.ID) ? "＋" : "−"}
                            </button>
                          )}
                          <button onClick={() => show(c)}>
                            {c.Key} · {c.Title} · {labels[c.State]}
                          </button>
                        </div>
                      );
                    })}
                  </div>
                )}
                <div className="stages">
                  {stages.map((s, i) => (
                    <button
                      key={s}
                      aria-pressed={i === stage}
                      onClick={() => setStage(i)}
                    >
                      {labels[s]}{" "}
                      <span className="badge">
                        {ready ? lanes[i].length : "—"}
                      </span>
                    </button>
                  ))}
                </div>
                <div className="columns">
                  {lanes.map((lane, i) => (
                    <section
                      key={i}
                      className="column"
                      data-active={stage === i ? "" : undefined}
                    >
                      <header>
                        <i
                          className={"stage-dot " + ["", "doing", "done"][i]}
                        />
                        <h3>{labels[stages[i]]}</h3>
                        <span className="badge">
                          {ready ? lane.length : "—"}
                        </span>
                      </header>
                      {!i && (
                        <>
                          <form
                            className="capture"
                            onSubmit={(e) => {
                              e.preventDefault();
                              void save();
                            }}
                          >
                            ＋
                            <input
                              ref={input}
                              aria-label={t("New ticket", "新建票据")}
                              placeholder={
                                scope
                                  ? t("Add a subtask…", "添加子任务…")
                                  : t("Add a task…", "记录待办…")
                              }
                              maxLength={200}
                              readOnly={busy || retry || loading || !!readError}
                              value={title}
                              onChange={(e) => {
                                warn("");
                                edit(e.target.value);
                              }}
                            />
                            <button
                              className="icon-button"
                              aria-label={
                                retry ? t("Retry", "重试") : t("Add", "添加")
                              }
                              disabled={!ready || busy || !title.trim()}
                            >
                              {retry ? t("Retry", "重试") : "↵"}
                            </button>
                          </form>
                          {(retry || (readError && title)) && (
                            <button
                              type="button"
                              className="discard-title"
                              disabled={busy}
                              onClick={abandon}
                            >
                              {t("Discard draft", "放弃草稿")}
                            </button>
                          )}
                          {error && (
                            <p className="capture-error" role="alert">
                              {error}
                            </p>
                          )}
                        </>
                      )}
                      <div className="cards">
                        {ready &&
                          lane.map((c, index) => (
                            <button
                              className="card"
                              draggable={movable && c.Editable}
                              onDragStart={(e) => {
                                dragging.current = c.ID;
                                e.dataTransfer.setData("text/plain", c.Key);
                              }}
                              onDragEnd={() => (dragging.current = "")}
                              onDragOver={(e) => {
                                if (dragging.current) e.preventDefault();
                              }}
                              onDrop={(e) => {
                                e.preventDefault();
                                const source = byID.get(dragging.current);
                                dragging.current = "";
                                if (source)
                                  void reorder(
                                    source,
                                    c,
                                    e.clientY <
                                      e.currentTarget.getBoundingClientRect()
                                        .top +
                                        e.currentTarget.offsetHeight / 2
                                      ? -1
                                      : 1,
                                  );
                              }}
                              onKeyDown={(e) => {
                                if (
                                  !e.altKey ||
                                  !["ArrowUp", "ArrowDown"].includes(e.key)
                                )
                                  return;
                                e.preventDefault();
                                const step = e.key === "ArrowUp" ? -1 : 1;
                                const siblings = lane.filter(
                                  (x) =>
                                    x.Parent === c.Parent &&
                                    x.State === c.State,
                                );
                                const target =
                                  siblings[siblings.indexOf(c) + step];
                                if (target) void reorder(c, target, step);
                              }}
                              aria-label={[
                                c.Key,
                                c.Title,
                                name(c),
                                labels[c.State],
                                ...(c.Tags || []),
                                c.Priority,
                              ]
                                .filter(Boolean)
                                .join(" · ")}
                              key={c.ID}
                              onClick={() => show(c)}
                            >
                              <span className="task-key">{c.Key}</span>
                              {c.Due && (
                                <time
                                  dateTime={c.Due}
                                  className={
                                    new Date(c.Due + "T23:59:59") <
                                      new Date() && c.State !== "done"
                                      ? "late"
                                      : ""
                                  }
                                >
                                  {c.Due}
                                </time>
                              )}
                              <strong className="card-title">{c.Title}</strong>
                              {meta(c)}
                            </button>
                          ))}
                        {ready && !lane.length && (
                          <p className="empty">
                            {t("No matching tasks", "没有符合条件的任务")}
                          </p>
                        )}
                      </div>
                    </section>
                  ))}
                </div>
              </section>
            </>
          )}
        </div>
      </section>
      {panel && (
        <WorkspacePanel
          csrf={csrf}
          project={project}
          close={() => {
            manage(false);
            reload((v) => v + 1);
          }}
        />
      )}
      <dialog
        className="detail"
        aria-labelledby="board-detail-title"
        ref={detail}
        onCancel={(e) => {
          if (editing) e.preventDefault();
        }}
        onClose={() => {
          setEditing(false);
          inspect("");
          newDraft(null);
          trigger.current?.focus({ preventScroll: true });
        }}
      >
        {current && (
          <>
            <div className="detail-header">
              <small>
                {projectName} · {current.Key}
              </small>
              <button
                disabled={editing}
                onClick={() => detail.current?.close()}
              >
                {t("Close", "关闭")}
              </button>
            </div>
            {!editing &&
              chain.map((c) => (
                <button key={c.ID} onClick={() => show(c)}>
                  ↑ {c.Title}
                </button>
              ))}
            <h1 id="board-detail-title">
              {draft ? t("New task", "新建任务") : current.Title}
            </h1>
            {meta(current)}
            {!editing && !current.Archived && <VaultTask key={current.ID} csrf={csrf} project={project} task={current.ID} title={current.Title}/>}
            {editing ? (
              <EditTicket
                key={current.ID}
                sessionID={sessionID}
                card={current}
                cards={cards}
                creating={!!draft}
                project={project}
                csrf={csrf}
                cancel={() =>
                  draft ? detail.current?.close() : setEditing(false)
                }
                saved={(next) => {
                  if (
                    draft ||
                    next.Parent !== current.Parent ||
                    next.State !== current.State ||
                    next.Archived !== current.Archived ||
                    next.Rank !== current.Rank
                  ) {
                    detail.current?.close();
                    reset();
                    setScope(next.Parent || "");
                    setHistory(next.Archived || next.State === "cancelled");
                    setStage(next.State === "cancelled" ? 2 : 0);
                    reload((v) => v + 1);
                    return;
                  }
                  display((rows) =>
                    rows.map((c) => (c.ID === next.ID ? next : c)),
                  );
                  setRecord(next);
                  setEditing(false);
                }}
              />
            ) : (
              <>
                <p>{current.Description}</p>
                {current.CanStop && !current.Archived && !offline && (
                  <button
                    disabled={!ready}
                    onClick={async () => {
                      const note = prompt(
                        t(
                          "Close as-is and keep the recorded checks? This stops the Hub execution only. Note (optional)",
                          "按现状关闭并保留已有验证记录？仅停止 Hub 执行记录，外部进程可能仍在运行。说明（选填）",
                        ),
                      );
                      if (note === null) return;
                      try {
                        const res = await fetch("/app/board/workspace", {
                          method: "POST",
                          headers: {
                            "Content-Type": "application/json",
                            "X-CSRF-Token": csrf,
                          },
                          body: JSON.stringify({
                            Action: "stop",
                            Project: project,
                            ID: current.ID,
                            Version: current.Version,
                            Note: note,
                          }),
                        });
                        if (!res.ok) throw Error();
                        detail.current?.close();
                        setHistory(true);
                      } catch {
                        warn(
                          t(
                            "Check the refreshed task before retrying",
                            "重试前请核对刷新后的任务状态",
                          ),
                        );
                      } finally {
                        reload((v) => v + 1);
                      }
                    }}
                  >
                    {t("Close as-is", "按现状关闭")}
                  </button>
                )}
                {current.State === "done" && !offline && (
                  <ResultReviews
                    key={current.ID}
                    project={project}
                    ticket={current.ID}
                    csrf={csrf}
                  />
                )}
                {record?.ID === current.ID && !!record.Activity?.length && (
                  <details className="detail-review">
                    <summary>
                      {t("Activity & agent updates", "活动与 Agent 进度")} ·{" "}
                      {record.Activity.length}
                    </summary>
                    {record.Activity.map((line, i) => (
                      <p key={i}>{line}</p>
                    ))}
                  </details>
                )}
                <div className="task-actions">
                  {current.Due && <time>{current.Due}</time>}
                  {!current.Archived &&
                    (!current.Assignee || current.Historical) &&
                    ["todo", "backlog", "in_progress"].includes(
                      current.State,
                    ) && (
                      <button
                        disabled={!ready || !!title}
                        onClick={() => create(current.ID)}
                      >
                        {t("Add subtask", "添加子任务")}
                      </button>
                    )}
                  <button
                    disabled={!ready || !!title}
                    onClick={() => create(current.Parent)}
                  >
                    {t("Add sibling", "添加同级任务")}
                  </button>
                  <a href={"/owner/#" + project + "/" + current.ID}>
                    {t("Evidence", "证据链")}
                  </a>
                  <button
                    onClick={() =>
                      navigator.clipboard.writeText(location.href).then(
                        () => notify(t("Copied", "链接已复制")),
                        () =>
                          notify(t("Copy the address bar", "请复制地址栏链接")),
                      )
                    }
                  >
                    {t("Copy link", "复制链接")}
                  </button>
                </div>
                {(current.Editable || current.Restorable) && (
                  <button
                    className="edit-open"
                    disabled={!ready}
                    onClick={() => setEditing(true)}
                  >
                    {t("Edit task", "编辑任务")}
                  </button>
                )}
              </>
            )}
            {current.Attention && !reason(current) && (
              <p>
                {t("Imported notice", "迁移时的提示")} ·{" "}
                {current.Reason || current.Attention}
              </p>
            )}
            {reason(current) && (
              <section className="detail-review">
                <h2>{reason(current)}</h2>
                <p>{current.Reason}</p>
              </section>
            )}
            {!draft && current.Native && (
              <p>
                {current.Prepared
                  ? t(
                      "General task prepared. Claim depends on current documents, hierarchy and dependencies.",
                      "普通任务已准备，认领仍需满足最新文档、层级和依赖条件。",
                    )
                  : t("Unprepared task", "尚未准备执行")}
              </p>
            )}
            {current.Resources && (
              <section className="detail-review">
                <h2>{t("References", "参考资料")}</h2>
                {current.Resources.split("\n").map((v, i) => (
                  <p key={i}>
                    {/^https?:\/\/[^\s]+$/i.test(v) ? (
                      <a href={v} target="_blank" rel="noopener noreferrer">
                        {v}
                      </a>
                    ) : (
                      v
                    )}
                  </p>
                ))}
              </section>
            )}
            {current.Tools && (
              <section className="detail-review">
                <h2>Skills · MCP</h2>
                <p>{current.Tools}</p>
              </section>
            )}
            {!!current.Specs?.length && (
              <p>
                {t("Linked specs", "关联规格")} · {current.Specs.length}
              </p>
            )}
            {current.Dependencies?.map((id) => (
              <button
                key={id}
                disabled={editing || !byID.has(id)}
                onClick={() => show(byID.get(id)!)}
              >
                {t("Depends on", "依赖")} · {byID.get(id)?.Title || id} ·{" "}
                {labels[byID.get(id)?.State || ""]}
              </button>
            ))}
            {current.Progress && (
              <>
                <h2>{t("Progress", "执行进度")}</h2>
                <p>{current.Progress}</p>
              </>
            )}
            {!draft && (
              <TicketContributions
                key={"contributions-" + current.ID}
                ticket={current.ID}
                project={project}
              />
            )}
            {!!current.Criteria?.length && (
              <section className="detail-review">
                <h2>{t("Acceptance criteria", "验收标准")}</h2>
                <ul>
                  {current.Criteria.map((x, i) => (
                    <li key={i}>{x}</li>
                  ))}
                </ul>
              </section>
            )}
            {offline || failed ? (
              <p role="alert">
                {t("Evidence unavailable", "暂时无法读取证据")}
              </p>
            ) : record?.ID !== focus ? (
              <p role="status">{t("Loading evidence…", "读取证据中…")}</p>
            ) : record.Evidence?.length ? (
              <details open className="detail-review">
                <summary>{t("Evidence by criterion", "逐项验收记录")}</summary>
                {record.Evidence.map((line, i) => (
                  <p key={i}>{line}</p>
                ))}
              </details>
            ) : (
              <p>{t("No criterion evidence on file", "暂无逐项验收记录")}</p>
            )}
            {(current.Summary || current.Commit) && (
              <section className="detail-review">
                <h2>{t("Recorded evidence", "已记录的证据")}</h2>
                <p>{current.Summary}</p>
                <code>{current.Commit}</code>
              </section>
            )}
            {children(current.ID).length > 0 &&
              ["todo", "in_progress"].includes(current.State) && (
                <section className="detail-review">
                  <p>
                    {current.Manual
                      ? t("Owner review required", "等待本人验收")
                      : current.Criteria.length
                        ? t(
                            "Check parent criteria once children finish",
                            "子任务完成后由 AI 核验父卡要求",
                          )
                        : t(
                            "Closes after child results are verified",
                            "子任务成果核验后自动收口",
                          )}
                  </p>
                  {!current.Manual && (
                    <button
                      disabled={!ready}
                      onClick={async () => {
                        if (
                          !confirm(
                            t(
                              "Require your own acceptance for this parent?",
                              "将这张父卡设为必须由你本人验收？",
                            ),
                          )
                        )
                          return;
                        try {
                          const r = await fetch("/app/board/workspace", {
                            method: "POST",
                            headers: {
                              "Content-Type": "application/json",
                              "X-CSRF-Token": csrf,
                            },
                            body: JSON.stringify({
                              Action: "manual",
                              Project: project,
                              ID: current.ID,
                              Version: current.Version,
                            }),
                          });
                          if (!r.ok) throw Error();
                        } catch {
                          warn(
                            t(
                              "Check the refreshed review setting",
                              "请核对刷新后的验收设置",
                            ),
                          );
                        } finally {
                          reload((v) => v + 1);
                        }
                      }}
                    >
                      {t("Require my acceptance", "指定本人验收")}
                    </button>
                  )}
                </section>
              )}
            {!!children(current.ID).length && (
              <button
                onClick={() => {
                  reset();
                  setScope(current.ID);
                  const index = columns.findIndex((states) =>
                    children(current.ID).some(
                      (k) =>
                        !k.Archived &&
                        k.State !== "cancelled" &&
                        states.includes(k.State),
                    ),
                  );
                  if (index >= 0) setStage(index);
                  detail.current?.close();
                  jump("work");
                }}
              >
                {t("Browse subtasks", "浏览子任务")} ›
              </button>
            )}
            {children(current.ID).map((c) => (
              <button key={c.ID} className="card" onClick={() => show(c)}>
                ↳ {c.Title} · {labels[c.State]}
              </button>
            ))}
          </>
        )}
      </dialog>
    </div>
  );
}

function EditTicket({
  cards,
  creating,
  sessionID,
  card,
  project,
  csrf,
  cancel,
  saved,
}: {
  card: Card;
  cards: Card[];
  creating: boolean;
  sessionID: string;
  project: string;
  csrf: string;
  cancel: () => void;
  saved: (c: Card) => void;
}) {
  const [resources, setResources] = useState(card.Resources || ""),
    [tools, setTools] = useState(card.Tools || "");
  const [criteria, requireText] = useState(card.Criteria.join("\n")),
    [prepared, prepare] = useState(!!card.Prepared),
    [refs, link] = useState(card.Specs || []),
    [deps, depend] = useState(card.Dependencies || []),
    [specs, listSpecs] = useState<{ id: string; title: string }[]>([]);
  useEffect(() => {
    if (!creating && !card.Native) return;
    const ctrl = new AbortController();
    fetch(url + "/workspace/specs/" + project, {
      cache: "no-store",
      redirect: "error",
      signal: ctrl.signal,
    })
      .then((r) => r.json())
      .then((rows) =>
        listSpecs(
          rows.filter(
            (x: { kind: string; published: number; archived: boolean }) =>
              x.kind === "spec" && x.published && !x.archived,
          ),
        ),
      )
      .catch(() => {});
    return () => ctrl.abort();
  }, [project]);
  const [archived, archive] = useState(card.Archived);
  const [parent, reparent] = useState(card.Parent || ""),
    [due, deadline] = useState(card.Due || ""),
    [state, transition] = useState(card.Restorable ? "todo" : card.State),
    [rank, order] = useState(card.Rank || 0);
  const [title, setTitle] = useState(card.Title),
    [description, setDescription] = useState(card.Description),
    [priority, setPriority] = useState(card.Priority),
    [tags, setTags] = useState(card.Tags.join("\n"));
  const [busy, setBusy] = useState(false),
    [message, notify] = useState(""),
    [pending, keep] = useState("");
  const locked = busy || !!pending;
  const editorKey = draftKey(
    sessionID,
    project,
    creating ? "create" : "edit",
    card.ID,
  );
  const restored = useRef(false);
  useEffect(() => {
    if (restored.current) return;
    restored.current = true;
    const saved = readSession(editorKey, sessionID);
    if (saved?.project !== project || saved.id !== card.ID) return;
    if (saved.version !== card.Version && !saved.pending) {
      notify(
        t(
          "A newer version exists. Your draft is available below.",
          "已有更新版本，可在下方查看旧草稿。",
        ),
      );
      return;
    }
    setTitle(saved.title);
    setDescription(saved.description);
    setTags(saved.tags);
    archive(saved.archived ?? card.Archived);
    setPriority(saved.priority);
    deadline(saved.due);
    order(saved.rank);
    reparent(saved.parent);
    transition(saved.state);
    requireText(saved.criteria);
    setResources(saved.resources || "");
    setTools(saved.tools || "");
    prepare(saved.prepared);
    link(saved.refs);
    depend(saved.deps);
    keep(saved.pending);
    notify(
      t("Draft restored. Check before saving.", "已恢复草稿，请核对后保存。"),
    );
  }, []);
  const [prior, showPrior] = useState(() => readSession(editorKey, sessionID));
  function stash(request = pending) {
    try {
      sessionStorage.setItem(
        editorKey,
        JSON.stringify({
          sessionID,
          project,
          id: card.ID,
          version: card.Version,
          archived,
          title,
          description,
          priority,
          tags,
          parent,
          state,
          due,
          rank,
          criteria,
          resources,
          tools,
          prepared,
          refs,
          deps,
          pending: request,
        }),
      );
    } catch {
      notify(
        t("Draft not stored. Keep this tab open.", "无法暂存，请勿关闭页面。"),
      );
    }
  }
  useEffect(() => {
    if (!restored.current) return;
    if (prior?.id === card.ID && prior.version !== card.Version) return;
    if (
      archived !== card.Archived ||
      title !== card.Title ||
      description !== card.Description ||
      priority !== card.Priority ||
      tags !== card.Tags.join("\n") ||
      pending ||
      parent !== (card.Parent || "") ||
      state !== card.State ||
      due !== card.Due ||
      rank !== card.Rank ||
      criteria !== card.Criteria.join("\n") ||
      resources !== (card.Resources || "") ||
      tools !== (card.Tools || "") ||
      prepared !== !!card.Prepared ||
      refs.join() !== (card.Specs || []).join() ||
      deps.join() !== (card.Dependencies || []).join()
    )
      stash();
  }, [
    archived,
    title,
    description,
    priority,
    tags,
    parent,
    state,
    due,
    rank,
    criteria,
    resources,
    tools,
    prepared,
    refs,
    deps,
    pending,
    prior,
  ]);
  function clearDraft() {
    if (readSession(editorKey, sessionID)?.id === card.ID)
      sessionStorage.removeItem(editorKey);
  }
  useEffect(() => {
    const guard = (e: BeforeUnloadEvent) => {
      e.preventDefault();
      e.returnValue = true;
    };
    window.addEventListener("beforeunload", guard);
    return () => window.removeEventListener("beforeunload", guard);
  }, []);
  async function submit() {
    if (busy) return;
    const body =
      pending ||
      JSON.stringify({
        ID: card.ID,
        ...(creating || card.Native
          ? {
              Plan: {
                Criteria: criteria
                  .split("\n")
                  .map((v) => v.trim())
                  .filter(Boolean),
                Resources: resources,
                Tools: tools,
                Prepared: prepared,
                Specs: refs,
                Dependencies: deps,
              },
            }
          : {}),
        Create: creating,
        Archived: archived,
        Due: due,
        ...(rank !== card.Rank ? { Rank: rank } : {}),
        State: state,
        ...(creating || parent !== (card.Parent || "")
          ? { Move: true, Parent: parent || null }
          : {}),
        Project: project,
        Request: crypto.randomUUID(),
        Version: card.Version,
        Title: title.trim(),
        Description: description,
        Priority: priority,
        Tags: tags
          .split("\n")
          .map((v) => v.trim())
          .filter(Boolean),
      });
    stash(body);
    keep(body);
    setBusy(true);
    notify("");
    try {
      const response = await fetch(url + "/edit", {
        method: "POST",
        cache: "no-store",
        redirect: "error",
        headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
        body,
      });
      if (response.status === 409) {
        keep("");
        notify(
          t(
            "Task changed or no longer editable. Copy your changes, then cancel and refresh.",
            "任务已变化或不可编辑。请复制修改内容，取消后刷新。",
          ),
        );
        return;
      }
      if (response.status === 400) {
        keep("");
        notify(
          t(
            "Check fields, dependencies, published instructions and project type.",
            "请检查字段、循环依赖、项目要求是否发布及项目类型。",
          ),
        );
        return;
      }
      if (response.status === 401 || response.status === 403) {
        if (!pending) keep("");
        notify(
          t(
            "Access denied. Copy your changes before leaving.",
            "没有权限，请在离开前复制修改内容。",
          ),
        );
        return;
      }
      if (response.status !== 204) throw Error();
      const read = await fetch(url + "/" + project + "/" + card.ID, {
        cache: "no-store",
        redirect: "error",
      });
      if (!read.ok) throw Error();
      const [next]: Card[] = await read.json();
      if (next?.ID !== card.ID || next.Version <= card.Version) throw Error();
      if (next.Version !== card.Version + 1) {
        keep("");
        notify(
          t(
            "Saved, then changed again. Refresh to see the latest version.",
            "已保存，随后又有变更。请刷新查看最新版。",
          ),
        );
        return;
      }
      clearDraft();
      saved(next);
    } catch {
      notify(
        t(
          "Save unconfirmed. Retry uses the same request.",
          "尚未确认保存结果，重试将沿用原请求。",
        ),
      );
    } finally {
      setBusy(false);
    }
  }
  return (
    <form
      className="edit-ticket"
      onSubmit={(e) => {
        e.preventDefault();
        void submit();
      }}
    >
      <label>
        {t("Task title", "任务标题")}
        <input
          autoFocus
          required
          maxLength={200}
          value={title}
          readOnly={locked}
          onChange={(e) => setTitle(e.target.value)}
        />
      </label>
      <label>
        {t("Description", "说明")}
        <textarea
          rows={5}
          value={description}
          readOnly={locked}
          onChange={(e) => setDescription(e.target.value)}
        />
      </label>
      <label>
        {t("Priority", "优先级")}
        <select
          value={priority}
          disabled={locked}
          onChange={(e) => setPriority(e.target.value)}
        >
          <option value="">{t("No priority", "无优先级")}</option>
          {["P0", "P1", "P2", "P3"].map((x) => (
            <option key={x}>{x}</option>
          ))}
        </select>
      </label>
      <label>
        {t("Tags (one per line)", "标签（每行一个）")}
        <textarea
          rows={2}
          value={tags}
          readOnly={locked}
          onChange={(e) => setTags(e.target.value)}
        />
      </label>
      {(creating || card.Native) && (
        <>
          <label>
            {t("Requirements (one per line)", "验收条件（每行一条）")}
            <textarea
              disabled={locked}
              rows={3}
              value={criteria}
              onChange={(e) => requireText(e.target.value)}
            />
          </label>
          <label>
            {t("References · URLs or file paths", "参考资料 · 链接或文件路径")}
            <textarea
              rows={2}
              disabled={locked}
              value={resources}
              onChange={(e) => setResources(e.target.value)}
            />
          </label>
          <label>
            {t("Skills and MCP requirements", "Skills 和 MCP 要求")}
            <textarea
              rows={2}
              disabled={locked}
              value={tools}
              onChange={(e) => setTools(e.target.value)}
            />
          </label>
          <label>
            {t("Linked specs", "关联规格")}
            <select
              multiple
              disabled={locked}
              value={refs}
              onChange={(e) =>
                link(Array.from(e.target.selectedOptions, (x) => x.value))
              }
            >
              {specs.map((x) => (
                <option key={x.id} value={x.id}>
                  {x.title}
                </option>
              ))}
            </select>
          </label>
          <label>
            {t("Dependencies", "前置任务")}
            <select
              multiple
              disabled={locked}
              value={deps}
              onChange={(e) =>
                depend(Array.from(e.target.selectedOptions, (x) => x.value))
              }
            >
              {cards
                .filter(
                  (x) =>
                    x.ID !== card.ID && x.State !== "cancelled" && !x.Archived,
                )
                .map((x) => (
                  <option key={x.ID} value={x.ID}>
                    {x.Key} · {x.Title}
                  </option>
                ))}
            </select>
          </label>
          <label>
            <input
              type="checkbox"
              disabled={locked}
              checked={prepared}
              onChange={(e) => prepare(e.target.checked)}
            />
            {t(
              "Prepare general task for agents · requires published instructions, description and requirements. Dependencies must finish before claim.",
              "准备普通任务供 Agent 认领。需发布项目要求、填写描述与验收条件，依赖完成后才能认领。",
            )}
          </label>
        </>
      )}
      <label>
        {t("Parent", "父任务")}
        <select
          disabled={locked}
          value={parent}
          onChange={(e) => reparent(e.target.value)}
        >
          <option value="">{t("Project root", "项目顶层")}</option>
          {cards
            .filter(
              (c) =>
                c.ID !== card.ID &&
                !c.Archived &&
                ["todo", "backlog", "in_progress"].includes(c.State),
            )
            .map((c) => (
              <option key={c.ID} value={c.ID}>
                {c.Key} · {c.Title}
              </option>
            ))}
        </select>
      </label>
      <label>
        {t("Due date", "截止日期")}
        <input
          type="date"
          disabled={locked}
          value={due}
          onChange={(e) => deadline(e.target.value)}
        />
      </label>
      {!creating && (
        <label>
          <input
            type="checkbox"
            checked={archived}
            disabled={locked}
            onChange={(e) => archive(e.target.checked)}
          />
          {t("Archived", "已归档")}
        </label>
      )}
      <label>
        {t("Order (lower first)", "排序（数值小的在前）")}
        <input
          type="number"
          min="-999999"
          max="999999"
          disabled={locked}
          value={rank}
          onChange={(e) => order(Number(e.target.value))}
        />
      </label>
      <label>
        {t("Status", "状态")}
        <select
          disabled={locked || card.Restorable}
          value={state}
          onChange={(e) => transition(e.target.value)}
        >
          {(creating || card.Restorable
            ? ["todo", "backlog"]
            : ["todo", "backlog", "cancelled"]
          ).map((v) => (
            <option key={v} value={v}>
              {labels[v]}
            </option>
          ))}
        </select>
      </label>
      {prior?.id === card.ID && prior.version !== card.Version && (
        <details>
          <summary>{t("Previous local draft", "旧版草稿")}</summary>
          <pre>
            {[
              prior.title,
              prior.description,
              prior.priority,
              prior.tags,
              prior.criteria,
              prior.due,
            ].join("\n")}
          </pre>
          <button
            type="button"
            onClick={() => {
              clearDraft();
              showPrior(null);
            }}
          >
            {t("Discard previous draft", "删除旧草稿")}
          </button>
        </details>
      )}
      {message && <p role="alert">{message}</p>}
      <div>
        <button className="primary" disabled={busy || !title.trim()}>
          {pending
            ? t("Retry save", "重试保存")
            : t("Save changes", "保存修改")}
        </button>
        <button
          type="button"
          disabled={busy}
          onClick={() => {
            if (
              !pending ||
              window.confirm(
                t(
                  "Stop checking? Changes may already be saved.",
                  "停止核对？修改可能已经保存。",
                ),
              )
            ) {
              clearDraft();
              cancel();
            }
          }}
        >
          {t("Cancel", "取消")}
        </button>
      </div>
    </form>
  );
}

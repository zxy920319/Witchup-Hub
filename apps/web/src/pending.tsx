import { useEffect, useRef, useState } from "react";
import {
  ArrowUpRight,
  ArrowRight,
  Inbox,
  TriangleAlert,
  CalendarClock,
  MessageCircleQuestion,
} from "lucide-react";
import { AssistantReview } from "./assistant-review";
import { boardRoute } from "./board-route";
import type { Project } from "./board-client";
import type { Row } from "./assistant-presence";
import { t } from "./pwa-language";

type Summary = {
  p: Project;
  c: { ID: string; Key: string; Title: string; State: string; Due?: string };
};
const kinds = [
  t("Assistant", "AI 请求"),
  t("Blocked", "受阻"),
  t("Due", "到期"),
];
const icons = [MessageCircleQuestion, TriangleAlert, CalendarClock];
export function unresolved(presence:Row[]|null, items:{key:string}[]){
  const seen=new Set(items.map(item=>item.key));
  return (presence||[]).flatMap(r=>(r.needs||[]).flatMap(key=>{
    const id=r.project+"/"+key;
    if(seen.has(id))return [];
    seen.add(id);
    return [{r,key}];
  }));
}
export function collect(
  items: Summary[],
  presence: Row[] | null,
  today: string,
) {
  const keys = new Set(
    presence?.flatMap(
      (row) => row.needs?.map((key) => row.project + "/" + key) ?? [],
    ),
  );
  return items
    .flatMap(({ p, c }) => {
      if (["cancelled", "done"].includes(c.State)) return [];
      const key = p.ID + "/" + c.Key;
      const kind = keys.has(key)
        ? 0
        : c.State === "blocked"
          ? 1
          : c.Due && c.Due <= today
            ? 2
            : -1;
      return kind < 0 ? [] : [{ key, p, c, kind }];
    })
    .sort(
      (a, b) => a.kind - b.kind || (a.c.Due || "").localeCompare(b.c.Due || ""),
    );
}
type Item = ReturnType<typeof collect>[number];
export const pendingLink = (item: Item) =>
  "#pending?" + new URLSearchParams({ item: item.key });
export function Caption({ item }: { item: Item }) {
  const Icon = icons[item.kind];
  return (
    <>
      <Icon size={20} aria-hidden />
      <span>
        <b>{item.c.Title}</b>
        <small>
          {item.p.Name} · {item.c.Key} · {kinds[item.kind]}{" "}
          {item.kind === 2 && item.c.Due}
        </small>
      </span>
    </>
  );
}
export function Pending({
  items,
  projects,
  presence,
  csrf,
  failed,
  loading,
  reload,
  notices,
  drafts,
}: {
  items: Item[];
  projects: Project[];
  presence: Row[] | null;
  csrf: string;
  failed: boolean;
  loading: boolean;
  reload: () => void;
  notices: number;
  drafts: Map<string, string>;
}) {
  const [scope, filter] = useState("");
  const [kind, pick] = useState("");
  const [selected, select] = useState(
    () => new URLSearchParams(location.hash.split("?")[1]).get("item") || "",
  );
  const [listOnly, list] = useState(false);
  const title = useRef<HTMLHeadingElement>(null);
  const filtered = items.filter(
    (x) => (!scope || x.p.ID === scope) && (!kind || String(x.kind) === kind),
  );
  const [held, hold] = useState<Item>();
  const pinned =
    held && projects.some((p) => p.ID === held.p.ID) ? held : undefined;
  const match = filtered.find((x) => x.key === (pinned?.key || selected));
  // A presence refresh may drop the answered question or reclassify it as blocked.
  // Keep the receipt on screen until the owner explicitly advances.
  const current =
    pinned?.kind === 0 && match?.kind !== 0
      ? pinned
      : (match ?? pinned ?? filtered[0]);
  useEffect(() => {
    if (
      !loading &&
      presence &&
      current &&
      (!pinned || pinned.kind !== current.kind)
    )
      hold(current);
  }, [loading, presence, current, pinned]);
  const index = filtered.findIndex((x) => x.key === current?.key);
  const next = filtered.length
    ? filtered[(index + 1) % filtered.length]
    : undefined;
  const missing=unresolved(presence,items).filter(({r})=>
    (!scope || scope===r.project) && (!kind || kind==="0"));
  const names=new Map(projects.map(p=>[p.ID,p.Name]));
  presence?.forEach(r=>names.set(r.project,r.name));
  function focusItem() {
    const item=new URLSearchParams(location.hash.split("?")[1]).get("item")||"";
    if(item!==selected){hold(undefined);select(item);list(false)}
  }
  useEffect(()=>{
    window.addEventListener("hashchange",focusItem);
    return ()=>window.removeEventListener("hashchange",focusItem);
  });
  function choose(x?: Item) {
    select(x?.key || "");
    hold(x);
    list(false);
    history.replaceState(history.state, "", x ? pendingLink(x) : "#pending");
    if (x) requestAnimationFrame(() => title.current?.focus());
  }
  return (
    <main className="next-queue">
      <div className="next-heading">
        <h1>{t("Pending", "待处理")}</h1>
        <select
          aria-label={t("Project", "项目范围")}
          value={scope}
          onChange={(e) => {
            filter(e.target.value);
            choose();
          }}
        >
          <option value="">{t("All projects", "全部项目")}</option>
          {[...names].map(([id,name]) => (
            <option key={id} value={id}>
              {name}
            </option>
          ))}
        </select>
        <select
          aria-label={t("Type", "事项类型")}
          value={kind}
          onChange={(e) => {
            pick(e.target.value);
            choose();
          }}
        >
          <option value="">{t("All types", "全部类型")}</option>
          {kinds.map((k, i) => (
            <option key={i} value={i}>
              {k}
            </option>
          ))}
        </select>
      </div>
      <div className="next-context">
        <span>
          {t("AI requests, blockers and due tasks", "AI 请求、受阻与到期任务")}{" "}
          · {filtered.length+missing.length}
        </span>
        <button
          onClick={() => window.dispatchEvent(new Event("witchup-pending"))}
        >
          <Inbox size={16} />
          {t("Actionable notices", "待处理通知")} · {notices<0?t("Unknown","待核对"):notices}
        </button>
      </div>
      {scope && <a href={boardRoute(scope,{})}>{t("Project requests, connections and acceptance","项目待决定、连接与验收提醒")}</a>}
      {!presence && (
        <p role="status">
          {t(
            "Assistant status unavailable. Check your devices.",
            "暂未取得助手状态，请核对设备连接。",
          )}
        </p>
      )}
      {missing
        ?.filter(({ r }) => !scope || scope === r.project)
        .map(({ r, key }) => (
          <a
            key={r.project + key}
            className="next-missing"
            href={boardRoute(r.project, { ticket: key })} target="_blank" rel="noopener"
          >
            {r.name} · {key} · {t("Open task", "查看请求")}
          </a>
        ))}
      {failed && (
        <p role="alert">
          {t("Some data could not be loaded", "部分数据未能加载")}{" "}
          <button onClick={reload}>{t("Retry", "重试")}</button>
        </p>
      )}
      {loading ? (
        <p>{t("Loading…", "加载中…")}</p>
      ) : current ? (
        <div className="queue-body" data-list={listOnly && filtered.length > 0}>
          <div className="queue-index">
            {filtered.map((x) => (
              <button
                key={x.key}
                aria-current={x.key === current.key}
                onClick={() => choose(x)}
              >
                <Caption item={x} />
              </button>
            ))}
          </div>
          <article className="queue-detail">
            <div className="next-context">
              {filtered.length > 0 && (
                <button className="queue-back" onClick={() => list(true)}>
                  {t("List", "列表")}
                </button>
              )}
              <small>
                {current.p.Name} · {current.c.Key}
              </small>
              <a
                target="_blank"
                rel="noopener"
                href={boardRoute(current.p.ID, { ticket: current.c.ID })}
              >
                {t("Full task", "完整任务")}
                <ArrowUpRight size={16} />
              </a>
            </div>
            <h2 tabIndex={-1} ref={title}>
              {current.c.Title}
            </h2>
            {current.kind === 0 ? (
              <AssistantReview
                key={current.key}
                project={current.p.ID}
                ticket={current.c.ID}
                csrf={csrf}
                queueDrafts={drafts}
              />
            ) : (
              <p>
                {current.kind === 1
                  ? t(
                      "Open the task to inspect the blocker and supporting evidence.",
                      "请打开完整任务核对阻塞原因与依据。",
                    )
                  : t("Due ", "截止日期 ") + current.c.Due}
              </p>
            )}
            {next && next.key !== current.key && (
              <button className="queue-next" onClick={() => choose(next)}>
                {t("Next", "下一条")}
                <ArrowRight size={16} />
              </button>
            )}
          </article>
        </div>
      ) : (
        !failed && presence && !missing.length && <p>{t("No matching tasks", "当前范围没有匹配的任务")}</p>
      )}
    </main>
  );
}

import { useEffect, useState } from "react";
import { type Card, type Project, readBoard } from "./board-client";
import { boardRoute } from "./board-route";
import { HubIcon } from "./hub-icon";
import { t } from "./pwa-language";
import { TicketSession } from "./ticket-sessions";
import "./control-center.css";

type Work = {
  p: Project;
  c: Pick<Card, "ID" | "Key" | "Title" | "State" | "Due">;
};
type Access = { csrf: string; logout: () => void };
const keyOf = ({ p, c }: Work) => p.ID + "/" + c.ID;

export function ControlCenter({
  items,
  csrf,
  logout,
}: Access & { items: Work[] }) {
  const [open, toggle] = useState(false);
  const [project, select] = useState("");
  const [all, expand] = useState(false);
  const [selected, inspect] = useState("");
  const work = items.filter(
    ({ c }) => c.State === "blocked" || c.State === "in_progress",
  );
  const projects = new Map(work.map(({ p }) => [p.ID, p.Name]));
  const scope = open && projects.has(project) ? project : "";
  const visible = scope ? work.filter(({ p }) => p.ID === scope) : work;
  const blocked = visible.filter(({ c }) => c.State === "blocked");
  const running = visible.filter(({ c }) => c.State === "in_progress");
  const rows = [...blocked, ...running];
  const current = rows.find((item) => keyOf(item) === selected);

  return (
    <section className="cc-work" aria-label={t("Control Center", "控制中心")}>
      <button
        className="cc-switch"
        aria-expanded={open}
        onClick={() => toggle(!open)}
      >
        <span>
          <HubIcon name="Activity" />
          {t("Control Center", "控制中心")}
        </span>
        <span className="cc-counts">
          {open && scope && <small>{projects.get(scope)}</small>}
          <span>{t("Tickets", "工单")}</span>
          <strong>
            {running.length} {t("in progress", "进行中")}
          </strong>
          <strong className="cc-wait">
            {blocked.length} {t("blocked", "受阻")}
          </strong>
        </span>
        <HubIcon name={open ? "Minus" : "ChevronDown"} />
      </button>
      {open && (
        <>
          <div className="cc-tools">
            <label>
              {t("Filter projects", "筛选项目")}
              <select
                value={scope}
                onChange={(e) => {
                  select(e.target.value);
                  inspect("");
                  expand(false);
                }}
              >
                <option value="">{t("All projects", "全部项目")}</option>
                {Array.from(projects, ([id, name]) => (
                  <option key={id} value={id}>
                    {name}
                  </option>
                ))}
              </select>
            </label>
            <small>
              {t(
                "Includes parent tickets. Counts do not indicate live sessions.",
                "含父工单，数量不代表在线会话数。",
              )}
            </small>
          </div>
          {!rows.length && (
            <p>
              {t(
                "No in-progress or blocked tickets.",
                "暂无进行中或受阻的工单。",
              )}
            </p>
          )}
          <div className="cc-list">
            {rows.slice(0, all ? undefined : 5).map((item) => {
              const { p, c } = item;
              const waiting = c.State === "blocked";
              const active = item === current;
              return (
                <div className="cc-item" key={keyOf(item)}>
                  <div className="cc-entry">
                    <button
                      aria-expanded={active}
                      onClick={() => inspect(active ? "" : keyOf(item))}
                    >
                      <span className={waiting ? "cc-wait" : "cc-going"}>
                        <HubIcon
                          name={waiting ? "TriangleAlert" : "Activity"}
                        />
                        {waiting
                          ? t("Blocked", "受阻")
                          : t("In progress", "进行中")}
                      </span>
                      <span className="cc-caption">
                        <small>
                          {p.Name} · {c.Key}
                          {c.Due && " · " + t("Due ", "到期 ") + c.Due}
                        </small>
                        <b>{c.Title}</b>
                      </span>
                      <span className="cc-expand">
                        {t("Progress & sessions", "进度与会话")}
                        <HubIcon name={active ? "Minus" : "ChevronDown"} />
                      </span>
                    </button>
                    <a
                      href={boardRoute(p.ID, { ticket: c.ID })}
                      aria-label={t("Open ticket ", "打开工单 ") + c.Key}
                    >
                      <HubIcon name="ArrowUpRight" />
                    </a>
                  </div>
                  {active && (
                    <WorkDetail item={item} csrf={csrf} logout={logout} />
                  )}
                </div>
              );
            })}
          </div>
          {rows.length > 5 && (
            <button aria-expanded={all} onClick={() => expand(!all)}>
              {all
                ? t("Show less", "收起列表")
                : t("View all tickets", "查看全部工单") + " · " + rows.length}
            </button>
          )}
        </>
      )}
    </section>
  );
}

function WorkDetail({ item, csrf, logout }: Access & { item: Work }) {
  const [revision, retry] = useState(0);
  const [card, setCard] = useState<Card | null>();
  useEffect(() => {
    const controller = new AbortController();
    const { signal } = controller;
    setCard(undefined);
    readBoard("/" + keyOf(item), signal, logout)
      .then(([next]: Card[]) => {
        if (signal.aborted) return;
        setCard(
          next &&
            next.ID === item.c.ID &&
            !next.Archived &&
            next.State === item.c.State
            ? next
            : null,
        );
      })
      .catch(() => {
        if (!signal.aborted) setCard(null);
      });
    return () => controller.abort();
  }, [item, revision, logout]);
  if (card === undefined)
    return <p role="status">{t("Loading ticket…", "正在读取工单…")}</p>;
  if (!card)
    return (
      <p role="status">
        {t("Ticket changed or unavailable.", "工单已变化或暂时无法读取。")}
        <button onClick={() => retry((v) => v + 1)}>
          {t("Retry", "重试")}
        </button>
      </p>
    );
  const attention =
    !card.Historical &&
    (card.Attention === "decision"
      ? t("Decision needed", "等待决定")
      : card.Attention === "connection"
        ? t("Connection issue", "连接异常")
        : card.Attention === "awaiting_human"
          ? t("Review requested", "等待人工核对")
          : "");
  return (
    <div className="cc-detail">
      {attention && <strong className="cc-wait">{attention}</strong>}
      {((!card.Historical && card.Reason) || card.State === "blocked") && (
        <>
          <b>{t("Reason", "原因说明")}</b>
          <p>
            {(!card.Historical && card.Reason) ||
              t("No reason recorded.", "暂无原因记录。")}
          </p>
        </>
      )}
      <b>{t("Latest progress report", "最近进度汇报")}</b>
      <p>{card.Progress || t("No progress reported.", "暂无进度汇报。")}</p>
      <b>
        {t("Linked sessions", "关联会话")} · {card.Sessions?.length ?? 0}
      </b>
      {!!card.Sessions?.length && (
        <small>
          {t(
            "Times show recorded activity, not live presence.",
            "时间为最近记录的活动，不代表当前在线。",
          )}
        </small>
      )}
      {card.Sessions?.length ? (
        card.Sessions.map((s) => (
          <TicketSession
            key={s.ID}
            session={s}
            project={item.p.ID}
            card={card}
            csrf={csrf}
          />
        ))
      ) : (
        <p>{t("No linked sessions.", "暂无关联会话。")}</p>
      )}
    </div>
  );
}

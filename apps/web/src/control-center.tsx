import { useState } from "react";
import { type Card, type Project } from "./board-client";
import { boardRoute } from "./board-route";
import { HubIcon } from "./hub-icon";
import { t } from "./pwa-language";
import { WorkDetail } from "./work-detail";
import { ActivityPanel } from "./activity-panel";
import "./control-center.css";

type Work = {
  p: Project;
  c: Pick<Card, "ID" | "Key" | "Title" | "State" | "Due">;
};
type Access = { csrf: string; logout: () => void };
const keyOf = ({ p, c }: Work) => p.ID + "/" + c.ID;

export function ControlCenter({
  items,
  projects: allProjects,
  csrf,
  logout,
}: Access & { items: Work[]; projects: Project[] }) {
  const [sessions, showSessions] = useState(false);
  const [open, toggle] = useState(false);
  const [project, select] = useState("");
  const [all, expand] = useState(false);
  const [selected, inspect] = useState("");
  const work = items.filter(
    ({ c }) => c.State === "blocked" || c.State === "in_progress",
  );
  const projects = new Map(work.map(({ p }) => [p.ID, p.Name]));
  const scope = open && !sessions && projects.has(project) ? project : "";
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
          {open && !sessions && scope && <small>{projects.get(scope)}</small>}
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
          <div className="cc-tabs" role="group" aria-label={t("View", "视图")}>
            <button
              aria-pressed={!sessions}
              onClick={() => showSessions(false)}
            >
              {t("Tickets", "工单")}
            </button>
            <button aria-pressed={sessions} onClick={() => showSessions(true)}>
              {t("Agent sessions", "Agent 会话")}
            </button>
          </div>
          {sessions ? (
            <ActivityPanel
              projects={allProjects}
              items={items}
              csrf={csrf}
              logout={logout}
            />
          ) : (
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
                        <WorkDetail
                          key={keyOf(item)}
                          project={item.p.ID}
                          ticket={item.c.ID}
                          state={item.c.State}
                          csrf={csrf}
                          logout={logout}
                        />
                      )}
                    </div>
                  );
                })}
              </div>
              {rows.length > 5 && (
                <button aria-expanded={all} onClick={() => expand(!all)}>
                  {all
                    ? t("Show less", "收起列表")
                    : t("View all tickets", "查看全部工单") +
                      " · " +
                      rows.length}
                </button>
              )}
            </>
          )}
        </>
      )}
    </section>
  );
}

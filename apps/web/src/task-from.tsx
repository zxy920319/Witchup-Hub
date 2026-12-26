import { useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { boardRoute } from "./board-route";
import { readBoard, type Card, type Project } from "./board-client";
import { t } from "./pwa-language";
import { EditTicket } from "./ticket-editor";

export function blankCard(
  id: string,
  parent: string | null,
  type = "general",
): Card {
  return {
    ID: id,
    Parent: parent,
    Type: type,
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
}

// Use the normal ticket editor, including draft recovery, request keys and readback.
// Source text stays in this tab until the owner explicitly submits the form.
export function TaskFrom({
  csrf,
  label,
  title,
  description,
  project = "",
  link,
  disabled = false,
}: {
  csrf: string;
  label: string;
  title: string;
  description: () => Promise<string>;
  project?: string;
  link?: (card: Card, project: string) => void;
  disabled?: boolean;
}) {
  const [open, toggle] = useState(false);
  const [projects, list] = useState<Project[]>([]);
  const [selected, select] = useState(project);
  const [editor, edit] = useState<{ cards: Card[]; draft: Card }>();
  const [message, say] = useState("");
  const [busy, wait] = useState(false);
  const [result, show] = useState<Card>();
  const [retry, reload] = useState(0);
  const dialog = useRef<HTMLDialogElement>(null);
  const form = useRef<{ canDismiss: () => boolean }>(null);
  const session = window.witchupDrafts.current();
  const destination = projects.find((p) => p.ID === selected);
  useEffect(() => {
    if (!open) return;
    const controller = new AbortController();
    dialog.current?.showModal();
    list([]);
    say("");
    readBoard("", controller.signal, () => location.reload())
      .then((rows) => {
        if (!controller.signal.aborted) list(rows);
      })
      .catch(() => {
        if (!controller.signal.aborted)
          say(t("Projects unavailable", "项目读取失败"));
      });
    return () => controller.abort();
  }, [open, retry]);
  async function prepare() {
    if (!destination || busy) return;
    wait(true);
    say("");
    try {
      const [cards, body] = await Promise.all([
        readBoard(
          "/" + destination.ID + "?index=1",
          AbortSignal.timeout(10000),
          () => location.reload(),
        ),
        description(),
      ]);
      if (window.witchupDrafts.current() !== session) return;
      edit({
        cards,
        draft: {
          ...blankCard(
            crypto.randomUUID(),
            null,
            destination.DefaultType || "general",
          ),
          Title: title,
          Description: body,
        },
      });
    } catch {
      say(
        t(
          "Could not read the task or source. Try again.",
          "未能读取任务或来源，请重试。",
        ),
      );
    } finally {
      wait(false);
    }
  }
  function close() {
    if (busy || (form.current && !form.current.canDismiss())) return;
    dialog.current?.close();
    toggle(false);
    edit(undefined);
    show(undefined);
  }
  return (
    <>
      <button
        type="button"
        disabled={disabled || !session}
        onClick={() => {
          select(project);
          toggle(true);
        }}
      >
        {label}
      </button>
      {open &&
        createPortal(
          <div className="board-page">
            <dialog
              ref={dialog}
              className="next-compose"
              aria-label={label}
              onCancel={(e) => {
                e.preventDefault();
                close();
              }}
            >
              <div className="next-context">
                <strong>
                  {label} · {destination?.Name}
                </strong>
                <button type="button" onClick={close}>
                  {t("Close", "关闭")}
                </button>
              </div>
              {result ? (
                <div role="status">
                  <p>
                    {t("Task saved", "任务已保存")} · {result.Key}{" "}
                    {result.Title}
                  </p>
                  <a
                    target="_blank"
                    rel="noopener"
                    href={boardRoute(selected, { ticket: result.ID })}
                  >
                    {t("Open task", "查看任务")}
                  </a>
                  {link && (
                    <button
                      type="button"
                      onClick={() => {
                        link(result, selected);
                        close();
                      }}
                    >
                      {t("Link saved task to idea", "关联这张任务与想法")}
                    </button>
                  )}
                </div>
              ) : editor ? (
                <EditTicket
                  ref={form}
                  sessionID={session}
                  creating
                  card={editor.draft}
                  project={selected}
                  csrf={csrf}
                  cards={editor.cards}
                  cancel={close}
                  saved={(card) => {
                    edit(undefined);
                    show(card);
                  }}
                />
              ) : (
                <>
                  <p>
                    {t(
                      "Choose where to draft this task. Saving does not dispatch an agent.",
                      "请选择任务所属项目。保存任务不会自动派发给 AI。",
                    )}
                  </p>
                  <select
                    disabled={busy}
                    aria-label={t("Destination project", "目标项目")}
                    value={selected}
                    onChange={(e) => select(e.target.value)}
                  >
                    <option value="">
                      {t("Select project", "请选择项目")}
                    </option>
                    {projects.map((p) => (
                      <option key={p.ID} value={p.ID}>
                        {p.Name}
                      </option>
                    ))}
                  </select>
                  <button
                    type="button"
                    disabled={!destination || busy}
                    onClick={prepare}
                  >
                    {t("Edit draft", "编辑草稿")}
                  </button>
                  {message && (
                    <p role="alert">
                      {message}{" "}
                      <button
                        type="button"
                        onClick={() => reload((v) => v + 1)}
                      >
                        {t("Retry", "重试")}
                      </button>
                    </p>
                  )}
                </>
              )}
            </dialog>
          </div>,
          document.body,
        )}
    </>
  );
}

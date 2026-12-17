import { useEffect, useState } from "react";
import { boardRoute } from "./board-route";
import { HubIcon } from "./hub-icon";
import { t } from "./pwa-language";

export function TaskLink({ project, ticket }: { project: string; ticket: string }) {
  const [status, setStatus] = useState<"idle" | "copied" | "manual">("idle");
  const url = new URL(boardRoute(project, { ticket }), location.href).href;
  const label = t("Copy link", "复制链接");
  useEffect(() => {
    if (status !== "copied") return;
    const timer = setTimeout(() => setStatus("idle"), 2000);
    return () => clearTimeout(timer);
  }, [status]);

  async function copy() {
    try {
      await navigator.clipboard.writeText(url);
      setStatus("copied");
    } catch {
      setStatus("manual");
    }
  }

  return (
    <div className="task-link">
      <button type="button" className="modal-icon" aria-label={label} title={label}
        onClick={copy} data-copied={status === "copied"}>
        <HubIcon name={status === "copied" ? "Check" : "Link2"} />
      </button>
      <span role="status">{status === "copied" && t("Link copied", "链接已复制")}</span>
      {status === "manual" && (
        <label className="manual-link">
          {t("Select and copy the link", "请选择并复制链接")}
          <input readOnly autoFocus value={url} onFocus={event => event.target.select()}
            onBlur={() => setStatus("idle")}
            onKeyDown={event => {
              if (event.key === "Escape") {
                event.preventDefault();
                event.currentTarget.closest(".task-link")?.querySelector("button")?.focus();
              }
            }} />
        </label>
      )}
    </div>
  );
}

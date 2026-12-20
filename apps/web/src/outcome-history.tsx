import type { Card } from "./board-client";
import { t } from "./pwa-language";

export function OutcomeHistory({ card }: { card: Card }) {
  const labels: Record<string, string> = {
    "goal.changes": t("Changes", "实际改动"),
    "goal.result": t("Outcome", "用户实际获得的结果"),
    "goal.evidence": t("Verification", "验证过程与证据"),
    "goal.decisions": t("Decisions", "关键决定"),
    "goal.references": t("References", "成果位置"),
    "goal.gaps": t("Remaining gaps", "遗留问题"),
  };
  return (
    <section className="detail-review">
      <h2>{t("Delivery history", "交付历史")}</h2>
      <p className="task-hint">
        {t("Reports reflect the time of submission. Check current delivery and owner decisions separately.",
           "以下为提交时的记录。当前部署、实测和本人决定请分别核对。")}
      </p>
      {card.Outcomes?.map((row, i) => (
        <details key={row.ID} open={i === 0}>
          <summary>{new Date(row.At).toLocaleString()} · {row.Summary}</summary>
          {Object.entries(labels).map(([key, label]) => {
            const value = row.Evidence?.[key];
            return typeof value === "string" && value.trim() ? (
              <p key={key}><b>{label}</b> · {value}</p>
            ) : null;
          })}
          {Array.isArray(row.Merges) && row.Merges.map((m, j) => (
            <p key={j}>PR #{m.pr} · {m.contribution} <code>{m.result}</code></p>
          ))}
          <details>
            <summary>{t("Original evidence", "原始验收依据")}</summary>
            {Object.entries(row.Evidence ?? {}).map(([key, value]) => (
              <p key={key}><b>{key}</b> · {String(value)}</p>
            ))}
          </details>
        </details>
      ))}
    </section>
  );
}

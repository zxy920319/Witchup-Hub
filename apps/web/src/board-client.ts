import { t } from "./pwa-language";
export const url = "/app/board";
export type Project = {
  Category?: string;
  Background?: string;
  Dimming?: number;
  DefaultType?: string;
  ID: string;
  Name: string;
};
export type Card = {
  Type?: string;
  WorkBranch?: string;
  TargetBranch?: string;
  Scope?: {
    closed: boolean;
    at?: string;
    note?: string;
    items: { id: string; text: string | null; evidence: string | null }[];
  };
  ID: string;
  Key: string;
  Activity?: string[];
  Native?: boolean;
  Prepared?: boolean;
  Specs?: string[];
  Dependencies?: string[];
  TaskScope?: string[];
  OutOfScope?: string[];
  ResourceScopes?: string[];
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
  ClosedAsIs?: boolean;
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
export const labels: Record<string, string> = {
  todo: t("To do", "待办"),
  backlog: t("Backlog", "待规划"),
  in_progress: t("In progress", "进行中"),
  blocked: t("Blocked", "受阻"),
  done: t("Done", "已完成"),
  cancelled: t("Cancelled", "已取消"),
};
export async function readBoard(
  path: string,
  signal: AbortSignal,
  onUnauthorized: () => void,
) {
  const res = await fetch(url + path, {
    cache: "no-store",
    redirect: "error",
    signal,
  });
  if (res.status === 401) onUnauthorized();
  if (!res.ok) throw Error(String(res.status));
  return await res.json();
}

const prefix = "witchup-draft:";
export function draftKey(
  session: string,
  project: string,
  kind: "quick" | "create" | "edit",
  id = "",
) {
  return [prefix, session, project, kind, id].join(":");
}
export function readSession(key: string, sessionID: string) {
  try {
    const item = JSON.parse(sessionStorage.getItem(key) || "null");
    if (item?.sessionID === sessionID) return item;
  } catch {}
  return null;
}
export function creations(session: string, project: string) {
  try {
    const key = draftKey(session, project, "create");
    return Object.keys(sessionStorage)
      .filter((k) => k.startsWith(key))
      .map((k) => readSession(k, session))
      .filter((v) => v?.project === project && v.id);
  } catch {
    return [];
  }
}
export function clearBoardDrafts() {
  try {
    for (const key of Object.keys(sessionStorage))
      if (
        key.startsWith(prefix) ||
        key === "witchup-editor" ||
        key === "witchup-board-draft"
      )
        sessionStorage.removeItem(key);
  } catch {}
}

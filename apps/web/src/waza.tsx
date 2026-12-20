import { useEffect, useState } from "react";
import { AlignLeft, Plus } from "lucide-react";
import { HubRail } from "./hub-rail";
import { problem } from "./ideas";
import { t } from "./pwa-language";

type Prompt = { id: string; title: string; body: string; version: number };
type Change = Prompt & { kind: "save" | "delete"; request_id: string };

async function request<T>(
  csrf: string,
  data: object,
  signal?: AbortSignal,
): Promise<T> {
  const response = await fetch("/app/board/waza", {
    method: "POST",
    headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
    body: JSON.stringify(data),
    signal,
    cache: "no-store",
    redirect: "error",
  });
  if (!response.ok) throw new Error(String(response.status));
  return response.json();
}

export function Waza({ csrf, offline }: { csrf: string; offline: boolean }) {
  const [query, search] = useState("");
  const [offset, page] = useState(0);
  const [items, setItems] = useState<Prompt[]>();
  const [draft, edit] = useState<Prompt>();
  const [pending, setPending] = useState<Change>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [revision, refresh] = useState(0);
  useEffect(() => {
    setItems(undefined);
    if (offline) return;
    const controller = new AbortController();
    const timer = setTimeout(() => {
      request<Prompt[]>(
        csrf,
        { kind: "list", query, offset },
        controller.signal,
      )
        .then((rows) => {
          if (!controller.signal.aborted) setItems(rows);
        })
        .catch((e) => {
          if (!controller.signal.aborted) setError(problem(e));
        });
    }, 150);
    return () => {
      clearTimeout(timer);
      controller.abort();
    };
  }, [csrf, offline, query, offset, revision]);

  async function change(input: Change) {
    setBusy(true);
    setError("");
    setPending(input);
    try {
      await request(csrf, input);
      setPending(undefined);
      edit(undefined);
      search("");
      page(0);
      refresh((v) => v + 1);
    } catch (e) {
      if (["400", "409", "403", "401"].includes((e as Error).message))
        setPending(undefined);
      setError(
        (e as Error).message === "400"
          ? t("Check title and prompt length.", "请检查标题和正文长度。")
          : problem(e),
      );
    } finally {
      setBusy(false);
    }
  }
  const retry = t("Retry", "重试");
  return (
    <div className="hub-shell">
      <HubRail page="waza" csrf={offline ? undefined : csrf} />
      <main className="pocket">
        <header>
          <AlignLeft aria-hidden size={29} />
          <h1>Waza</h1>
        </header>
        {offline ? (
          <p role="status">
            {t("Reconnect to access prompts.", "恢复连接后可管理提示词。")}
          </p>
        ) : (
          <>
            {error && (
              <p role="alert">
                {error}{" "}
                {!draft && !pending && (
                  <button
                    onClick={() => {
                      setError("");
                      refresh((v) => v + 1);
                    }}
                  >
                    {retry}
                  </button>
                )}
              </p>
            )}
            {pending && !busy && (
              <button onClick={() => change(pending)}>{retry}</button>
            )}
            {draft ? (
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  if (!busy && !pending)
                    change({
                      ...draft,
                      kind: "save",
                      request_id: crypto.randomUUID(),
                    });
                }}
              >
                <input
                  style={{ width: "100%" }}
                  required
                  autoFocus
                  maxLength={160}
                  placeholder={t("Title", "标题")}
                  aria-label={t("Title", "标题")}
                  disabled={!!pending}
                  value={draft.title}
                  onChange={(e) => edit({ ...draft, title: e.target.value })}
                />
                <textarea
                  required
                  rows={12}
                  maxLength={32000}
                  placeholder={t("Prompt", "提示词正文")}
                  aria-label={t("Prompt", "提示词正文")}
                  disabled={!!pending}
                  value={draft.body}
                  onChange={(e) => edit({ ...draft, body: e.target.value })}
                />
                <footer>
                  <button
                    type="button"
                    disabled={busy}
                    onClick={() => {
                      edit(undefined);
                      setError("");
                      setPending(undefined);
                      refresh((v) => v + 1);
                    }}
                  >
                    {t("Cancel", "取消")}
                  </button>
                  <button
                    className="primary"
                    disabled={
                      !!pending || !draft.title.trim() || !draft.body.trim()
                    }
                  >
                    {t("Save", "保存")}
                  </button>
                </footer>
              </form>
            ) : (
              <>
                <div className="filters">
                  <input
                    type="search"
                    value={query}
                    placeholder={t(
                      "Search titles and prompts",
                      "搜索标题和正文",
                    )}
                    aria-label={t("Search", "搜索")}
                    onChange={(e) => {
                      search(e.target.value);
                      page(0);
                      setError("");
                    }}
                    disabled={!!pending}
                  />
                  <button
                    className="primary"
                    disabled={!!pending}
                    onClick={() =>
                      edit({
                        id: crypto.randomUUID(),
                        title: "",
                        body: "",
                        version: 0,
                      })
                    }
                  >
                    <Plus size={16} />
                    {t("New prompt", "新增提示词")}
                  </button>
                </div>
                {!error && !items && (
                  <p role="status">{t("Loading…", "加载中…")}</p>
                )}
                {items?.length === 0 && (
                  <p>
                    {query || offset
                      ? t("No results", "没有匹配的提示词")
                      : t("No prompts yet", "还没有提示词")}
                  </p>
                )}
                {items?.map((item) => (
                  <article key={item.id}>
                    <div>
                      <strong>{item.title}</strong>
                      <p style={{ whiteSpace: "pre-wrap" }}>{item.body}</p>
                    </div>
                    <button disabled={!!pending} onClick={() => edit(item)}>
                      {t("Edit", "编辑")}
                    </button>
                    <button
                      disabled={!!pending}
                      onClick={() => {
                        if (
                          confirm(
                            t("Delete prompt", "删除提示词") +
                              " “" +
                              item.title +
                              "”?",
                          )
                        )
                          change({
                            ...item,
                            kind: "delete",
                            request_id: crypto.randomUUID(),
                          });
                      }}
                    >
                      {t("Delete", "删除")}
                    </button>
                  </article>
                ))}
                <footer>
                  {offset > 0 && (
                    <button
                      disabled={!!pending}
                      onClick={() => page(offset - 25)}
                    >
                      {t("Previous", "上一页")}
                    </button>
                  )}
                  {items?.length === 25 && (
                    <button
                      disabled={!!pending}
                      onClick={() => page(offset + 25)}
                    >
                      {t("Next", "下一页")}
                    </button>
                  )}
                </footer>
              </>
            )}
          </>
        )}
      </main>
    </div>
  );
}

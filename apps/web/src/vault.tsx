import { useEffect, useState, useRef } from "react";
import { t } from "./pwa-language";
export type Device = {
  Device: string;
  Project: string | null;
  Online: boolean;
  Revoked: boolean;
  Codex: boolean;
  Seen: string | null;
};
export async function vaultAPI(path: string, csrf: string, data?: unknown, signal?: AbortSignal) {
  const res = await fetch(
    "/app/board/vault" + path,
    data
      ? {
          method: "POST",
          headers: { "X-CSRF-Token": csrf, "Content-Type": "application/json" },
          body: JSON.stringify(data),
        }
      : { cache: "no-store", signal },
  );
  if (!res.ok) throw Error(String(res.status));
  return res.json();
}
export function useVaultRows<T>(path: string, csrf: string, enabled: boolean, delay: number) {
  const [rows, set] = useState<T[]>([]);
  const [loaded, ready] = useState(false);
  const [lost, offline] = useState(false);
  const refresh = useRef<() => void>(() => {});
  useEffect(() => {
    if (!enabled) return;
    let active = true;
    let next: number | undefined;
    let request: AbortController | undefined;
    const load = async () => {
      clearTimeout(next);
      request?.abort();
      const current = new AbortController();
      request = current;
      const timeout = window.setTimeout(() => current.abort(), 8000);
      try {
        const data = await vaultAPI(path, csrf, undefined, current.signal);
        if (!Array.isArray(data) || current.signal.aborted) throw Error("Invalid Vault response");
        if (active && request === current) {
          set(data);
          ready(true);
          offline(false);
        }
      } catch {
        if (active && request === current) offline(true);
      } finally {
        clearTimeout(timeout);
        if (active && request === current) next = window.setTimeout(load, delay);
      }
    };
    refresh.current = load;
    void load();
    return () => {
      active = false;
      refresh.current = () => {};
      clearTimeout(next);
      request?.abort();
    };
  }, [path, csrf, enabled, delay]);
  return { rows, set, loaded, lost, retry: () => refresh.current() };
}

export function DeviceRead({loaded,lost,retry}: {loaded:boolean;lost:boolean;retry:()=>void}) {
  if (lost) return <p role="alert">
    {loaded ? t("Device refresh failed. Showing last known devices.", "设备刷新失败，显示上次确认的设备。")
      : t("Could not load devices.", "设备读取失败。")}{" "}
    <button type="button" onClick={retry}>{t("Retry", "重试")}</button>
  </p>;
  return loaded ? null : <p role="status">{t("Loading devices…","正在读取设备…")}</p>;
}

export function Devices({ csrf, project }: { csrf: string; project: string }) {
  const [open, toggle] = useState(false),
    [error, fail] = useState(false);
  const list = useVaultRows<Device>("", csrf, open, 4000);
  const { rows: devices, set, retry } = list;
  async function revoke(device: string) {
    fail(false);
    try {
      await vaultAPI("", csrf, { action: "revoke", device });
      set(rows => rows.map(d => d.Device === device ? {...d,Revoked:true,Online:false} : d));
      retry();
    } catch {
      fail(true);
    }
  }
  return (
    <details className="vault-panel"
      onToggle={(e) => {
        toggle(e.currentTarget.open);
        fail(false);
      }}
    >
      <summary>{t("Device management", "设备管理")} · Witchup Vault</summary>
      {open && (
        <section>
          <p>
            {t(
              "Vault uses your authorized Codex device. Manage file access in Vault.",
              "Vault 复用已授权的 Codex 设备。请在 Vault 中管理文件访问范围。",
            )}
          </p>
          <p>{t("Project ID", "项目编号")} <code>{project}</code></p>
          {error && (
            <p role="alert">
              {t(
                "Could not confirm revocation. Check device status.",
                "未能确认撤销结果，请核对设备状态。",
              )}
            </p>
          )}
          <DeviceRead {...list} />
          {list.loaded && !list.lost && !devices.length && <p>{t("No devices connected.", "暂无已连接设备。")}</p>}
          {devices.map((d) => (
            <p key={d.Device}>
              <code>{d.Device}</code> ·{" "}
              {d.Revoked
                ? t(
                    "Revoked · local stop unconfirmed",
                    "已撤销 · 本机停止未确认",
                  )
                : d.Online
                  ? t("Online", "在线")
                  : t("Offline", "离线")}{" "}
              · {d.Seen ? new Date(d.Seen).toLocaleString() : "—"} ·{" "}
              {d.Project ?? "—"} ·{" "}
              {d.Codex ? "Codex" : t("AI off", "AI 未启用")}
              {!d.Revoked && (
                <button
                  type="button"
                  onClick={() =>
                    confirm(
                      t(
                        "Revoke access? Local tasks may continue until Vault reconnects.",
                        "撤销 Vault 访问权限？Vault 重新连接前，本地任务可能继续运行。",
                      ),
                    ) && revoke(d.Device)
                  }
                >
                  {t("Revoke Vault access", "撤销 Vault 访问权限")}
                </button>
              )}
            </p>
          ))}
        </section>
      )}
    </details>
  );
}

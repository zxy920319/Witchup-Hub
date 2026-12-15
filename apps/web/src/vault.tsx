import { useEffect, useState } from "react";
import { t } from "./pwa-language";
export type Device = {
  Device: string;
  Project: string | null;
  Online: boolean;
  Revoked: boolean;
  Codex: boolean;
  Seen: string | null;
};
export async function vaultAPI(path: string, csrf: string, data?: unknown) {
  const res = await fetch(
    "/app/board/vault" + path,
    data
      ? {
          method: "POST",
          headers: { "X-CSRF-Token": csrf, "Content-Type": "application/json" },
          body: JSON.stringify(data),
        }
      : { cache: "no-store" },
  );
  if (!res.ok) throw Error(String(res.status));
  return res.json();
}
export function Devices({ csrf, project }: { csrf: string; project: string }) {
  const [open, toggle] = useState(false),
    [devices, set] = useState<Device[]>([]),
    [error, fail] = useState(false);
  useEffect(() => {
    if (!open) return;
    let active = true;
    const load = () =>
      vaultAPI("", csrf)
        .then((list) => {
          if (active) set(list);
        })
        .catch(() => {
          if (active) set([]);
        });
    load();
    const timer = setInterval(load, 4000);
    return () => {
      active = false;
      clearInterval(timer);
    };
  }, [open, csrf]);
  async function revoke(device: string) {
    fail(false);
    try {
      await vaultAPI("", csrf, { action: "revoke", device });
      set(await vaultAPI("", csrf));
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
      <summary>{t("Local devices", "本地设备")} · Witchup Vault</summary>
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

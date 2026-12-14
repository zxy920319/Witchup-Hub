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
    [code, show] = useState(""),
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
  useEffect(() => {
    if (code) {
      const timer = setTimeout(() => show(""), 300000);
      return () => clearTimeout(timer);
    }
  }, [code]);
  async function change(action: string, device: string) {
    fail(false);
    show("");
    try {
      const r = await vaultAPI("", csrf, { action, device });
      if (r.code) show(r.code);
      set(await vaultAPI("", csrf));
    } catch {
      fail(true);
    }
  }
  return (
    <details className="vault-panel"
      onToggle={(e) => {
        toggle(e.currentTarget.open);
        show("");
      }}
    >
      <summary>{t("Local devices", "本地设备")} · Witchup Vault</summary>
      {open && (
        <section>
          <p>
            {t(
              "The board works without Vault. For local Codex, pair this device and choose a trusted repository in Vault. Each file read requires approval there. Disconnect or quit from the tray.",
              "使用看板无需安装。要在本机运行 Codex，请在 Vault 配对并选择可信仓库。每次读取文件均需本机批准，可从托盘断开或退出。",
            )}
          </p>
          <a
            href="https://github.com/zxy920319/Witchup-Vault/releases/download/v0.0.7/Witchup-Vault-v0.0.7-Windows-x64.zip"
            target="_blank"
            rel="noreferrer"
          >
            {t(
              "Download Vault for Windows x64 · v0.0.7",
              "下载 Windows x64 版 Vault · v0.0.7",
            )}
          </a>
          <p>
            {t(
              "In Vault open AI → Pair. Enter Hub address",
              "在 Vault 打开 AI → 配对，填写 Hub 地址",
            )}{" "}
            <code>{location.origin}</code> ·{" "}
            {t("Repository project ID", "仓库项目编号")} <code>{project}</code>
          </p>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              void change(
                "pair",
                String(new FormData(e.currentTarget).get("device")).trim(),
              );
            }}
          >
            <label>
              {t("Device ID shown in Vault", "Vault 显示的设备编号")}{" "}
              <input name="device" required autoComplete="off" />
            </label>
            <button>{t("Create pairing code", "生成配对码")}</button>
          </form>
          {code && (
            <p role="status">
              {t(
                "Enter once in Vault within 5 minutes",
                "请在 5 分钟内输入 Vault，仅限一次",
              )}{" "}
              <code>{code}</code>
            </p>
          )}
          {error && (
            <p role="alert">
              {t(
                "Check the device ID and connection. Paired IDs cannot be reused.",
                "请检查设备编号和连接，已配对编号不能复用。",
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
                        "解除配对？Vault 重新连接前，本地任务可能继续运行。",
                      ),
                    ) && change("revoke", d.Device)
                  }
                >
                  {t("Disconnect", "解除配对")}
                </button>
              )}
            </p>
          ))}
        </section>
      )}
    </details>
  );
}

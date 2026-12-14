import { History } from "./vault-history";
import { useEffect, useState, useRef } from "react";
import { Device, vaultAPI } from "./vault";
import { t } from "./pwa-language";
export type TaskProps = {
  csrf: string;
  project: string;
  task: string;
  title: string;
};
export function VaultTask({ csrf, project, task, title }: TaskProps) {
  const [devices, set] = useState<Device[]>([]),
    [device, select] = useState(""),
    [busy, lock] = useState(false),
    [message, say] = useState("");
  const key = useRef("");
  useEffect(() => {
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
  }, [csrf]);
  const eligible = devices.filter(
    (d) => d.Project === project && !d.Revoked && d.Online && d.Codex,
  );
  async function send(form: HTMLFormElement) {
    if (busy) return;
    const data = new FormData(form),
      file = String(data.get("file")),
      prompt = String(data.get("prompt"));
    if (
      !confirm(
        [
          title,
          device,
          project,
          "Codex · " + file,
          prompt,
          t(
            "Send this read-only request for local approval?",
            "发送只读请求，等待本机审批？",
          ),
        ].join("\n"),
      )
    )
      return;
    lock(true);
    key.current ||= crypto.randomUUID();
    try {
      await vaultAPI("/dispatch", csrf, {
        id: key.current,
        device,
        project,
        task,
        file,
        prompt,
        action: "read",
        agent: "codex",
      });
      say(t("Sent. Check Vault for approval.", "已发送，请在 Vault 中审批。"));
    } catch {
      say(
        t(
          "Check connection, active run, file path and task state before retrying.",
          "发送未确认，请核对设备连接、在途任务、相对路径及任务状态。",
        ),
      );
    } finally {
      lock(false);
    }
  }
  return (
    <details className="vault-task">
      <summary>{t("Run with local Codex", "使用本机 Codex")} · Vault</summary>
      <p>
        {t(
          "Read one UTF-8 file up to 64 KiB. After approval in Vault its contents and your prompt go to Codex. No writes or commands.",
          "只读单个 UTF-8 文件，最大 64 KiB。本机批准后将文件与提示发给 Codex，禁止写入和执行命令。",
        )}
      </p>
      {!eligible.length ? (
        <p>
          {t(
            "Open Local devices, connect Vault, select this project’s repository and enable Codex.",
            "请在看板「本地设备」连接 Vault，绑定此项目仓库并启用 Codex。",
          )}{" "}
          {project}
        </p>
      ) : (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            void send(e.currentTarget);
          }}
          onChange={() => {
            key.current = "";
            say("");
          }}
        >
          <label>
            {t("Device and repository", "设备与仓库")}
            <select
              required
              value={device}
              onChange={(e) => select(e.target.value)}
            >
              <option value="">—</option>
              {eligible.map((d) => (
                <option key={d.Device} value={d.Device}>
                  {d.Device} · {project}
                </option>
              ))}
            </select>
          </label>
          <label>
            Codex · {t("Repository file", "仓库相对路径")}
            <input
              name="file"
              placeholder="README.md"
              maxLength={240}
              required
            />
          </label>
          <label>
            {t("Prompt", "任务提示")}
            <textarea
              name="prompt"
              defaultValue={title}
              required
              maxLength={500}
            />
          </label>
          <button disabled={busy || !eligible.some((d) => d.Device === device)}>
            {t("Review and send", "核对并发送")}
          </button>
        </form>
      )}
      <p role="status">{message}</p>
      <History task={task} csrf={csrf} />
    </details>
  );
}

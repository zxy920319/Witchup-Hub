import { t } from "./pwa-language";
import logo from "./assets/witchup.svg";

export function HubRail({
  page,
  project,
}: {
  page: "home" | "calendar";
  project?: string;
}) {
  return (
    <div role="navigation" aria-label="Witchup" className="hub-rail">
      <strong className="hub-brand">
        <img src={logo} alt="" />
        witchup
      </strong>
      <a href="#home" aria-current={page === "home" ? "page" : undefined}>
        {t("Home", "首页")}
      </a>
      <a href={project ? "#board?project=" + project : "#board"}>
        {t("Board", "看板")}
      </a>
      <a
        href={project ? "#calendar?project=" + project : "#calendar"}
        aria-current={page === "calendar" ? "page" : undefined}
      >
        {t("Calendar", "日历")}
      </a>
      <a className="hub-account" href="/owner/">
        {t("Account & sign out", "账户")}
      </a>
    </div>
  );
}

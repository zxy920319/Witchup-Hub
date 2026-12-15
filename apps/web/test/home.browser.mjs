import { readFileSync } from "node:fs";
import { chromium } from "playwright-core";
import assert from "node:assert/strict";
import { fileURLToPath } from "node:url";
const browser = await chromium.launch({ channel: process.platform === "win32" ? "msedge" : "chrome", headless: true });
try {
  const page = await browser.newPage({
    locale: "zh-CN",
    timezoneId: "Asia/Shanghai",
    serviceWorkers: "block",
  });
  page.setDefaultTimeout(4000);
  async function checkRail(selector = ".hub-rail") {
    const rail = page.locator(selector);
    for (const [route, icon] of [
      ["home", "house"],
      ["board", "columns-3"],
      ["calendar", "calendar-days"],
    ]) {
      const svg = rail.locator(`a[href*="#${route}"] svg.lucide-${icon}`);
      await svg.waitFor();
      assert.equal(await svg.getAttribute("stroke-width"), "1.75");
      assert.equal(await svg.getAttribute("aria-hidden"), "true");
      assert.equal((await svg.boundingBox()).width, 18);
    }
  }
  const projects = ["Witchup Hub", "Witchup Vault", "Home Assistant"].map(
    (Name, i) => ({ Name, ID: "11111111-1111-4111-8111-11111111111" + i }),
  );
  let emptyDay = false;
  const eventID = "22222222-2222-4222-8222-222222222222";
  const errors = [];
  page.on(
    "pageerror",
    (e) => errors.push(e.message) && console.error(e.stack?.slice(0, 350)),
  );
  const rows = projects.map((p, i) => [
    {
      ID: crypto.randomUUID(),
      Title: ["检查日历同步", "确认备份目录", "调整客厅照明"][i],
      State: ["blocked", "todo", "in_progress"][i],
      Due: i === 1 ? "2026-01-08" : "",
      Tags: [],
      Evidence: [],
      Criteria: [],
      Key: "WU-0" + i,
      Description: "",
      Reason: "",
      Progress: "",
      Activity: [],
      Specs: [],
      Dependencies: [],
      Summary: "",
      Commit: "",
      Assignee: "",
      Priority: "",
      Parent: null,
    },
  ]);
  let visibleProjects = projects;
  let captures = 0;
  await page.route("**/*", (r) => {
    const req = r.request(),
      path = new URL(req.url()).pathname;
    const core = (name) =>
      readFileSync(
        new URL("../../../cmd/core/" + name, import.meta.url),
        "utf8",
      );
    if (path === "/owner/")
      return r.fulfill({
        contentType: "text/html; charset=utf-8",
        body: core("owner.html").replace("/* hub-theme */", core("hub.css")),
      });
    if (path === "/owner/app.js")
      return r.fulfill({
        contentType: "text/javascript; charset=utf-8",
        body: core("session-drafts.js") + core("owner.js"),
      });
    if (path === "/owner/devices")
      return r.fulfill({ json: { projects: [], devices: [], grants: [] } });
    const asset = {
      "/app/": "index.html",
      "/app/calendar.js": "assets/calendar.js",
      "/app/calendar.css": "calendar.css",
    }[path];
    if (asset)
      return r.fulfill({
        path: fileURLToPath(
          new URL("../calendar-dist/" + asset, import.meta.url),
        ),
      });
    if (path === "/owner/sessions")
      return r.fulfill({
        json: {
          current: "fixture",
          csrf: "test",
          calendar: true,
          sessions: [{ id: "fixture", created: new Date().toISOString() }],
        },
      });
    if (path.startsWith("/app/data/")) {
      if (!path.includes("/agenda/") && req.headers()["x-witchup-project"] !== projects[1].ID)
        return r.fulfill({json:[]});
      return r.fulfill({
        json: emptyDay ? [] : [
          {
            ID: eventID, Version:1, Status:"pending", Project:true,
            ProjectID:projects[1].ID, ProjectName:projects[1].Name,
            Title: "项目讨论",
            Start: path.slice(-10) + "T14:00:00",
            Kind: "event",
            Zone: "Europe/London",
          },
        ],
      });
    }
    if (path === "/app/board/" + projects[0].ID + "/" + rows[0][0].ID)
      return r.fulfill({ json: rows[0] });
    if (path === "/app/board") {
      if (req.method() === "POST") {
        const body = req.postDataJSON();
        rows[projects.findIndex((p) => p.ID === body.Project)].push({
          ...body,
          State: "todo",
          Due: "",
        });
        if (++captures === 1) return r.abort();
        return r.fulfill({ status: 204 });
      }
      return r.fulfill({ json: visibleProjects });
    }
    return r.fulfill({
      json:
        rows[projects.findIndex((p) => path === "/app/board/" + p.ID)] || [],
    });
  });
  await page.clock.install({time:new Date("2026-03-11T15:59:00Z")});
  await page.goto("https://fixture.invalid/app/");
  await page.getByText("检查日历同步").waitFor();
  const meeting = page.locator("a.wh-row").filter({hasText:"项目讨论"});
  await meeting.getByText(projects[1].Name).waitFor();
  assert.ok((await meeting.getAttribute("href")).includes("day=2026-03-11"));
  const tomorrow = page.waitForRequest(r => r.url().endsWith("/app/data/agenda/2026-03-12"));
  await page.clock.fastForward(61000);
  await tomorrow;
  await page.locator('a[href*="day=2026-03-12"]').waitFor();
  await meeting.click();
  await page.locator("dialog[open]").waitFor();
  assert.ok(page.url().includes("project=" + projects[1].ID));
  assert.equal(await page.locator("dialog input").first().inputValue(), "项目讨论");
  emptyDay = true;
  await page.goto("https://fixture.invalid/app/#home");
  await page.getByText("今天暂无日程").waitFor();
  emptyDay = false;
  await page.reload();
  await meeting.waitFor();
  await checkRail();
  for (const width of [1280, 390, 320]) {
    await page.setViewportSize({ width, height: 840 });
    assert(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    );
    if (process.env.HOME_SHOTS)
      await page.screenshot({
        path: process.env.HOME_SHOTS + "/home-" + width + ".png",
        fullPage: true,
      });
  }
  const picker = page.locator(".wh select");
  const title = page.getByRole("textbox", { name: "新待办" });
  const add = page.getByRole("button", {name:"添加", exact:true});
  await picker.selectOption(projects[2].ID);
  await title.fill("保留标题");
  visibleProjects = projects.slice(0,1);
  await add.click();
  await page.getByText(/标题已保留/).waitFor();
  assert.equal(await title.inputValue(),"保留标题");
  assert.equal(await picker.inputValue(),"");
  assert.ok(await add.isDisabled());
  assert.equal(captures,0);
  await picker.selectOption(projects[0].ID);
  assert.ok(await add.isEnabled());
  await title.fill("");
  visibleProjects = projects;
  await page.reload();
  await picker.selectOption(projects[1].ID);
  await page.getByRole("textbox", { name: "新待办" }).fill("整理资料");
  await page.getByRole("button", {name:"添加", exact:true}).click();
  await page.getByText(/保存结果未知/).waitFor();
  visibleProjects = projects.slice(0,1);
  await page.reload();
  await page.getByText(/原项目不可用/).waitFor();
  assert.equal(await title.inputValue(),"整理资料");
  assert.ok(await picker.isDisabled());
  await page.getByRole("button",{name:"仅核对"}).click();
  await page.getByText(/原项目已不可用/).waitFor();
  assert.equal(captures,1);
  visibleProjects = projects;
  await page.reload();
  await page.locator(".wh form").getByRole("button",{name:"重试"}).click();
  await page.getByText("已添加待办").waitFor();
  assert.equal(captures, 1);
  assert.equal(rows[1][1].Title, "整理资料");
  await picker.selectOption(projects[2].ID);
  await title.fill("断线时输入");
  await page.context().setOffline(true);
  await page.getByText(/离线 · 内容可能已过期/).waitFor();
  visibleProjects = projects.slice(0,1);
  await page.context().setOffline(false);
  await page.getByText(/标题已保留/).waitFor();
  assert.equal(await title.inputValue(),"断线时输入");
  assert.ok(await add.isDisabled());
  assert.equal(captures,1);
  await title.fill("");
  await page.waitForFunction(() => document.querySelector(".wh select").value.endsWith("0"));
  visibleProjects = projects;
  await page.reload();
  await page.getByText("检查日历同步").click();
  await page.waitForURL("**/#board?project=*&ticket=*");
  await page.setViewportSize({ width: 1280, height: 840 });
  await page.locator(".project-board .rail").waitFor();
  await checkRail(".project-board .rail");
  assert.equal(
    await page
      .locator(".project-board .rail")
      .evaluate((el) => getComputedStyle(el).backgroundColor),
    "rgb(33, 24, 52)",
  );
  assert.equal(
    await page
      .locator(".heading .primary")
      .evaluate((el) => getComputedStyle(el).backgroundColor),
    "rgb(97, 66, 184)",
  );
  await page.locator("dialog.detail[open] .detail-header button").click();
  const quick = page.locator(".capture input");
  await quick.fill("未提交草稿");
  await page.locator('.rail a[href="#home"]').click();
  await page.locator('.hub-rail a[href="#board"]').click();
  await page.waitForFunction(
    () => document.querySelector(".capture input")?.value === "未提交草稿",
  );
  await quick.fill("");
  await page.setViewportSize({ width: 390, height: 844 });
  const search = page.locator(".board-toolbar input");
  await search.fill("同步");
  await page.locator(".column[data-active] .card").waitFor();
  await page.locator(".heading .primary").click();
  await quick.press("Escape");
  assert.equal(await search.inputValue(), "同步");
  await page.locator(".column[data-active] .card").click();
  await page.locator("dialog.detail[open]").waitFor();
  await page.goBack();
  await page.locator("dialog.detail[open]").waitFor({ state: "hidden" });
  assert.equal(await search.inputValue(), "同步");
  assert.ok(page.url().includes("#board"));
  if (process.env.HOME_SHOTS) {
    await search.fill("");
    for (const width of [390, 1440]) {
      await page.setViewportSize({ width, height: 900 });
      await page.screenshot({
        path: process.env.HOME_SHOTS + "/board-" + width + ".png",
      });
    }
  }
  for (const [route, selector] of [
    ["app/#calendar", ".calendar-content h1"],
    ["owner/", "#account.hub-shell h1"],
  ]) {
    await page.goto("https://fixture.invalid/" + route);
    await page.locator(selector).waitFor();
    for (const width of [1280, 390, 320]) {
      await page.setViewportSize({ width, height: 840 });
      const size = await page.evaluate(() => [
        innerWidth,
        document.documentElement.scrollWidth,
      ]);
      assert.equal(size[0], size[1], route + " " + size);
      if (width === 1280) await checkRail();
      assert.equal(
        await page
          .locator(".hub-rail")
          .evaluate((el) => getComputedStyle(el).backgroundColor),
        "rgb(33, 24, 52)",
      );
      if (process.env.HOME_SHOTS)
        await page.screenshot({
          path:
            process.env.HOME_SHOTS +
            "/" +
            (route === "owner/" ? "account" : "calendar") +
            "-" +
            width +
            ".png",
        });
    }
  }
  assert.deepEqual(errors, []);
  console.log("Home checks passed");
} finally {
  await browser.close();
}

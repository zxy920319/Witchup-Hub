import assert from "node:assert/strict";

export async function checkControlCenter(page, projects, rows) {
  const home = "https://fixture.invalid/app/#home";
  const center = page.locator(".cc-work");
  const path = (i) => "/app/board/" + projects[i].ID + "/" + rows[i][0].ID;
  let reads = 0;
  let fail = true;
  const detail = async (route) => {
    reads++;
    if (fail) {
      fail = false;
      return route.fulfill({ status: 503 });
    }
    const session = {
      ID: crypto.randomUUID(),
      Device: crypto.randomUUID(),
      Provider: "codex",
      Native: crypto.randomUUID(),
      Directory: "fixture",
      Live: true,
      Last: "2026-03-11T13:40:00Z",
    };
    return route.fulfill({
      json: [
        {
          ...rows[0][0],
          Reason: "需要核对日历来源",
          Attention: "decision",
          Progress: "已完成同步测试，等待确认。",
          Sessions: [
            session,
            { ...session, ID: crypto.randomUUID(), Ended: true },
          ],
        },
      ],
    });
  };
  await page.route("**" + path(0), detail);
  await page.goto(home);
  await center.locator(".cc-switch").click();
  assert.equal(await center.locator(".cc-entry").count(), 2);
  assert.equal(reads, 0);
  assert.equal(
    await center.locator("a").first().getAttribute("href"),
    "#board?project=" + projects[0].ID + "&ticket=" + rows[0][0].ID,
  );
  await center.getByText(rows[0][0].Title).click();
  await center.getByText("重试", { exact: true }).click();
  await center.getByText("等待决定").waitFor();
  await center.getByText("已完成同步测试，等待确认。").waitFor();
  assert.equal(await center.getByText("在终端打开").count(), 1);
  assert.equal(await center.getByText("复制交接说明").count(), 2);
  await center.locator("select").selectOption(projects[2].ID);
  assert.equal(await center.locator(".cc-entry").count(), 1);
  assert.equal(await center.getByText("在终端打开").count(), 0);
  await page.route("**" + path(2), (r) => r.fulfill({ json: [rows[2][0]] }));
  await center.getByText(rows[2][0].Title).click();
  await center.getByText("暂无关联会话。").waitFor();
  await center.getByText("暂无进度汇报。").waitFor();

  // A slow detail must never follow the user to another project.
  await center.locator("select").selectOption("");
  const { promise, resolve } = Promise.withResolvers();
  await page.route("**" + path(0), (r) => resolve(r), { times: 1 });
  await center.getByText(rows[0][0].Title).click();
  const late = await promise;
  await center.getByText(rows[2][0].Title).click();
  await center.getByText("暂无关联会话。").waitFor();
  await late.fulfill({ json: [{ ...rows[0][0], Progress: "迟到的结果" }] });
  assert.equal(await center.getByText("迟到的结果").count(), 0);

  await page.setViewportSize({ width: 390, height: 820 });
  await page.evaluate(() => localStorage.setItem("witchup-language", "en"));
  await page.reload();
  await center.getByText("Control Center", { exact: true }).click();
  await center.getByText(rows[0][0].Title).click();
  await center.getByText("Open in Terminal").waitFor();
  assert.ok(await center.evaluate((el) => el.scrollWidth <= el.clientWidth));
  await page.context().setOffline(true);
  await center.waitFor({ state: "detached" });
  await page.goto("about:blank");
  await page.context().setOffline(false);
  await page.route("**/app/board/home/**", (r) => r.fulfill({ json: [] }));
  await page.goto(home);
  await center.locator(".cc-switch").click();
  await center.getByText("No in-progress or blocked tickets.").waitFor();
  await page.unroute("**/app/board/home/**");
  await page.evaluate(() => localStorage.removeItem("witchup-language"));
  await page.setViewportSize({ width: 1280, height: 720 });
  await page.unroute("**" + path(0), detail);
  await page.unroute("**" + path(2));
  await page.goto("about:blank");
}

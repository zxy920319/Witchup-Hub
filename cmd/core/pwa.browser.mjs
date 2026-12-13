import assert from "node:assert/strict";
export async function testApp(browser, origin, password) {
  const page = await browser.newPage({
    locale: "en-GB",
    ignoreHTTPSErrors: true,
    viewport: { width: 390, height: 844 },
    hasTouch: true,
  });
  const app = origin + "/app/";
  page.setDefaultTimeout(9000);
  page.on("pageerror", (e) => console.error(e.message));
  await page.goto(origin + "/owner/");
  assert.equal(
    await page.evaluate(async () => (await fetch("/app/board")).status),
    401,
  );
  await page.getByLabel("Owner password").fill(password);
  await page.getByRole("button", { name: "Sign in" }).click();
  await page.getByText("Open board").click();
  await page.getByText("Child item", { exact: true }).click();
  await page
    .getByRole("dialog")
    .getByText(/Cancelled/)
    .waitFor();
  await page.getByText("Imported details").waitFor();
  await page
    .getByRole("dialog")
    .getByRole("button", { name: /Parent item/ })
    .click();
  await page
    .getByRole("dialog")
    .getByRole("heading", { name: "Parent item" })
    .waitFor();
  await page.getByRole("button", { name: "Close", exact: true }).click();
  assert.equal(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
    true,
  );
  assert.equal(
    await page.evaluate(
      async () =>
        (await fetch("/app/board", { method: "POST", body: "{}" })).status,
    ),
    403,
  );
  await page
    .getByLabel("Project", { exact: true })
    .selectOption({ label: "Second" });
  await page
    .getByText("Child item", { exact: true })
    .waitFor({ state: "detached" });
  await page
    .getByLabel("Project", { exact: true })
    .selectOption({ label: "Home" });
  await page.getByText("Child item", { exact: true }).waitFor();
  await page.evaluate(() => {
    const event = new Event("beforeinstallprompt", { cancelable: true });
    event.prompt = async () => {
      document.body.dataset.prompt = "requested";
    };
    window.dispatchEvent(event);
  });
  await page.getByRole("button", { name: "Install Witchup" }).click();
  assert.equal(
    await page.locator("body").getAttribute("data-prompt"),
    "requested",
  );
  const post = "**/app/board";
  await page.route(post, async (route) => {
    if (route.request().method() !== "POST") return route.continue();
    const response = await route.fetch();
    assert.equal(response.status(), 204);
    await route.abort();
  });
  await page.getByLabel("New ticket").fill("Confirm shipment");
  await page.getByRole("button", { name: "Add", exact: true }).click();
  await page.getByText(/Save unconfirmed/).waitFor();
  await page.unroute(post);
  await page.getByRole("button", { name: "Retry", exact: true }).click();
  await page.getByText("Confirm shipment", { exact: true }).waitFor();
  await page.reload();
  await page.getByText("Confirm shipment", { exact: true }).waitFor();
  assert.equal(
    await page.getByText("Confirm shipment", { exact: true }).count(),
    1,
  );
  await page.getByText("Account & sign out").click();
  await page.getByText("Install Witchup", { exact: true }).click();
  await page.getByText(/Chrome or Edge/).waitFor();
  await page.getByText("Account & sign out").click();
  await page.getByText("Open calendar").click();
  await page.getByText("Account & sign out").waitFor();

  await page.waitForFunction(() => navigator.serviceWorker.controller);
  if (process.env.WITCHUP_TEST_INSTALL === "1") {
    const client = await browser.newBrowserCDPSession();
    const manifestId = app;
    await client.send("PWA.install", {
      manifestId,
      installUrlOrBundleUrl: app,
    });
    try {
      const result = await client.send("PWA.getOsAppState", { manifestId });
      assert.ok(result);
      console.error("Desktop PWA installed");
    } finally {
      await client.send("PWA.uninstall", { manifestId });
      console.error("Desktop PWA removed");
    }
  }
  const cdp = await page.context().newCDPSession(page);
  const manifest = await cdp.send("Page.getAppManifest");
  assert.equal(manifest.errors.length, 0);
  assert.equal(JSON.parse(manifest.data).start_url, "/app/");
  assert.deepEqual(
    await page.evaluate(async () => {
      const cache = await caches.open("witchup-shell-v1");
      return (await cache.keys())
        .map((req) => new URL(req.url).pathname)
        .sort();
    }),
    [
      "/app/",
      "/app/192.png",
      "/app/512.png",
      "/app/calendar.css",
      "/app/calendar.js",
      "/app/manifest.webmanifest",
    ],
  );
  assert.equal(
    await page.evaluate(
      async () =>
        (await fetch("/app/data", { method: "POST", body: "{}" })).status,
    ),
    403,
  );
  const button = (name) => page.getByRole("button", { name, exact: true });
  await page.locator("button.primary").click();
  await page.getByLabel("Title").fill("Walking");
  await button("Save").click();
  await page.getByText("Walking", { exact: true }).click();
  await page.getByLabel("Title").fill("Draft title");
  await page.context().setOffline(true);
  await page.getByText(/Offline ·/).waitFor();
  await button("Save").click();
  await page.getByText(/Unsynced draft/).waitFor();
  await page.reload();
  await page.getByText(/Offline. Reconnect/).waitFor();
  await page.context().setOffline(false);

  await button("Review draft").waitFor();
  const other = await browser.newPage({
    locale: "en-GB",
    ignoreHTTPSErrors: true,
    viewport: { width: 1440, height: 920 },
  });
  other.setDefaultTimeout(6000);
  await other.goto(origin + "/owner/");
  await other.getByLabel("Owner password").fill(password);
  await other.getByRole("button", { name: "Sign in" }).click();
  await other.getByText("Open board").click();
  await other.getByText("Confirm shipment", { exact: true }).waitFor();
  await other.getByRole("link", { name: "Calendar", exact: true }).click();
  await other.getByText("Walking", { exact: true }).click();
  await other.getByLabel("Title").fill("Changed");
  await other.getByRole("button", { name: "Save", exact: true }).click();
  await other.getByText("Changed", { exact: true }).waitFor();
  await other.close();
  await button("Review draft").click();
  await button("Save").click();
  await page.getByText(/Changed on another device/).waitFor();
  await button("Close").click();
  await page.getByText(/Unsynced draft/).waitFor();
  await page.getByText("Changed", { exact: true }).waitFor();
  assert.ok(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  );
  await page.getByText("Account & sign out").click();
  await button("Sign out").click();
  assert.equal(
    await page.evaluate(async () => (await fetch("/app/board")).status),
    401,
  );
  await page.getByLabel("Owner password").waitFor();
  assert.equal(
    await page.evaluate(() => localStorage.getItem("witchup-draft")),
    null,
  );
  assert.equal(
    await page.evaluate(() => caches.has("witchup-shell-v1")),
    false,
  );
  await page.close();
}

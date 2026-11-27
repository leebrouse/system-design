import { expect, test } from "@playwright/test";

test("registered user creates, resolves, and observes a short link", async ({ page, browser }) => {
  const baseURL = String(test.info().project.use.baseURL ?? "http://127.0.0.1:3000");
  const mutationHeaders = { Origin: new URL(baseURL).origin };
  const suffix = Date.now().toString(36).slice(-7);
  const email = `e2e-${suffix}@example.com`;
  const alias = `e2e${suffix}`;

  const guestContext = await browser.newContext({ baseURL });
  const guestPage = await guestContext.newPage();
  await guestPage.goto("/");
  await expect(guestPage).toHaveURL(/\/login$/);
  await guestContext.close();

  await page.goto("/login");
  await page.getByRole("tab", { name: "注册" }).click();
  await page.getByLabel("显示名称").fill("E2E Owner");
  await page.getByLabel("邮箱").fill(email);
  await page.getByLabel("密码", { exact: true }).fill("correct horse battery staple");
  await page.getByRole("button", { name: "创建账户" }).click();

  await expect(page.getByText("账户已创建，请使用新账户登录")).toBeVisible();
  await page.getByLabel("邮箱").fill(email);
  await page.getByLabel("密码", { exact: true }).fill("correct horse battery staple");
  await page.locator("button.auth-submit").click();

  await expect(page.getByRole("heading", { name: "链接", exact: true })).toBeVisible();
  await page.getByRole("button", { name: "新建短链" }).click();
  await page.getByPlaceholder("https://example.com/campaign").fill("https://example.com/campaign/e2e");
  await page.getByPlaceholder("launch-2026").fill(alias);
  await page.getByRole("dialog").getByRole("button", { name: "创建短链", exact: true }).click();

  await expect(page.getByText("短链已创建")).toBeVisible();
  await expect(page.getByText(`/${alias}`, { exact: true })).toBeVisible();

  const unknown = await page.request.get(`http://localhost:8080/missing-${suffix}`, {
    maxRedirects: 0,
  });
  expect(unknown.status()).toBe(404);

  const disable = await page.request.patch(`/api/v1/links/${alias}`, {
    data: { is_active: false },
    headers: mutationHeaders,
  });
  expect(disable.status()).toBe(200);
  const disabledRedirect = await page.request.get(`http://localhost:8080/${alias}`, {
    maxRedirects: 0,
  });
  expect(disabledRedirect.status()).toBe(410);
  const enable = await page.request.patch(`/api/v1/links/${alias}`, {
    data: { is_active: true },
    headers: mutationHeaders,
  });
  expect(enable.status()).toBe(200);

  const otherContext = await browser.newContext({ baseURL });
  const otherEmail = `other-${suffix}@example.com`;
  expect(
    (
      await otherContext.request.post("/api/v1/auth/register", {
        data: {
          email: otherEmail,
          display_name: "Other Owner",
          password: "correct horse battery staple",
        },
        headers: mutationHeaders,
      })
    ).status(),
  ).toBe(201);
  expect(
    (
      await otherContext.request.post("/api/v1/auth/login", {
        data: { email: otherEmail, password: "correct horse battery staple" },
        headers: mutationHeaders,
      })
    ).status(),
  ).toBe(200);
  expect((await otherContext.request.get(`/api/v1/links/${alias}`)).status()).toBe(404);
  await otherContext.close();

  const redirect = await page.request.get(`http://localhost:8080/${alias}`, {
    maxRedirects: 0,
  });
  expect(redirect.status()).toBe(302);
  expect(redirect.headers()["location"]).toBe("https://example.com/campaign/e2e");

  await expect
    .poll(
      async () => {
        const response = await page.request.get(`/api/v1/links/${alias}/stats?days=7`);
        if (!response.ok()) {
          return -1;
        }
        const payload = (await response.json()) as { total_clicks: number };
        return payload.total_clicks;
      },
      { timeout: 20_000 },
    )
    .toBe(1);

  await page.getByText(`/${alias}`, { exact: true }).click();
  await expect(page.getByRole("heading", { name: `/${alias}` })).toBeVisible();
  await expect(page.getByRole("heading", { name: "点击趋势" })).toBeVisible();
  await expect(page.getByText("1 次点击")).toBeVisible();

  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "链接", exact: true })).toBeVisible();
  await expect(page.getByText(`/${alias}`, { exact: true })).toBeVisible();
  const hasHorizontalOverflow = await page.evaluate(
    () => document.documentElement.scrollWidth > window.innerWidth + 1,
  );
  expect(hasHorizontalOverflow).toBe(false);

  const cleanup = await page.request.delete(`/api/v1/links/${alias}`, {
    headers: mutationHeaders,
  });
  expect(cleanup.status()).toBe(204);
});

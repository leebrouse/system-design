import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router-dom";
import { afterEach, describe, expect, it, vi } from "vitest";
import { AppShell } from "./AppShell";

describe("AppShell", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("keeps the signed-in user visible when logout fails", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () =>
        new Response(
          JSON.stringify({
            error: { code: "auth_unavailable", message: "退出服务暂时不可用" },
          }),
          {
            status: 503,
            headers: { "Content-Type": "application/json" },
          },
        ),
      ),
    );
    const queryClient = new QueryClient({
      defaultOptions: { mutations: { retry: false } },
    });
    const user = {
      id: 1,
      email: "owner@example.com",
      display_name: "Link Owner",
      role: "user" as const,
    };
    queryClient.setQueryData(["me"], user);

    render(
      <QueryClientProvider client={queryClient}>
        <MemoryRouter>
          <AppShell />
        </MemoryRouter>
      </QueryClientProvider>,
    );

    await userEvent.click(screen.getAllByRole("button", { name: "退出登录" })[0]);
    expect(await screen.findByRole("alert")).toHaveTextContent("退出服务暂时不可用");
    expect(queryClient.getQueryData(["me"])).toEqual(user);
  });
});

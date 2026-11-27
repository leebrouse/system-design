import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { ClickTrend } from "./ClickTrend";

describe("ClickTrend", () => {
  it("summarizes and labels the supplied daily clicks", () => {
    render(
      <ClickTrend
        days={[
          { day: "2026-11-25", count: 4 },
          { day: "2026-11-26", count: 10 },
          { day: "2026-11-27", count: 0 },
        ]}
      />,
    );

    expect(screen.getByText("14 次点击")).toBeInTheDocument();
    expect(screen.getByText("峰值 10")).toBeInTheDocument();
    expect(
      screen.getByRole("img", { name: "最近 30 天每日点击量柱状图" }),
    ).toBeInTheDocument();
  });
});

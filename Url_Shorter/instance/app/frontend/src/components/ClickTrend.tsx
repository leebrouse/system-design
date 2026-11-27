import { BarChart3 } from "lucide-react";
import type { DailyClicks } from "../types";
import { formatDate, formatNumber } from "../lib/format";

export function ClickTrend({ days }: { days: DailyClicks[] }) {
  const max = Math.max(1, ...days.map((item) => item.count));
  const total = days.reduce((sum, item) => sum + item.count, 0);
  const peak = Math.max(...days.map((item) => item.count), 0);

  return (
    <section className="trend-panel" aria-labelledby="trend-title">
      <div className="section-heading">
        <div>
          <span className="eyebrow">最近 30 天</span>
          <h2 id="trend-title">点击趋势</h2>
        </div>
        <div className="trend-summary">
          <span>{formatNumber(total)} 次点击</span>
          <span>峰值 {formatNumber(peak)}</span>
        </div>
      </div>

      {total === 0 ? (
        <div className="chart-empty">
          <BarChart3 size={24} aria-hidden="true" />
          <span>这个时间窗口还没有点击</span>
        </div>
      ) : (
        <div className="chart-shell">
          <div className="chart-bars" role="img" aria-label="最近 30 天每日点击量柱状图">
            {days.map((item, index) => {
              const height = item.count === 0 ? 2 : Math.max(7, (item.count / max) * 100);
              const showDate = index === 0 || index === days.length - 1 || index % 7 === 0;
              return (
                <div className="chart-column" key={item.day}>
                  <span className="chart-value">{item.count > 0 ? formatNumber(item.count) : ""}</span>
                  <div className="chart-track">
                    <div
                      className="chart-bar"
                      style={{ height: `${height}%` }}
                      title={`${formatDate(item.day)}：${formatNumber(item.count)} 次`}
                    />
                  </div>
                  <span className="chart-date">{showDate ? item.day.slice(5) : ""}</span>
                </div>
              );
            })}
          </div>
        </div>
      )}
    </section>
  );
}

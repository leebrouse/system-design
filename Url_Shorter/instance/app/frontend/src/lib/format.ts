import type { LinkStatus } from "../types";

export const statusLabels: Record<LinkStatus, string> = {
  active: "有效",
  disabled: "已停用",
  expired: "已过期",
};

export function formatDate(value: string | null, withTime = false): string {
  if (!value) {
    return "永不过期";
  }
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return "日期未知";
  }
  return new Intl.DateTimeFormat("zh-CN", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    ...(withTime
      ? {
          hour: "2-digit",
          minute: "2-digit",
        }
      : {}),
  }).format(date);
}

export function formatNumber(value: number): string {
  return new Intl.NumberFormat("zh-CN").format(value);
}

export function toDateTimeLocal(value: string | null): string {
  if (!value) {
    return "";
  }
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return "";
  }
  const offset = date.getTimezoneOffset() * 60_000;
  return new Date(date.getTime() - offset).toISOString().slice(0, 16);
}

export function fromDateTimeLocal(value: string): string | null {
  if (!value) {
    return null;
  }
  return new Date(value).toISOString();
}

export function truncateMiddle(value: string, maxLength = 64): string {
  if (value.length <= maxLength) {
    return value;
  }
  const edge = Math.floor((maxLength - 3) / 2);
  return `${value.slice(0, edge)}...${value.slice(-edge)}`;
}

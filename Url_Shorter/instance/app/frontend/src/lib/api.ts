import type {
  CreateLinkInput,
  DashboardSummary,
  LinkItem,
  LinkPage,
  LinkStats,
  UpdateLinkInput,
  User,
} from "../types";

interface APIErrorPayload {
  error?: {
    code?: string;
    message?: string;
    field?: string;
  };
}

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly field?: string;

  constructor(status: number, message: string, code = "request_failed", field?: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.field = field;
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(path, {
    credentials: "include",
    headers: {
      "Content-Type": "application/json",
      ...init?.headers,
    },
    ...init,
  });

  if (!response.ok) {
    let payload: APIErrorPayload = {};
    try {
      payload = (await response.json()) as APIErrorPayload;
    } catch {
      // Keep a stable fallback when a proxy or dependency returns non-JSON.
    }
    throw new ApiError(
      response.status,
      payload.error?.message ?? "请求失败，请稍后重试",
      payload.error?.code,
      payload.error?.field,
    );
  }
  if (response.status === 204) {
    return undefined as T;
  }
  return (await response.json()) as T;
}

export const api = {
  register(input: { email: string; display_name: string; password: string }) {
    return request<User>("/api/v1/auth/register", {
      method: "POST",
      body: JSON.stringify(input),
    });
  },

  login(input: { email: string; password: string }) {
    return request<User>("/api/v1/auth/login", {
      method: "POST",
      body: JSON.stringify(input),
    });
  },

  logout() {
    return request<void>("/api/v1/auth/logout", { method: "POST" });
  },

  me() {
    return request<User>("/api/v1/auth/me");
  },

  dashboard() {
    return request<DashboardSummary>("/api/v1/dashboard");
  },

  listLinks(params: {
    page?: number;
    pageSize?: number;
    query?: string;
    status?: string;
  }) {
    const search = new URLSearchParams({
      page: String(params.page ?? 1),
      page_size: String(params.pageSize ?? 20),
    });
    if (params.query) {
      search.set("q", params.query);
    }
    if (params.status) {
      search.set("status", params.status);
    }
    return request<LinkPage>(`/api/v1/links?${search.toString()}`);
  },

  createLink(input: CreateLinkInput) {
    return request<LinkItem>("/api/v1/links", {
      method: "POST",
      body: JSON.stringify(input),
    });
  },

  getLink(code: string) {
    return request<LinkItem>(`/api/v1/links/${encodeURIComponent(code)}`);
  },

  updateLink(code: string, input: UpdateLinkInput) {
    return request<LinkItem>(`/api/v1/links/${encodeURIComponent(code)}`, {
      method: "PATCH",
      body: JSON.stringify(input),
    });
  },

  deleteLink(code: string) {
    return request<void>(`/api/v1/links/${encodeURIComponent(code)}`, {
      method: "DELETE",
    });
  },

  linkStats(code: string, days = 30) {
    return request<LinkStats>(
      `/api/v1/links/${encodeURIComponent(code)}/stats?days=${days}`,
    );
  },
};

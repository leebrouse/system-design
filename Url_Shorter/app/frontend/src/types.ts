export type LinkStatus = "active" | "disabled" | "expired";

export interface User {
  id: number;
  email: string;
  display_name: string;
  role: "user" | "admin";
}

export interface LinkItem {
  id: number;
  code: string;
  short_url: string;
  long_url: string;
  status: LinkStatus;
  is_active: boolean;
  is_custom_alias: boolean;
  expires_at: string | null;
  created_at: string;
  updated_at: string;
  last_modified_by: number;
  total_clicks: number;
}

export interface LinkPage {
  items: LinkItem[];
  total: number;
  page: number;
  page_size: number;
}

export interface DashboardSummary {
  total_links: number;
  active_links: number;
  today_clicks: number;
  recent_clicks: number;
}

export interface DailyClicks {
  day: string;
  count: number;
}

export interface LinkStats {
  link: LinkItem;
  total_clicks: number;
  days: DailyClicks[];
}

export interface CreateLinkInput {
  long_url: string;
  custom_alias?: string;
  expires_at?: string | null;
}

export interface UpdateLinkInput {
  long_url?: string;
  is_active?: boolean;
  expires_at?: string | null;
  clear_expiry?: boolean;
}

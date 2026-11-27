import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ArrowUpRight,
  CalendarClock,
  Check,
  ChevronLeft,
  ChevronRight,
  CircleOff,
  Copy,
  Edit3,
  ExternalLink,
  Link2,
  LoaderCircle,
  MousePointerClick,
  Plus,
  Power,
  Search,
  Trash2,
} from "lucide-react";
import { type ReactNode, useDeferredValue, useEffect, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { LinkFormDialog } from "../components/LinkFormDialog";
import { StatusBadge } from "../components/StatusBadge";
import { Toast } from "../components/Toast";
import { api, ApiError } from "../lib/api";
import { formatDate, formatNumber, truncateMiddle } from "../lib/format";
import type { LinkItem } from "../types";

const statusOptions = [
  { value: "", label: "全部" },
  { value: "active", label: "有效" },
  { value: "disabled", label: "停用" },
  { value: "expired", label: "过期" },
];

export function DashboardPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [query, setQuery] = useState("");
  const deferredQuery = useDeferredValue(query);
  const [status, setStatus] = useState("");
  const [page, setPage] = useState(1);
  const [createOpen, setCreateOpen] = useState(false);
  const [editingLink, setEditingLink] = useState<LinkItem | null>(null);
  const [toast, setToast] = useState("");
  const [copiedCode, setCopiedCode] = useState("");

  useEffect(() => {
    setPage(1);
  }, [deferredQuery, status]);

  const dashboard = useQuery({
    queryKey: ["dashboard"],
    queryFn: api.dashboard,
  });
  const links = useQuery({
    queryKey: ["links", deferredQuery, status, page],
    queryFn: () =>
      api.listLinks({
        page,
        pageSize: 20,
        query: deferredQuery,
        status,
      }),
  });

  const refresh = () =>
    Promise.all([
      queryClient.invalidateQueries({ queryKey: ["links"] }),
      queryClient.invalidateQueries({ queryKey: ["dashboard"] }),
    ]);

  const toggle = useMutation({
    mutationFn: (link: LinkItem) =>
      api.updateLink(link.code, { is_active: !link.is_active }),
    async onSuccess(_, link) {
      await refresh();
      setToast(link.is_active ? "短链已停用" : "短链已启用");
    },
    onError(err) {
      setToast(err instanceof ApiError ? err.message : "状态更新失败");
    },
  });

  const remove = useMutation({
    mutationFn: (code: string) => api.deleteLink(code),
    async onSuccess() {
      await refresh();
      setToast("短链已删除");
    },
    onError(err) {
      setToast(err instanceof ApiError ? err.message : "删除失败");
    },
  });

  async function copyLink(link: LinkItem) {
    try {
      await navigator.clipboard.writeText(link.short_url);
      setCopiedCode(link.code);
      window.setTimeout(() => setCopiedCode(""), 1600);
    } catch {
      setToast("无法访问剪贴板");
    }
  }

  const totalPages = links.data ? Math.max(1, Math.ceil(links.data.total / links.data.page_size)) : 1;

  return (
    <div className="dashboard-page">
      <header className="page-heading">
        <div>
          <span className="eyebrow">工作台</span>
          <h1>链接</h1>
          <p>创建稳定入口，管理目标与生命周期。</p>
        </div>
        <button className="button button-primary" onClick={() => setCreateOpen(true)}>
          <Plus size={18} />
          新建短链
        </button>
      </header>

      <section className="summary-grid" aria-label="账户概览">
        <SummaryCard
          label="链接总数"
          value={dashboard.data?.total_links}
          icon={<Link2 size={19} />}
          tone="teal"
        />
        <SummaryCard
          label="有效链接"
          value={dashboard.data?.active_links}
          icon={<Check size={19} />}
          tone="blue"
        />
        <SummaryCard
          label="今日点击"
          value={dashboard.data?.today_clicks}
          icon={<MousePointerClick size={19} />}
          tone="rust"
        />
        <SummaryCard
          label="近 30 天点击"
          value={dashboard.data?.recent_clicks}
          icon={<ArrowUpRight size={19} />}
          tone="amber"
        />
      </section>

      <section className="links-panel" aria-labelledby="links-title">
        <div className="links-toolbar">
          <div>
            <span className="eyebrow">入口清单</span>
            <h2 id="links-title">短链</h2>
          </div>
          <div className="toolbar-controls">
            <label className="search-box">
              <Search size={17} aria-hidden="true" />
              <input
                value={query}
                onChange={(event) => setQuery(event.target.value)}
                placeholder="搜索短码或目标地址"
                aria-label="搜索短码或目标地址"
              />
            </label>
            <div className="segmented" role="group" aria-label="按状态筛选">
              {statusOptions.map((option) => (
                <button
                  key={option.value}
                  className={status === option.value ? "active" : ""}
                  onClick={() => setStatus(option.value)}
                  type="button"
                >
                  {option.label}
                </button>
              ))}
            </div>
          </div>
        </div>

        {links.isLoading ? (
          <div className="table-loading">
            <LoaderCircle className="spin" size={22} />
            <span>正在读取链接</span>
          </div>
        ) : links.isError ? (
          <div className="inline-error">
            <CircleOff size={22} />
            <span>{links.error instanceof ApiError ? links.error.message : "无法读取链接"}</span>
            <button className="button button-secondary" onClick={() => links.refetch()}>
              重试
            </button>
          </div>
        ) : links.data?.items.length === 0 ? (
          <div className="empty-links">
            <div className="empty-icon">
              <Link2 size={24} />
            </div>
            <strong>{deferredQuery || status ? "没有匹配的短链" : "还没有短链"}</strong>
            <span>{deferredQuery || status ? "调整筛选条件后再试" : "创建第一条短链开始使用"}</span>
            {!deferredQuery && !status && (
              <button className="button button-primary" onClick={() => setCreateOpen(true)}>
                <Plus size={17} />
                创建短链
              </button>
            )}
          </div>
        ) : (
          <>
            <div className="links-table-wrap">
              <table className="links-table">
                <thead>
                  <tr>
                    <th>短链</th>
                    <th>目标地址</th>
                    <th>状态</th>
                    <th>到期</th>
                    <th className="numeric">点击</th>
                    <th className="actions-column">操作</th>
                  </tr>
                </thead>
                <tbody>
                  {links.data?.items.map((link) => (
                    <tr key={link.id}>
                      <td>
                        <button className="code-link" onClick={() => navigate(`/links/${link.code}`)}>
                          <span>/{link.code}</span>
                          {link.is_custom_alias && <small>别名</small>}
                        </button>
                      </td>
                      <td>
                        <a
                          className="target-link"
                          href={link.long_url}
                          target="_blank"
                          rel="noreferrer"
                          title={link.long_url}
                        >
                          <span className="target-text">{truncateMiddle(link.long_url, 58)}</span>
                          <ExternalLink size={13} />
                        </a>
                      </td>
                      <td>
                        <StatusBadge status={link.status} />
                      </td>
                      <td className="date-cell">
                        <CalendarClock size={14} />
                        {formatDate(link.expires_at)}
                      </td>
                      <td className="numeric click-cell">{formatNumber(link.total_clicks)}</td>
                      <td>
                        <div className="row-actions">
                          <button
                            className="icon-button"
                            onClick={() => copyLink(link)}
                            title={copiedCode === link.code ? "已复制" : "复制短链"}
                            aria-label={copiedCode === link.code ? "已复制" : "复制短链"}
                          >
                            {copiedCode === link.code ? <Check size={16} /> : <Copy size={16} />}
                          </button>
                          <button
                            className="icon-button"
                            onClick={() => setEditingLink(link)}
                            title="编辑短链"
                            aria-label="编辑短链"
                          >
                            <Edit3 size={16} />
                          </button>
                          <button
                            className="icon-button"
                            onClick={() => toggle.mutate(link)}
                            disabled={toggle.isPending || link.status === "expired"}
                            title={link.is_active ? "停用短链" : "启用短链"}
                            aria-label={link.is_active ? "停用短链" : "启用短链"}
                          >
                            <Power size={16} />
                          </button>
                          <button
                            className="icon-button icon-button-danger"
                            onClick={() => {
                              if (window.confirm(`删除 /${link.code}？该短码将不能再次使用。`)) {
                                remove.mutate(link.code);
                              }
                            }}
                            title="删除短链"
                            aria-label="删除短链"
                          >
                            <Trash2 size={16} />
                          </button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            <div className="pagination">
              <span>
                共 {formatNumber(links.data?.total ?? 0)} 条 · 第 {page} / {totalPages} 页
              </span>
              <div>
                <button
                  className="icon-button"
                  onClick={() => setPage((value) => Math.max(1, value - 1))}
                  disabled={page <= 1}
                  title="上一页"
                  aria-label="上一页"
                >
                  <ChevronLeft size={17} />
                </button>
                <button
                  className="icon-button"
                  onClick={() => setPage((value) => Math.min(totalPages, value + 1))}
                  disabled={page >= totalPages}
                  title="下一页"
                  aria-label="下一页"
                >
                  <ChevronRight size={17} />
                </button>
              </div>
            </div>
          </>
        )}
      </section>

      <LinkFormDialog
        open={createOpen}
        onClose={() => setCreateOpen(false)}
        onSaved={setToast}
      />
      <LinkFormDialog
        open={Boolean(editingLink)}
        link={editingLink}
        onClose={() => setEditingLink(null)}
        onSaved={setToast}
      />
      {toast && <Toast message={toast} onClose={() => setToast("")} />}
    </div>
  );
}

function SummaryCard({
  label,
  value,
  icon,
  tone,
}: {
  label: string;
  value: number | undefined;
  icon: ReactNode;
  tone: "teal" | "blue" | "rust" | "amber";
}) {
  return (
    <div className={`summary-card tone-${tone}`}>
      <div className="summary-icon">{icon}</div>
      <div>
        <span>{label}</span>
        <strong>{value === undefined ? "—" : formatNumber(value)}</strong>
      </div>
    </div>
  );
}

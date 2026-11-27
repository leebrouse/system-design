import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ArrowLeft,
  CalendarClock,
  Check,
  Copy,
  Edit3,
  ExternalLink,
  Link2,
  LoaderCircle,
  MousePointerClick,
  Power,
  Trash2,
} from "lucide-react";
import { type ReactNode, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { ClickTrend } from "../components/ClickTrend";
import { LinkFormDialog } from "../components/LinkFormDialog";
import { StatusBadge } from "../components/StatusBadge";
import { Toast } from "../components/Toast";
import { api, ApiError } from "../lib/api";
import { formatDate, formatNumber } from "../lib/format";

export function LinkDetailPage() {
  const { code = "" } = useParams();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [editOpen, setEditOpen] = useState(false);
  const [toast, setToast] = useState("");
  const [copied, setCopied] = useState(false);

  const link = useQuery({
    queryKey: ["link", code],
    queryFn: () => api.getLink(code),
  });
  const stats = useQuery({
    queryKey: ["link-stats", code],
    queryFn: () => api.linkStats(code, 30),
  });

  const refresh = () =>
    Promise.all([
      queryClient.invalidateQueries({ queryKey: ["link", code] }),
      queryClient.invalidateQueries({ queryKey: ["links"] }),
      queryClient.invalidateQueries({ queryKey: ["dashboard"] }),
      queryClient.invalidateQueries({ queryKey: ["link-stats", code] }),
    ]);

  const toggle = useMutation({
    mutationFn: () => api.updateLink(code, { is_active: !link.data?.is_active }),
    async onSuccess() {
      await refresh();
      setToast("链接状态已更新");
    },
    onError(err) {
      setToast(err instanceof ApiError ? err.message : "状态更新失败");
    },
  });

  const remove = useMutation({
    mutationFn: () => api.deleteLink(code),
    async onSuccess() {
      await queryClient.invalidateQueries({ queryKey: ["links"] });
      await queryClient.invalidateQueries({ queryKey: ["dashboard"] });
      navigate("/", { replace: true });
    },
    onError(err) {
      setToast(err instanceof ApiError ? err.message : "删除失败");
    },
  });

  async function copyLink() {
    if (!link.data) {
      return;
    }
    try {
      await navigator.clipboard.writeText(link.data.short_url);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1600);
    } catch {
      setToast("无法访问剪贴板");
    }
  }

  if (link.isLoading) {
    return (
      <div className="detail-loading">
        <LoaderCircle className="spin" size={24} />
        <span>正在读取链接</span>
      </div>
    );
  }
  if (link.isError || !link.data) {
    return (
      <div className="fatal-state">
        <strong>{link.error instanceof ApiError ? link.error.message : "无法读取链接"}</strong>
        <button className="button button-secondary" onClick={() => navigate("/")}>
          返回工作台
        </button>
      </div>
    );
  }

  const item = link.data;
  const daily = stats.data?.days ?? [];

  return (
    <div className="detail-page">
      <button className="back-link" onClick={() => navigate("/")}>
        <ArrowLeft size={16} />
        返回链接
      </button>

      <header className="detail-heading">
        <div>
          <div className="detail-code-line">
            <span className="eyebrow">短链详情</span>
            <StatusBadge status={item.status} />
          </div>
          <h1>/{item.code}</h1>
          <a href={item.long_url} target="_blank" rel="noreferrer" className="detail-target">
            {item.long_url}
            <ExternalLink size={14} />
          </a>
        </div>
        <div className="detail-actions">
          <button className="button button-secondary" onClick={copyLink}>
            {copied ? <Check size={17} /> : <Copy size={17} />}
            {copied ? "已复制" : "复制短链"}
          </button>
          <button className="button button-secondary" onClick={() => setEditOpen(true)}>
            <Edit3 size={17} />
            编辑
          </button>
          <button
            className="button button-secondary"
            onClick={() => toggle.mutate()}
            disabled={toggle.isPending || item.status === "expired"}
          >
            <Power size={17} />
            {item.is_active ? "停用" : "启用"}
          </button>
          <button
            className="icon-button icon-button-danger detail-delete"
            onClick={() => {
              if (window.confirm(`删除 /${item.code}？该短码将不能再次使用。`)) {
                remove.mutate();
              }
            }}
            title="删除短链"
            aria-label="删除短链"
          >
            <Trash2 size={17} />
          </button>
        </div>
      </header>

      <section className="detail-metrics" aria-label="链接指标">
        <Metric label="累计点击" value={formatNumber(item.total_clicks)} icon={<MousePointerClick size={19} />} />
        <Metric label="创建时间" value={formatDate(item.created_at, true)} icon={<Link2 size={19} />} />
        <Metric label="到期时间" value={formatDate(item.expires_at)} icon={<CalendarClock size={19} />} />
        <Metric label="最近修改" value={formatDate(item.updated_at, true)} icon={<Edit3 size={19} />} />
      </section>

      {stats.isLoading ? (
        <div className="trend-loading">
          <LoaderCircle className="spin" size={20} />
          <span>正在读取点击趋势</span>
        </div>
      ) : stats.isError ? (
        <div className="inline-error">
          <span>点击趋势暂时不可用</span>
          <button className="button button-secondary" onClick={() => stats.refetch()}>
            重试
          </button>
        </div>
      ) : (
        <ClickTrend days={daily} />
      )}

      <section className="detail-info-panel">
        <div>
          <span className="eyebrow">公开入口</span>
          <strong>{item.short_url}</strong>
        </div>
        <div>
          <span className="eyebrow">短码类型</span>
          <strong>{item.is_custom_alias ? "自定义别名" : "系统生成"}</strong>
        </div>
        <div>
          <span className="eyebrow">所有者 ID</span>
          <strong>#{item.last_modified_by}</strong>
        </div>
      </section>

      <LinkFormDialog
        open={editOpen}
        link={item}
        onClose={() => setEditOpen(false)}
        onSaved={setToast}
      />
      {toast && <Toast message={toast} onClose={() => setToast("")} />}
    </div>
  );
}

function Metric({
  label,
  value,
  icon,
}: {
  label: string;
  value: string;
  icon: ReactNode;
}) {
  return (
    <div className="detail-metric">
      <span className="metric-icon">{icon}</span>
      <span>{label}</span>
      <strong>{value}</strong>
    </div>
  );
}

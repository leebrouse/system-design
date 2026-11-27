import { useMutation, useQueryClient } from "@tanstack/react-query";
import { CalendarClock, Link2, LoaderCircle, X } from "lucide-react";
import { FormEvent, useEffect, useId, useState } from "react";
import { api, ApiError } from "../lib/api";
import { fromDateTimeLocal, toDateTimeLocal } from "../lib/format";
import type { LinkItem } from "../types";

interface LinkFormDialogProps {
  open: boolean;
  link?: LinkItem | null;
  onClose: () => void;
  onSaved: (message: string) => void;
}

export function LinkFormDialog({ open, link, onClose, onSaved }: LinkFormDialogProps) {
  const titleId = useId();
  const queryClient = useQueryClient();
  const [longURL, setLongURL] = useState("");
  const [alias, setAlias] = useState("");
  const [expiresAt, setExpiresAt] = useState("");
  const [clearExpiry, setClearExpiry] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!open) {
      return;
    }
    setLongURL(link?.long_url ?? "");
    setAlias(link?.code ?? "");
    setExpiresAt(toDateTimeLocal(link?.expires_at ?? null));
    setClearExpiry(false);
    setError("");
  }, [link, open]);

  useEffect(() => {
    if (!open) {
      return;
    }
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        onClose();
      }
    };
    document.addEventListener("keydown", onKeyDown);
    return () => document.removeEventListener("keydown", onKeyDown);
  }, [onClose, open]);

  const save = useMutation({
    mutationFn: async () => {
      if (link) {
        return api.updateLink(link.code, {
          long_url: longURL,
          expires_at: clearExpiry ? null : fromDateTimeLocal(expiresAt),
          clear_expiry: clearExpiry,
        });
      }
      return api.createLink({
        long_url: longURL,
        custom_alias: alias.trim() || undefined,
        expires_at: fromDateTimeLocal(expiresAt),
      });
    },
    async onSuccess() {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ["links"] }),
        queryClient.invalidateQueries({ queryKey: ["dashboard"] }),
        queryClient.invalidateQueries({ queryKey: ["link"] }),
      ]);
      onSaved(link ? "短链已更新" : "短链已创建");
      onClose();
    },
    onError(err) {
      setError(err instanceof ApiError ? err.message : "保存失败，请稍后重试");
    },
  });

  if (!open) {
    return null;
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    setError("");
    try {
      const parsed = new URL(longURL);
      if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
        setError("目标地址只支持 HTTP 或 HTTPS");
        return;
      }
    } catch {
      setError("请输入完整的目标 URL");
      return;
    }
    save.mutate();
  }

  return (
    <div className="modal-backdrop" onMouseDown={onClose}>
      <section
        className="modal"
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        onMouseDown={(event) => event.stopPropagation()}
      >
        <header className="modal-header">
          <div>
            <span className="eyebrow">{link ? "更新入口" : "新建入口"}</span>
            <h2 id={titleId}>{link ? "编辑短链" : "创建短链"}</h2>
          </div>
          <button className="icon-button" onClick={onClose} title="关闭" aria-label="关闭">
            <X size={18} />
          </button>
        </header>

        <form className="modal-form" onSubmit={submit}>
          <label className="field">
            <span>目标 URL</span>
            <div className="field-control">
              <Link2 size={17} aria-hidden="true" />
              <input
                value={longURL}
                onChange={(event) => setLongURL(event.target.value)}
                placeholder="https://example.com/campaign"
                autoFocus
                required
              />
            </div>
          </label>

          <label className="field">
            <span>自定义别名 {!link && <small>可选</small>}</span>
            <div className="field-control">
              <span className="field-prefix">/</span>
              <input
                value={alias}
                onChange={(event) => setAlias(event.target.value)}
                placeholder="launch-2026"
                minLength={4}
                maxLength={16}
                pattern="[0-9A-Za-z_-]{4,16}"
                disabled={Boolean(link)}
              />
            </div>
          </label>

          <label className="field">
            <span>过期时间 <small>可选</small></span>
            <div className="field-control">
              <CalendarClock size={17} aria-hidden="true" />
              <input
                type="datetime-local"
                value={expiresAt}
                onChange={(event) => {
                  setExpiresAt(event.target.value);
                  if (event.target.value) {
                    setClearExpiry(false);
                  }
                }}
              />
            </div>
          </label>

          {link?.expires_at && (
            <label className="checkbox-row">
              <input
                type="checkbox"
                checked={clearExpiry}
                onChange={(event) => {
                  setClearExpiry(event.target.checked);
                  if (event.target.checked) {
                    setExpiresAt("");
                  }
                }}
              />
              <span>移除过期时间</span>
            </label>
          )}

          {error && (
            <div className="form-notice error" role="alert">
              {error}
            </div>
          )}

          <footer className="modal-actions">
            <button type="button" className="button button-secondary" onClick={onClose}>
              取消
            </button>
            <button type="submit" className="button button-primary" disabled={save.isPending}>
              {save.isPending && <LoaderCircle className="spin" size={17} />}
              {link ? "保存更改" : "创建短链"}
            </button>
          </footer>
        </form>
      </section>
    </div>
  );
}

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Eye, EyeOff, LoaderCircle, LockKeyhole, Mail, UserRound } from "lucide-react";
import { FormEvent, useState } from "react";
import { Navigate, useNavigate } from "react-router-dom";
import { useCurrentUser } from "../components/ProtectedRoute";
import { api, ApiError } from "../lib/api";

type Mode = "login" | "register";

export function AuthPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const currentUser = useCurrentUser();
  const [mode, setMode] = useState<Mode>("login");
  const [email, setEmail] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");

  const login = useMutation({
    mutationFn: api.login,
    onSuccess(user) {
      queryClient.setQueryData(["me"], user);
      navigate("/", { replace: true });
    },
    onError(err) {
      setError(messageFor(err));
    },
  });

  const register = useMutation({
    mutationFn: api.register,
    onSuccess() {
      setMode("login");
      setPassword("");
      setError("");
      setNotice("账户已创建，请使用新账户登录");
    },
    onError(err) {
      setError(messageFor(err));
    },
  });

  if (currentUser.data) {
    return <Navigate to="/" replace />;
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    setError("");
    setNotice("");
    if (mode === "login") {
      login.mutate({ email, password });
      return;
    }
    register.mutate({ email, display_name: displayName, password });
  }

  function switchMode(next: Mode) {
    setMode(next);
    setError("");
    setNotice("");
  }

  const pending = login.isPending || register.isPending;

  return (
    <main className="auth-page">
      <section className="auth-brand-panel" aria-label="短链工作台">
        <div className="auth-brand-top">
          <span className="auth-index">LINK / OPS</span>
          <span className="auth-year">2026</span>
        </div>
        <div className="auth-wordmark">
          <span>短链</span>
          <strong>工作台</strong>
        </div>
        <div className="auth-path" aria-hidden="true">
          <span className="path-node node-a" />
          <span className="path-line line-a" />
          <span className="path-node node-b" />
          <span className="path-line line-b" />
          <span className="path-node node-c" />
        </div>
        <div className="auth-brand-footer">
          <span>STABLE IDENTIFIERS</span>
          <span>ASYNC SIGNALS</span>
        </div>
      </section>

      <section className="auth-form-panel">
        <div className="auth-form-wrap">
          <div className="auth-heading">
            <span className="eyebrow">{mode === "login" ? "欢迎回来" : "创建账户"}</span>
            <h1>{mode === "login" ? "登录工作台" : "开始管理短链"}</h1>
          </div>

          <div className="auth-tabs" role="tablist" aria-label="账户操作">
            <button
              type="button"
              role="tab"
              aria-selected={mode === "login"}
              className={mode === "login" ? "active" : ""}
              onClick={() => switchMode("login")}
            >
              登录
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={mode === "register"}
              className={mode === "register" ? "active" : ""}
              onClick={() => switchMode("register")}
            >
              注册
            </button>
          </div>

          <form className="auth-form" onSubmit={submit}>
            {mode === "register" && (
              <label className="field">
                <span>显示名称</span>
                <div className="field-control">
                  <UserRound size={17} aria-hidden="true" />
                  <input
                    value={displayName}
                    onChange={(event) => setDisplayName(event.target.value)}
                    autoComplete="name"
                    placeholder="你的称呼"
                    required
                    maxLength={80}
                  />
                </div>
              </label>
            )}

            <label className="field">
              <span>邮箱</span>
              <div className="field-control">
                <Mail size={17} aria-hidden="true" />
                <input
                  type="email"
                  value={email}
                  onChange={(event) => setEmail(event.target.value)}
                  autoComplete="email"
                  placeholder="name@example.com"
                  required
                />
              </div>
            </label>

            <label className="field">
              <span>密码</span>
              <div className="field-control">
                <LockKeyhole size={17} aria-hidden="true" />
                <input
                  type={showPassword ? "text" : "password"}
                  value={password}
                  onChange={(event) => setPassword(event.target.value)}
                  autoComplete={mode === "login" ? "current-password" : "new-password"}
                  placeholder={mode === "register" ? "至少 8 个字符" : "输入密码"}
                  aria-label="密码"
                  required
                  minLength={8}
                />
                <button
                  type="button"
                  className="field-action"
                  onClick={() => setShowPassword((value) => !value)}
                  title={showPassword ? "隐藏密码" : "显示密码"}
                  aria-label={showPassword ? "隐藏密码" : "显示密码"}
                >
                  {showPassword ? <EyeOff size={17} /> : <Eye size={17} />}
                </button>
              </div>
            </label>

            {notice && <div className="form-notice success">{notice}</div>}
            {error && (
              <div className="form-notice error" role="alert">
                {error}
              </div>
            )}

            <button className="button button-primary auth-submit" type="submit" disabled={pending}>
              {pending && <LoaderCircle className="spin" size={18} />}
              {mode === "login" ? "登录" : "创建账户"}
            </button>
          </form>
        </div>
      </section>
    </main>
  );
}

function messageFor(error: unknown): string {
  if (error instanceof ApiError) {
    return error.message;
  }
  return "请求失败，请稍后重试";
}

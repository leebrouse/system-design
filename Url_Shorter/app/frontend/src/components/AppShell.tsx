import { useMutation, useQueryClient } from "@tanstack/react-query";
import { LayoutDashboard, Link2, LogOut } from "lucide-react";
import { NavLink, Outlet, useLocation, useNavigate } from "react-router-dom";
import { api } from "../lib/api";
import { useCurrentUser } from "./ProtectedRoute";

const routeTitles: Record<string, string> = {
  "/": "链接工作台",
};

export function AppShell() {
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const location = useLocation();
  const currentUser = useCurrentUser();
  const logout = useMutation({
    mutationFn: api.logout,
    onSettled: () => {
      queryClient.removeQueries({ queryKey: ["me"] });
      queryClient.clear();
      navigate("/login", { replace: true });
    },
  });
  const title = location.pathname.startsWith("/links/")
    ? "链接详情"
    : (routeTitles[location.pathname] ?? "短链工作台");

  return (
    <div className="app-frame">
      <aside className="sidebar">
        <div className="brand-lockup">
          <div className="brand-mark" aria-hidden="true">
            <Link2 size={20} strokeWidth={2.4} />
          </div>
          <div>
            <strong>短链工作台</strong>
            <span>Link operations</span>
          </div>
        </div>

        <nav className="side-nav" aria-label="主导航">
          <NavLink
            to="/"
            end
            className={({ isActive }) => (isActive ? "nav-item active" : "nav-item")}
          >
            <LayoutDashboard size={18} />
            <span>链接</span>
          </NavLink>
        </nav>

        <div className="side-rule" />
        <div className="side-note">
          <span className="side-note-label">实例</span>
          <strong>本地运行</strong>
          <span>PostgreSQL · Redis · Kafka</span>
        </div>

        <div className="sidebar-account">
          <div className="avatar">{currentUser.data?.display_name.slice(0, 1).toUpperCase()}</div>
          <div className="account-copy">
            <strong>{currentUser.data?.display_name}</strong>
            <span>{currentUser.data?.email}</span>
          </div>
          <button
            className="icon-button sidebar-logout"
            onClick={() => logout.mutate()}
            title="退出登录"
            aria-label="退出登录"
          >
            <LogOut size={17} />
          </button>
        </div>
      </aside>

      <div className="app-main">
        <header className="mobile-header">
          <div className="brand-lockup compact">
            <div className="brand-mark" aria-hidden="true">
              <Link2 size={18} />
            </div>
            <strong>短链工作台</strong>
          </div>
          <button
            className="icon-button"
            onClick={() => logout.mutate()}
            title="退出登录"
            aria-label="退出登录"
          >
            <LogOut size={18} />
          </button>
        </header>
        <div className="page-topline">
          <span>{title}</span>
          <span className="topline-context">{currentUser.data?.display_name}</span>
        </div>
        <main className="page-content">
          <Outlet />
        </main>
      </div>
    </div>
  );
}

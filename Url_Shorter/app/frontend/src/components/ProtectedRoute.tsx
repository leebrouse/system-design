import { useQuery } from "@tanstack/react-query";
import { Navigate, Outlet, useLocation } from "react-router-dom";
import { api, ApiError } from "../lib/api";

export function useCurrentUser() {
  return useQuery({
    queryKey: ["me"],
    queryFn: api.me,
    retry: false,
    staleTime: 30_000,
  });
}

export function ProtectedRoute() {
  const location = useLocation();
  const currentUser = useCurrentUser();

  if (currentUser.isLoading) {
    return (
      <div className="route-loading" aria-label="正在加载账户">
        <div className="route-loading-mark" />
        <span>正在进入工作台</span>
      </div>
    );
  }
  if (currentUser.error instanceof ApiError && currentUser.error.status === 401) {
    return <Navigate to="/login" replace state={{ from: location.pathname }} />;
  }
  if (currentUser.isError) {
    return (
      <div className="fatal-state">
        <strong>无法读取账户状态</strong>
        <button className="button button-secondary" onClick={() => currentUser.refetch()}>
          重试
        </button>
      </div>
    );
  }
  return <Outlet />;
}

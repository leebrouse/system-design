import type { LinkStatus } from "../types";
import { statusLabels } from "../lib/format";

export function StatusBadge({ status }: { status: LinkStatus }) {
  return (
    <span className={`status-badge status-${status}`}>
      <span className="status-dot" aria-hidden="true" />
      {statusLabels[status]}
    </span>
  );
}

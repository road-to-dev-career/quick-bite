"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { updateStoreOrderStatus } from "@/features/store-owner/api";
import { getClientErrorMessage } from "@/lib/fetcher";

type StoreOrderActionsProps = {
  orderId: string;
  currentStatus: string;
};

const transitions: Record<string, string[]> = {
  pending: ["accepted", "canceled"],
  accepted: ["preparing", "canceled"],
  preparing: ["ready", "canceled"],
};

export function StoreOrderActions({
  orderId,
  currentStatus,
}: StoreOrderActionsProps) {
  const router = useRouter();
  const [message, setMessage] = useState("");
  const [isError, setIsError] = useState(false);
  const [pendingStatus, setPendingStatus] = useState<string | null>(null);

  const nextStatuses = transitions[currentStatus] ?? [];
  if (nextStatuses.length === 0) {
    return null;
  }

  const handleUpdate = async (status: string) => {
    setPendingStatus(status);
    setMessage("");
    setIsError(false);

    try {
      await updateStoreOrderStatus(orderId, status);
      setMessage("ステータスを更新しました");
      router.refresh();
    } catch (error) {
      setIsError(true);
      setMessage(getClientErrorMessage(error, "ステータス更新に失敗しました"));
    } finally {
      setPendingStatus(null);
    }
  };

  return (
    <div style={{ display: "grid", gap: "12px" }}>
      <div style={{ display: "flex", gap: "12px", flexWrap: "wrap" }}>
        {nextStatuses.map((status) => (
          <button
            key={status}
            type="button"
            disabled={pendingStatus !== null}
            onClick={() => handleUpdate(status)}
            style={{
              height: "40px",
              padding: "0 16px",
              border: "none",
              borderRadius: "8px",
              background: status === "canceled" ? "var(--danger)" : "var(--primary)",
              color: "#ffffff",
              fontWeight: 700,
            }}
          >
            {pendingStatus === status ? "更新中..." : status}
          </button>
        ))}
      </div>
      {message ? (
        <p style={{ margin: 0, color: isError ? "var(--danger)" : "var(--success)" }}>
          {message}
        </p>
      ) : null}
    </div>
  );
}

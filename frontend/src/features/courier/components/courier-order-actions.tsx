"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import {
  assignCourierOrder,
  deliverCourierOrder,
} from "@/features/courier/api";
import { getClientErrorMessage } from "@/lib/fetcher";

type CourierOrderActionsProps = {
  orderId: string;
  currentStatus: string;
};

export function CourierOrderActions({
  orderId,
  currentStatus,
}: CourierOrderActionsProps) {
  const router = useRouter();
  const [message, setMessage] = useState("");
  const [isError, setIsError] = useState(false);
  const [isSubmitting, setIsSubmitting] = useState(false);

  const handleAssign = async () => {
    setIsSubmitting(true);
    setMessage("");
    setIsError(false);
    try {
      await assignCourierOrder(orderId);
      setMessage("担当に設定しました");
      router.refresh();
    } catch (error) {
      setIsError(true);
      setMessage(getClientErrorMessage(error, "担当設定に失敗しました"));
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleDeliver = async () => {
    setIsSubmitting(true);
    setMessage("");
    setIsError(false);
    try {
      await deliverCourierOrder(orderId);
      setMessage("配達完了にしました");
      router.refresh();
    } catch (error) {
      setIsError(true);
      setMessage(getClientErrorMessage(error, "配達完了に失敗しました"));
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <div style={{ display: "grid", gap: "12px" }}>
      <div style={{ display: "flex", gap: "12px", flexWrap: "wrap" }}>
        {currentStatus === "ready" ? (
          <button type="button" disabled={isSubmitting} onClick={handleAssign} style={buttonStyle}>
            {isSubmitting ? "更新中..." : "担当する"}
          </button>
        ) : null}
        {currentStatus === "delivering" ? (
          <button type="button" disabled={isSubmitting} onClick={handleDeliver} style={buttonStyle}>
            {isSubmitting ? "更新中..." : "配達完了"}
          </button>
        ) : null}
      </div>
      {message ? (
        <p style={{ margin: 0, color: isError ? "var(--danger)" : "var(--success)" }}>
          {message}
        </p>
      ) : null}
    </div>
  );
}

const buttonStyle = {
  height: "40px",
  padding: "0 16px",
  border: "none",
  borderRadius: "8px",
  background: "var(--primary)",
  color: "#ffffff",
  fontWeight: 700,
} as const;

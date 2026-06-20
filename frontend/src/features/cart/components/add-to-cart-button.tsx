"use client";

import { useState } from "react";
import { addCartItem } from "@/features/cart/api";
import { getClientErrorMessage } from "@/lib/fetcher";

type AddToCartButtonProps = {
  menuItemId: string;
  isAvailable: boolean;
};

export function AddToCartButton({
  menuItemId,
  isAvailable,
}: AddToCartButtonProps) {
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [statusMessage, setStatusMessage] = useState("");
  const [isError, setIsError] = useState(false);

  const handleAddToCart = async () => {
    if (!isAvailable || isSubmitting) {
      return;
    }

    setIsSubmitting(true);
    setStatusMessage("");
    setIsError(false);

    try {
      await addCartItem({
        menu_item_id: menuItemId,
        quantity: 1,
      });
      setStatusMessage("カートに追加しました");
    } catch (error) {
      setIsError(true);
      setStatusMessage(getClientErrorMessage(error, "カート追加に失敗しました"));
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <div style={{ display: "grid", gap: "10px" }}>
      <button
        type="button"
        onClick={handleAddToCart}
        disabled={!isAvailable || isSubmitting}
        style={{
          height: "44px",
          border: "none",
          borderRadius: "999px",
          background:
            !isAvailable || isSubmitting
              ? "var(--surface-muted)"
              : "var(--primary)",
          color: !isAvailable || isSubmitting ? "var(--muted)" : "#ffffff",
          fontWeight: 700,
          cursor: !isAvailable || isSubmitting ? "default" : "pointer",
        }}
      >
        {!isAvailable
          ? "販売停止中"
          : isSubmitting
            ? "追加中..."
            : "カートに追加"}
      </button>
      {statusMessage ? (
        <p
          style={{
            margin: 0,
            fontSize: "12px",
            lineHeight: 1.5,
            color: isError ? "var(--danger)" : "var(--success)",
          }}
        >
          {statusMessage}
        </p>
      ) : null}
    </div>
  );
}

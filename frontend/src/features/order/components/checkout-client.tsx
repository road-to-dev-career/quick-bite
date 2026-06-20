"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import type { Cart } from "@/features/cart/types";
import { createOrder } from "@/features/order/api";
import { getClientErrorMessage } from "@/lib/fetcher";

type CheckoutClientProps = {
  cart: Cart;
};

export function CheckoutClient({ cart }: CheckoutClientProps) {
  const router = useRouter();
  const [deliveryAddress, setDeliveryAddress] = useState("");
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [errorMessage, setErrorMessage] = useState("");

  const handleSubmit = async () => {
    setIsSubmitting(true);
    setErrorMessage("");

    try {
      await createOrder({ delivery_address: deliveryAddress });
      router.push("/orders?created=1");
      router.refresh();
    } catch (error) {
      setErrorMessage(getClientErrorMessage(error, "注文作成に失敗しました"));
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <div
      style={{
        display: "grid",
        gridTemplateColumns: "minmax(0, 1fr) 380px",
        gap: "24px",
        alignItems: "start",
      }}
    >
      <section
        style={{
          background: "var(--surface)",
          border: "1px solid rgba(17,17,17,0.06)",
          borderRadius: "8px",
          padding: "24px",
          boxShadow: "var(--shadow-soft)",
        }}
      >
        <span className="page-kicker">Checkout</span>
        <h1 style={{ margin: "14px 0 8px", fontSize: "36px" }}>注文確認</h1>
        <p style={{ margin: "0 0 20px", color: "var(--muted)" }}>
          配達先を入力して注文を確定します。
        </p>

        <div style={{ display: "grid", gap: "16px" }}>
          <label style={{ display: "grid", gap: "8px" }}>
            <span style={{ fontSize: "14px", fontWeight: 600 }}>配達先住所</span>
            <textarea
              value={deliveryAddress}
              onChange={(event) => setDeliveryAddress(event.target.value)}
              rows={4}
              placeholder="東京都渋谷区..."
              style={{
                width: "100%",
                borderRadius: "14px",
                border: "1px solid var(--border)",
                padding: "12px 14px",
                resize: "vertical",
                background: "var(--surface-elevated)",
                font: "inherit",
              }}
            />
          </label>

          {errorMessage ? (
            <p style={{ margin: 0, color: "var(--danger)", fontSize: "14px" }}>
              {errorMessage}
            </p>
          ) : null}
        </div>
      </section>

      <section
        className="summary-sticky"
        style={{
          background: "var(--surface)",
          border: "1px solid rgba(17,17,17,0.06)",
          borderRadius: "8px",
          padding: "24px",
          boxShadow: "var(--shadow-soft)",
        }}
      >
        <h2 style={{ margin: "0 0 16px", fontSize: "24px" }}>注文内容</h2>
        <div style={{ display: "grid", gap: "12px" }}>
          {cart.items.map((item) => (
            <div
              key={item.id}
              style={{
                display: "flex",
                alignItems: "center",
                justifyContent: "space-between",
                gap: "16px",
              }}
            >
              <span>
                {item.name} x {item.quantity}
              </span>
              <span>{item.subtotal}円</span>
            </div>
          ))}
          <div style={rowStyle}>
            <span>小計</span>
            <span>{cart.subtotal}円</span>
          </div>
          <div style={rowStyle}>
            <span>配達料</span>
            <span>{cart.delivery_fee}円</span>
          </div>
          <div
            style={{
              ...rowStyle,
              paddingTop: "12px",
              borderTop: "1px solid var(--border)",
              fontWeight: 700,
            }}
          >
            <span>合計</span>
            <span>{cart.total_amount}円</span>
          </div>
        </div>

        <button
          type="button"
          disabled={isSubmitting}
          onClick={handleSubmit}
          style={{
            marginTop: "20px",
            width: "100%",
            height: "48px",
            border: "none",
            borderRadius: "999px",
            background: isSubmitting ? "var(--surface-muted)" : "var(--primary)",
            color: isSubmitting ? "var(--muted)" : "#ffffff",
            fontWeight: 700,
          }}
        >
          {isSubmitting ? "注文中..." : "注文を確定する"}
        </button>
      </section>
    </div>
  );
}

const rowStyle = {
  display: "flex",
  alignItems: "center",
  justifyContent: "space-between",
} as const;

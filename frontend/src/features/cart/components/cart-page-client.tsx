"use client";

import Link from "next/link";
import { useMemo, useState } from "react";
import { useRouter } from "next/navigation";
import type { Cart } from "@/features/cart/types";
import { fetchNoContent, getClientErrorMessage } from "@/lib/fetcher";

type CartPageClientProps = {
  initialCart: Cart;
};

export function CartPageClient({ initialCart }: CartPageClientProps) {
  const router = useRouter();
  const [cart, setCart] = useState(initialCart);
  const [pendingItemId, setPendingItemId] = useState<string | null>(null);
  const [message, setMessage] = useState("");
  const [isError, setIsError] = useState(false);

  const hasItems = cart.items.length > 0;

  const totals = useMemo(() => {
    const subtotal = cart.items.reduce((sum, item) => sum + item.subtotal, 0);
    return {
      subtotal,
      deliveryFee: cart.delivery_fee,
      totalAmount: subtotal + cart.delivery_fee,
    };
  }, [cart]);

  const handleQuantityChange = async (cartItemId: string, quantity: number) => {
    setPendingItemId(cartItemId);
    setMessage("");
    setIsError(false);

    try {
      await fetchNoContent(`/api/cart/items/${cartItemId}`, {
        method: "PATCH",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({ quantity }),
      });

      setCart((current) => ({
        ...current,
        items: current.items.map((item) =>
          item.id === cartItemId
            ? {
                ...item,
                quantity,
                subtotal: quantity * item.price_at_added,
              }
            : item,
        ),
      }));
      setMessage("数量を更新しました");
    } catch (error) {
      setIsError(true);
      setMessage(getClientErrorMessage(error, "数量更新に失敗しました"));
    } finally {
      setPendingItemId(null);
    }
  };

  const handleDelete = async (cartItemId: string) => {
    setPendingItemId(cartItemId);
    setMessage("");
    setIsError(false);

    try {
      await fetchNoContent(`/api/cart/items/${cartItemId}`, {
        method: "DELETE",
      });

      setCart((current) => ({
        ...current,
        items: current.items.filter((item) => item.id !== cartItemId),
      }));
      setMessage("商品を削除しました");
    } catch (error) {
      setIsError(true);
      setMessage(getClientErrorMessage(error, "削除に失敗しました"));
    } finally {
      setPendingItemId(null);
    }
  };

  return (
    <div
      style={{
        display: "grid",
        gridTemplateColumns: "minmax(0, 1fr) 360px",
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
        <div style={{ marginBottom: "16px" }}>
          <span className="page-kicker">Cart</span>
          <h1 style={{ margin: "14px 0 8px", fontSize: "36px" }}>カート</h1>
          <p style={{ margin: 0, color: "var(--muted)", lineHeight: 1.6 }}>
            {cart.store.name} の商品を注文します。
          </p>
        </div>

        {message ? (
          <p
            style={{
              margin: "0 0 16px",
              color: isError ? "var(--danger)" : "var(--success)",
              fontSize: "14px",
            }}
          >
            {message}
          </p>
        ) : null}

        {!hasItems ? (
          <p style={{ margin: 0, color: "var(--muted)" }}>
            カートは空です。
          </p>
        ) : (
          <div style={{ display: "grid", gap: "16px" }}>
            {cart.items.map((item) => {
              const isPending = pendingItemId === item.id;
              return (
                <article
                  key={item.id}
                  style={{
                    display: "grid",
                    gridTemplateColumns: "minmax(0, 1fr) auto",
                    gap: "16px",
                    alignItems: "center",
                    paddingBottom: "16px",
                    borderBottom: "1px solid var(--border)",
                  }}
                >
                  <div>
                    <h2 style={{ margin: "0 0 6px", fontSize: "18px" }}>
                      {item.name}
                    </h2>
                    <div
                      style={{
                        display: "flex",
                        alignItems: "center",
                        gap: "8px",
                        flexWrap: "wrap",
                        color: "var(--muted)",
                        fontSize: "14px",
                      }}
                    >
                      <span>単価: {item.price_at_added}円</span>
                      <span>数量:</span>
                      <button
                        type="button"
                        disabled={isPending || item.quantity <= 1}
                        onClick={() =>
                          handleQuantityChange(item.id, item.quantity - 1)
                        }
                        style={smallButtonStyle}
                      >
                        -
                      </button>
                      <span>{item.quantity}</span>
                      <button
                        type="button"
                        disabled={isPending}
                        onClick={() =>
                          handleQuantityChange(item.id, item.quantity + 1)
                        }
                        style={smallButtonStyle}
                      >
                        +
                      </button>
                    </div>
                  </div>
                  <div style={{ display: "grid", gap: "8px", justifyItems: "end" }}>
                    <div style={{ fontWeight: 700 }}>{item.subtotal}円</div>
                    <button
                      type="button"
                      disabled={isPending}
                      onClick={() => handleDelete(item.id)}
                      style={{
                        border: "none",
                        background: "transparent",
                        color: "var(--danger)",
                        cursor: isPending ? "default" : "pointer",
                        fontWeight: 600,
                      }}
                    >
                      削除
                    </button>
                  </div>
                </article>
              );
            })}
          </div>
        )}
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
        <h2 style={{ margin: "0 0 16px", fontSize: "24px" }}>お会計</h2>
        <div style={{ display: "grid", gap: "12px", fontSize: "15px" }}>
          <div style={rowStyle}>
            <span>小計</span>
            <span>{totals.subtotal}円</span>
          </div>
          <div style={rowStyle}>
            <span>配達料</span>
            <span>{totals.deliveryFee}円</span>
          </div>
          <div
            style={{
              ...rowStyle,
              paddingTop: "12px",
              borderTop: "1px solid var(--border)",
              fontWeight: 700,
              fontSize: "18px",
            }}
          >
            <span>合計</span>
            <span>{totals.totalAmount}円</span>
          </div>
        </div>

        <div style={{ marginTop: "20px", display: "grid", gap: "12px" }}>
          <Link
            href="/stores"
            style={{
              display: "grid",
              placeItems: "center",
              height: "46px",
              borderRadius: "999px",
              border: "1px solid var(--border)",
              fontWeight: 700,
            }}
          >
            買い物を続ける
          </Link>
          <button
            type="button"
            disabled={!hasItems}
            onClick={() => router.push("/checkout")}
            style={{
              height: "48px",
              border: "none",
              borderRadius: "999px",
              background: hasItems ? "var(--primary)" : "var(--surface-muted)",
              color: hasItems ? "#ffffff" : "var(--muted)",
              fontWeight: 700,
              cursor: hasItems ? "pointer" : "default",
            }}
          >
            注文確認へ進む
          </button>
        </div>
      </section>
    </div>
  );
}

const rowStyle = {
  display: "flex",
  alignItems: "center",
  justifyContent: "space-between",
} as const;

const smallButtonStyle = {
  width: "30px",
  height: "30px",
  borderRadius: "999px",
  border: "1px solid var(--border)",
  background: "var(--surface-elevated)",
  cursor: "pointer",
} as const;

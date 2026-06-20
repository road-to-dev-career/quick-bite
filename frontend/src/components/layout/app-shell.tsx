import Link from "next/link";
import type { ReactNode } from "react";
import { LogoutButton } from "@/features/auth/components/logout-button";

type AppShellProps = {
  children: ReactNode;
};

export function AppShell({ children }: AppShellProps) {
  return (
    <div
      style={{
        minHeight: "100vh",
        display: "flex",
        flexDirection: "column",
      }}
    >
      <header
        style={{
          borderBottom: "1px solid rgba(255,255,255,0.08)",
          background: "#111111",
          color: "#ffffff",
          position: "sticky",
          top: 0,
          zIndex: 20,
        }}
      >
        <div
          style={{
            maxWidth: "1200px",
            margin: "0 auto",
            padding: "16px 24px",
            display: "flex",
            alignItems: "center",
            justifyContent: "space-between",
            gap: "16px",
            flexWrap: "wrap",
          }}
        >
          <div style={{ display: "flex", alignItems: "center", gap: "14px" }}>
            <Link
              href="/stores"
              style={{ fontSize: "24px", fontWeight: 800, color: "var(--primary)" }}
            >
              QuickBite
            </Link>
            <span
              style={{
                display: "inline-flex",
                alignItems: "center",
                minHeight: "28px",
                padding: "0 10px",
                borderRadius: "999px",
                background: "rgba(6, 193, 103, 0.14)",
                color: "#d8ffe8",
                fontSize: "12px",
                fontWeight: 700,
              }}
            >
              Delivery Demo
            </span>
          </div>
          <div
            style={{
              flex: "1 1 280px",
              maxWidth: "420px",
              minWidth: "220px",
            }}
          >
            <div
              style={{
                height: "44px",
                display: "flex",
                alignItems: "center",
                padding: "0 14px",
                borderRadius: "999px",
                background: "#232323",
                color: "#9fdfbd",
                fontSize: "14px",
              }}
            >
              近くのお店や料理を探す
            </div>
          </div>
          <div style={{ display: "flex", alignItems: "center", gap: "16px", flexWrap: "wrap" }}>
          <nav style={{ display: "flex", alignItems: "center", gap: "16px" }}>
            <Link href="/stores" style={navLinkStyle}>
              店舗一覧
            </Link>
            <Link href="/cart" style={navLinkStyle}>
              カート
            </Link>
            <Link href="/orders" style={navLinkStyle}>
              注文履歴
            </Link>
            <Link href="/store/orders" style={navLinkStyle}>
              店舗
            </Link>
            <Link href="/courier/orders" style={navLinkStyle}>
              配達
            </Link>
          </nav>
          <LogoutButton />
          </div>
        </div>
      </header>
      <div style={{ flex: 1 }}>{children}</div>
    </div>
  );
}

const navLinkStyle = {
  fontSize: "14px",
  fontWeight: 600,
  color: "#d0d0ca",
} as const;

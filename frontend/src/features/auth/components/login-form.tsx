"use client";

import { FormEvent, useState } from "react";
import { useRouter } from "next/navigation";
import { login } from "@/features/auth/api";

export function LoginForm() {
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [errorMessage, setErrorMessage] = useState("");
  const [isSubmitting, setIsSubmitting] = useState(false);

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setIsSubmitting(true);
    setErrorMessage("");

    try {
      await login({ email, password });
      router.push("/stores");
      router.refresh();
    } catch (error) {
      const message =
        error instanceof Error ? error.message : "ログインに失敗しました";
      setErrorMessage(message);
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <main
      className="login-layout"
      style={{
        minHeight: "calc(100vh - 73px)",
        display: "grid",
        gridTemplateColumns: "minmax(0, 1.1fr) minmax(360px, 440px)",
        alignItems: "stretch",
        padding: "24px",
        gap: "24px",
      }}
    >
      <section
        className="login-hero hero-panel"
        style={{
          minHeight: "calc(100vh - 122px)",
          display: "grid",
        }}
      >
        <div
          className="hero-panel__image"
          style={{
            backgroundImage:
              "url('https://images.unsplash.com/photo-1515003197210-e0cd71810b5f?auto=format&fit=crop&w=1400&q=80')",
          }}
        />
        <div className="hero-panel__content">
          <span
            className="page-kicker"
            style={{
              background: "rgba(255,255,255,0.14)",
              borderColor: "rgba(6, 193, 103, 0.28)",
              color: "#dfffea",
            }}
          >
            QuickBite Experience
          </span>
          <h1 style={{ margin: 0, fontSize: "56px", lineHeight: 0.96 }}>
            すぐ届く
            <br />
            ごはん体験。
          </h1>
          <p style={{ margin: 0, maxWidth: "520px", color: "rgba(255,255,255,0.84)", lineHeight: 1.7 }}>
            フードデリバリーらしい画面遷移を、注文ユーザー、店舗、配達員の3ロールでそのまま体験できます。
          </p>
        </div>
      </section>
      <section
        style={{
          width: "100%",
          maxWidth: "420px",
          background: "var(--surface)",
          border: "1px solid rgba(17,17,17,0.08)",
          borderRadius: "8px",
          padding: "36px",
          boxShadow: "var(--shadow-card)",
          justifySelf: "center",
          alignSelf: "center",
        }}
      >
        <div style={{ marginBottom: "24px" }}>
          <span className="page-kicker">Sign in</span>
          <h1 style={{ margin: "14px 0 8px", fontSize: "32px" }}>ログイン</h1>
          <p style={{ margin: 0, color: "var(--muted)", lineHeight: 1.6 }}>
            注文ユーザー、店舗、配達員としてそれぞれの導線を確認できます。
          </p>
        </div>

        <form onSubmit={handleSubmit} style={{ display: "grid", gap: "16px" }}>
          <label style={{ display: "grid", gap: "8px" }}>
            <span style={{ fontSize: "14px", fontWeight: 600 }}>
              メールアドレス
            </span>
            <input
              type="email"
              value={email}
              onChange={(event) => setEmail(event.target.value)}
              placeholder="customer@example.com"
              required
              style={inputStyle}
            />
          </label>

          <label style={{ display: "grid", gap: "8px" }}>
            <span style={{ fontSize: "14px", fontWeight: 600 }}>
              パスワード
            </span>
            <input
              type="password"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              placeholder="password"
              required
              style={inputStyle}
            />
          </label>

          {errorMessage ? (
            <p
              style={{
                margin: 0,
                color: "var(--danger)",
                fontSize: "14px",
                lineHeight: 1.5,
              }}
            >
              {errorMessage}
            </p>
          ) : null}

          <button
            type="submit"
            disabled={isSubmitting}
            style={{
              height: "48px",
              border: "none",
              borderRadius: "999px",
              background: isSubmitting
                ? "var(--surface-muted)"
                : "var(--primary)",
              color: isSubmitting ? "var(--muted)" : "#ffffff",
              fontWeight: 700,
              cursor: isSubmitting ? "default" : "pointer",
            }}
          >
            {isSubmitting ? "送信中..." : "ログイン"}
          </button>
        </form>
      </section>
    </main>
  );
}

const inputStyle = {
  width: "100%",
  height: "48px",
  borderRadius: "14px",
  border: "1px solid var(--border)",
  padding: "0 14px",
  background: "var(--surface-elevated)",
} as const;

"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { logout } from "@/features/auth/api";

export function LogoutButton() {
  const router = useRouter();
  const [isSubmitting, setIsSubmitting] = useState(false);

  const handleLogout = async () => {
    if (isSubmitting) {
      return;
    }

    setIsSubmitting(true);
    try {
      await logout();
      router.push("/login");
      router.refresh();
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <button
      type="button"
      onClick={handleLogout}
      disabled={isSubmitting}
      style={{
        height: "40px",
        padding: "0 14px",
        borderRadius: "999px",
        border: "1px solid rgba(255,255,255,0.14)",
        background: "transparent",
        color: "#f2f2ed",
        fontWeight: 700,
        cursor: isSubmitting ? "default" : "pointer",
      }}
    >
      {isSubmitting ? "ログアウト中..." : "ログアウト"}
    </button>
  );
}

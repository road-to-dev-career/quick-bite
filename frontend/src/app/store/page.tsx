import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { ApiError } from "@/lib/fetcher";
import { StoreDashboardClient } from "@/features/store-owner/components/store-dashboard-client";
import {
  getOwnStore,
  getStoreMenus,
} from "@/features/store-owner/server-api";

export default async function StorePage() {
  const cookieStore = await cookies();
  const token = cookieStore.get("access_token");

  if (!token?.value) {
    redirect("/login");
  }

  try {
    const [store, menus] = await Promise.all([getOwnStore(), getStoreMenus()]);

    return (
      <main className="page-shell">
        <StoreDashboardClient
          initialStore={store}
          initialMenus={menus.menu_items}
        />
      </main>
    );
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      redirect("/login");
    }

    return (
      <main className="page-shell">
        <div className="error-state">
          店舗オーナー向けの店舗情報を取得できませんでした。
        </div>
      </main>
    );
  }
}

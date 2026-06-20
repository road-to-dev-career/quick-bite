import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { StoreList } from "@/components/store/store-list";
import { getStores } from "@/features/store/server-api";
import type { StoreListItem } from "@/features/store/types";
import { ApiError } from "@/lib/fetcher";

export default async function StoresPage() {
  const cookieStore = await cookies();
  const token = cookieStore.get("access_token");

  if (!token?.value) {
    redirect("/login");
  }

  let stores: StoreListItem[] = [];
  let errorMessage = "";

  try {
    const response = await getStores();
    stores = response.stores;
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      redirect("/login");
    }
    errorMessage =
      error instanceof ApiError
        ? error.message
        : "店舗一覧の取得に失敗しました";
  }

  return (
    <main className="page-shell">
      <div className="page-header">
        <span className="page-kicker">Discover</span>
        <h1 className="page-title">近くで頼める人気のお店</h1>
        <p className="page-subtitle">
          すぐ届く定番メニューからしっかり食べたい夜ごはんまで。配達料や最低注文金額を見ながら選べます。
        </p>
      </div>

      {errorMessage ? (
        <div className="error-state">{errorMessage}</div>
      ) : stores.length === 0 ? (
        <div className="empty-state">表示できる店舗がありません。</div>
      ) : (
        <StoreList stores={stores} />
      )}
    </main>
  );
}

import Link from "next/link";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { StoreDetail } from "@/components/store/store-detail";
import { getStore } from "@/features/store/server-api";
import { ApiError } from "@/lib/fetcher";

type StoreDetailPageProps = {
  params: Promise<{
    storeId: string;
  }>;
};

export default async function StoreDetailPage({
  params,
}: StoreDetailPageProps) {
  const cookieStore = await cookies();
  const token = cookieStore.get("access_token");

  if (!token?.value) {
    redirect("/login");
  }

  const { storeId } = await params;

  try {
    const response = await getStore(storeId);

    return (
      <main className="page-shell">
        <div style={{ marginBottom: "20px" }}>
          <Link
            href="/stores"
            style={{ color: "var(--primary)", fontSize: "14px", fontWeight: 600 }}
          >
            店舗一覧へ戻る
          </Link>
        </div>
        <StoreDetail store={response.store} />
      </main>
    );
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      redirect("/login");
    }

    const errorMessage =
      error instanceof ApiError ? error.message : "店舗詳細の取得に失敗しました";

    return (
      <main className="page-shell">
        <div style={{ marginBottom: "20px" }}>
          <Link
            href="/stores"
            style={{ color: "var(--primary)", fontSize: "14px", fontWeight: 600 }}
          >
            店舗一覧へ戻る
          </Link>
        </div>
        <div className="error-state">
          {errorMessage}
        </div>
      </main>
    );
  }
}

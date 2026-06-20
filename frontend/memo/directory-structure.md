# QuickBite Frontend ディレクトリ構成メモ

## 目的

QuickBite のフロントエンドは `Next.js + App Router` で構築する。

このメモは、`frontend` 配下をどう分けるかと、その理由を記録するためのもの。

最初から複雑にしすぎず、あとで画面や機能が増えても崩れにくい構成を選ぶ。

## 方針

- `app` はルーティングと画面の入口に限定する
- UI部品は `components` に寄せる
- 業務機能ごとのAPI呼び出しや型は `features` に寄せる
- 共通処理は `lib` に置く
- 最初は `fetch` ベースで進める
- キャッシュや `SWR` は後半フェーズで必要な画面にだけ導入する

## 採用する構成

```text
frontend/
  src/
    app/
      login/
        page.tsx
      stores/
        page.tsx
        [storeId]/
          page.tsx
      cart/
        page.tsx
      orders/
        page.tsx
        [orderId]/
          page.tsx
      layout.tsx
      page.tsx
    components/
      ui/
      layout/
      auth/
      store/
      cart/
      order/
    features/
      auth/
        api.ts
        types.ts
      store/
        api.ts
        types.ts
      cart/
        api.ts
        types.ts
      order/
        api.ts
        types.ts
      courier/
        api.ts
        types.ts
    lib/
      fetcher.ts
      cookies.ts
      utils.ts
    types/
  public/
  Dockerfile
  package.json
  next.config.ts
  tsconfig.json
```

## 各ディレクトリの役割

### `src/app`

App Router の画面とレイアウトを置く。

- URLに対応する `page.tsx`
- 共通レイアウトの `layout.tsx`
- 画面単位の最小限の組み立て

ここに業務ロジックやAPI呼び出しを増やしすぎない。

### `src/components`

再利用するUI部品を置く。

例:

- ボタン
- ヘッダー
- 店舗カード
- カート商品行
- 注文ステータス表示

`ui` は汎用部品、`store` や `cart` などは機能寄りの表示部品として分ける。

### `src/features`

業務機能ごとのまとまりを置く。

例:

- `auth`: ログイン、現在ユーザー取得
- `store`: 店舗一覧、店舗詳細
- `cart`: カート取得、追加、更新、削除
- `order`: 注文作成、注文一覧、注文詳細
- `courier`: 配達可能注文、担当、配達完了

ここに置くもの:

- API呼び出し
- リクエスト/レスポンス型
- 将来的に必要なら hooks

`features` を使う理由は、画面が増えても機能単位でコードを追いやすいから。

### `src/lib`

複数機能から使う共通処理を置く。

例:

- `fetcher.ts`: APIリクエスト共通処理
- `cookies.ts`: cookie操作や認証まわりの補助
- `utils.ts`: 細かい共通関数

### `src/types`

全体共通で使う型を置く。

ただし、ある機能に閉じる型は `features/*/types.ts` に置く。

## 採用しない構成

### `app + components + lib` だけの最小構成

小さく始めるには楽だが、`store` や `cart` のAPI呼び出しや型が散らばりやすい。

QuickBite は画面数もAPI数も増えるので、最初から `features` を置いておく。

### フロントで DDD を強く出す構成

`domain`, `usecase`, `infra` のように厳密に分ける方法もある。

ただし今回は、

- フロント学習が主目的ではない
- まずは画面とAPI接続の理解を優先したい
- 講座としても説明コストが上がりすぎる

ので採用しない。

## 実装の入口

最初は以下の順で作る。

1. `app/login/page.tsx`
2. `features/auth/api.ts`
3. `lib/fetcher.ts`
4. 共通レイアウト

その次に、注文ユーザー向け画面へ進む。

1. 店舗一覧
2. 店舗詳細
3. カート
4. 注文確認
5. 注文履歴

## 後で追加するもの

- `hooks/` を切り出すかどうか
- `SWR` 導入
- Server Actions の適用範囲
- ロール別レイアウト分離
- フォームバリデーションライブラリ導入

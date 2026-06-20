# QuickBite Frontend Error Handling Policy

## 目的

QuickBite のフロントエンドでは、server page と client action で役割を分けつつ、エラー形式は共通化する。

## 基本方針

### 共通 fetch 層

`src/lib/fetcher.ts` を共通入口にする。

ここでは以下だけを担当する。

- レスポンスボディの読み取り
- `status`, `code`, `message` の正規化
- `ApiError` への変換
- `fetchJson` / `fetchNoContent` の提供

ここで redirect や toast などの UI 振る舞いは決めない。

### Server page

`page.tsx` では、初回表示に必要なデータ取得と認証制御を担当する。

- `401`: `/login` に redirect
- `404`: empty state / not found / 一覧へ戻す
- `500`: error state

server page は「そのページを表示してよいか」を判定する責務を持つ。

### Client action

`"use client"` の component では、画面操作後の失敗を画面内で伝える。

- `401`: `セッションの有効期限が切れました。もう一度ログインしてください。` を flash / inline error で表示
- `403`: 権限不足のメッセージ
- 業務エラーコード: 文脈に応じた文言へ変換

client では原則として即 redirect せず、まず画面内で失敗を伝える。

## ディレクトリ方針

- `features/*/server-api.ts`
  - server page から使う
  - backend API に直接アクセスする
  - `next/headers` の `cookies()` を使う

- `features/*/api.ts`
  - client component から使う
  - `/api/...` 経由で呼ぶ
  - 返ってきた `ApiError` を client 側の表示へつなぐ

## 実装ルール

- `Request failed: 401` のような生メッセージは UI にそのまま出さない
- backend の `code` は UI 側で意味のある文言へ変換してよい
- API 呼び出しは可能な限り `fetchJson` / `fetchNoContent` に寄せる

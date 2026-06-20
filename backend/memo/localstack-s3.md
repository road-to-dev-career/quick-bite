# LocalStack S3 メモ

## 目的

ローカル開発でも、本番の S3 に近い形で画像保存を試せるようにする。

QuickBite では `LocalStack + S3 互換 API` を使って、Go から画像をアップロードできるようにした。

## 起動

`quick_bite` 直下で以下を実行する。

```bash
docker compose up --build
```

起動後:

- API: `http://localhost:8080`
- Frontend: `http://localhost:3000`
- LocalStack: `http://localhost:4566`

## バケット

- bucket 名: `quickbite-assets`

`localstack-init` サービスで、起動時にバケット作成を試みる。

## 環境変数

backend `.env`:

```env
AWS_ACCESS_KEY_ID=test
AWS_SECRET_ACCESS_KEY=test
AWS_REGION=ap-northeast-1
S3_BUCKET=quickbite-assets
S3_ENDPOINT=http://localstack:4566
S3_PUBLIC_BASE_URL=http://localhost:4566
S3_USE_PATH_STYLE=true
```

## アップロードAPI

- Method: `POST`
- Path: `/uploads/images`
- Auth: JWT 必須
- Form field: `file`

例:

```bash
curl -X POST http://localhost:8080/uploads/images \
  -b "access_token=YOUR_TOKEN" \
  -F "file=@./sample.jpg"
```

成功時レスポンス:

```json
{
  "key": "uploads/xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx.jpg",
  "image_url": "http://localhost:4566/quickbite-assets/uploads/xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx.jpg"
}
```

## 今後の使い道

- 店舗画像アップロード
- メニュー画像アップロード
- アップロード後に `stores.image_url` / `menu_items.image_url` に保存

## 今回の割り切り

- まだ管理画面からの画像アップロードUIは作っていない
- まずは backend から S3 互換ストレージに保存できるところまで

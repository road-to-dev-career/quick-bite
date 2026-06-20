
### client vs server

- ポイント
  - 最初から必要なデータはserver sideで取得
  - 画面の動きでリクエストするのは client
  - serverとclinentではリクエストと取得の仕方が違う
  - useStateをserverは使えないので、レスポンスを受け取ってからの処理は分ける必要がある

- server
  - page.tsはserverページになりがち
  - ※server側で動く
    - できる
      - cookies
      - headers
      - redirectなどができる
    - できない
      - useStateとか

- client
  - cientで動く
  - できること
    - useState
  - できないこと
    -

- データ取得の違い

Server
```ts
const data = await getOrders();
```

Client
```ts
const handleClick = async () => {
  await fetch("/api/orders");
};
```
Server は「描画前の取得」
Client は「操作後の取得」

### エラー設計

- fetchでリクエストする
- appErrorのデータを作成する
  - code
  - status
- リダイレクトなどはどどの層でやるのか？
- codeは業務ロジックなのでpageとかの層で表示する
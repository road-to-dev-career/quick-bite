### やること

- 基盤
  - サーバー起動する
  - dbの接続


### メモ

### 業務レベル⭐️

- 業務ルールをコードに反映できていること
  - menuItem.isavailable のチェックなど
- dbの制約などから業務ルールが反映できていること
  - uniq制約

```
	CartID       uuid.UUID `gorm:"column:cart_id;type:char(36);not null;uniqueIndex:idx_cart_menu_item"`
	MenuItemID   uuid.UUID `gorm:"column:menu_item_id;type:char(36);not null;uniqueIndex:idx_cart_menu_item"`
```

- 同時更新対策
  - transction
  - ロック
- エラーの詳細

### 業務要件を満たすレビューが必要

- 業務要件の洗い出しからAIにさせても良い

### 実装メモ

- レスポンス
  - これはdomainの構造たいを使うのではなくて responseなどを作成 dto
- params
  - request 構造体をに param "id" とbind でok


#### uuid

- packageを使う
- 自動生成は beforecreateか UUIDをデフォルトタグ

```
package store

import (
	"github.com/google/uuid"
)

type Store struct {
	ID uuid.UUID `gorm:"column:id;primaryKey;type:CHAR(36);default:(UUID())"`
}

```


### seed

- seed コマンド コードを作成
- cmd ディレクトリで　seedを作成して実行する

### ハッシュ化

- sdk で

### テストコード

https://github.com/stretchr/testify#mock-package
github.com/stretchr/testify/mock

create order usecaseで依存してたのでmock化が難しかったので 注入してあげるべきだった

```
type MenuItemRepository interface {
	Get(id uuid.UUID) (*menuitem.MenuItem, error)
}

type CartRepository interface {
	GetByUserID(userID uuid.UUID) (*cart.Cart, error)
	Delete(cart.Cart) error
}
usecase 側はこう持つ。

type CreateOrderUsecase struct {
	cartRepo      CartRepository
	cartItemRepo  CartItemRepository
	menuItemRepo  MenuItemRepository
	storeRepo     StoreRepository
	orderRepo     OrderRepository
	orderItemRepo OrderItemRepository
	txManager     TxManager
}
```


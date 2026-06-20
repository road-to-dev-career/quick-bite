### gormのタグ

- タグ付けにも意味がある
  - not nullはバグりにくい
  - indexは貼るべきか？
    - 外部キーはもちろん貼るけど、他でも貼るのか？
  - データ型


### 複合index

⭐️ここから実装が見える
カートにはメニューは1レコードしか入らないのが

- これをやっていたので処理では、既存のレコードチェックの必要があった

```
	CartID       uuid.UUID `gorm:"column:cart_id;type:char(36);not null;uniqueIndex:idx_cart_menu_item"`
	MenuItemID   uuid.UUID `gorm:"column:menu_item_id;type:char(36);not null;uniqueIndex:idx_cart_menu_item"`

```
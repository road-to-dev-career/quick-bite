### path パラメーター

- paramの構造体と bindで

```
type GetRequest struct {
	ID uuid.UUID `param:"id";`
}
```
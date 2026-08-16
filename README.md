# circbuf

定长环形缓冲：写入字符串，满了覆盖最老的一条，读出从旧到新的副本。

```go
b, _ := circbuf.New(3)
b.Push("a")
b.Push("b")
snap := b.Snapshot()
```

演示：`go run ./cmd/circbuf a b c d`。

# Bug Reproduction

## Bug 是什么

标签去重没有按大小写归一化，且 repository 的标签筛选仍是大小写敏感匹配。因此 `Go` 和 `go` 会被当成两个标签，`GO`/`GIN` 等查询筛不到数据。

## 如何触发

1. 创建文章，tags 传 `[" Go ", "go", "gin"]`。
2. 查看创建结果，tags 会包含重复项。
3. 用 `?tag=GO` 或 `?tag=GIN` 查询列表。

也可以直接运行：

```sh
go test ./internal/service -run TestTagNormalizationAndCaseInsensitiveFilter -count=20
```

## 错误信息

测试报 `unexpected normalized tags: []string{"Go", "go", "gin"}`；继续执行后 tag 查询 total 不等于 1。

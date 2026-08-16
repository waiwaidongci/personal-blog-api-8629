# Bug Reproduction

## Bug 是什么

文章不存在时，repository 返回的错误没有保持同一个 sentinel；service 和 handler 用 `==` 而不是 `errors.Is` 判断错误，导致“文章不存在”没有被转换成公开的 not found，而是冒泡成 500。

## 如何触发

1. 删除一个文章。
2. 再次 GET `/api/v1/articles/:id`。

也可以直接运行：

```sh
go test ./internal/service ./internal/handler -count=20
```

## 错误信息

service 测试出现 `expected ErrArticleNotFound after delete, got scan article: not found`；handler 测试出现 `expected 404 for deleted article, got 500 body={"error":"internal server error"}`。

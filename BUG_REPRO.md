# Bug Reproduction

## Bug 是什么

repository 扫描不到文章时返回了 nil 文章和 nil error，service 没有做 nil 保护；查询已删除文章会返回 200/null，状态流转时会空指针 panic。

## 如何触发

1. 删除一个文章。
2. 再次 GET `/api/v1/articles/:id`，得到 200 和 `null`。
3. 对不存在的 ID 调用 publish/unpublish，会触发 panic。

也可以直接运行：

```sh
go test ./internal/service ./internal/handler -count=20
```

## 错误信息

handler 测试报 `expected 404 for deleted article, got 200 body=null`；service 测试出现 `nil pointer dereference` panic。

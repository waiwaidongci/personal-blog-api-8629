# Bug Reproduction

## Bug 是什么

列表查询在迭代 `sql.Rows` 之前就把 rows 关闭了，导致 `Next()` 拿不到任何行；最终接口返回空 items，但 count 仍然正确。

## 如何触发

1. 创建若干文章。
2. 请求 `/api/v1/articles`。
3. 响应中 `total` 大于 0，但 `items` 是空数组。

也可以直接运行：

```sh
go test ./internal/repository -run TestArticleRepositoryCRUDAndFilters -count=20
```

## 错误信息

测试报 `unexpected tag filter result: total=1 items=[]model.Article{}`。

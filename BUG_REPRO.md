# Bug Reproduction

## Bug 是什么

repository 的列表查询没有把调用方传入的 context 继续传给数据库，导致已取消的请求仍然执行成功；service 也没有在入口检查 context 是否已经取消。

## 如何触发

1. 创建一个已经 cancel 的 context。
2. 调用 `ArticleService.List`。
3. 返回结果是成功和空列表，而不是 `context.Canceled`。

也可以直接运行：

```sh
go test ./internal/service -run TestListHonorsCanceledContext -count=20
```

## 错误信息

测试报 `expected context.Canceled, got <nil>`。

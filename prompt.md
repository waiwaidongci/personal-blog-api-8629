# 项目：个人博客文章API

从0做一个Go个人博客文章API，用Gin和SQLite实现。支持文章的新增、修改、删除、发布和下线，文章包含标题、摘要、正文、标签和状态，支持按标签筛选、分页查看文章列表、按标题关键词搜索。代码按Go企业项目结构组织：cmd/server/main.go、internal/config、internal/model、internal/repository、internal/service、internal/handler、internal/router、internal/middleware、migrations。发布状态机写在service层，文章列表返回总数、当前页和页大小，创建和更新时间自动维护。

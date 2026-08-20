# Bug

复用请求对象未清理且被延迟审计持有，造成备注和身份跨请求污染。

# 触发

甲请求排队审计后归还对象，乙请求立即复用，再完成甲的审计。

# 错误信息

`reused request note="needs-extra-time", delayed audit identity=bob/school-b`

# Bug

批量导出延迟释放资源，部分写入未回滚，事务收尾吞掉坏项错误且审计提前成功。

# 触发

顺序导出两张正常试卷和第三张坏试卷，观察整批返回与持久化状态。

# 错误信息

`err=<nil> records=2 audit=success open_resources=0`

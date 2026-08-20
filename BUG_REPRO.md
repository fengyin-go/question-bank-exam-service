# Bug

事件首次发布失败会重跑成绩事务，失败事件提前登记，审计状态不收敛。

# 触发

让首次事件发布返回临时失败，自动重试成功后再次提交同一考试。

# 错误信息

`tx_attempts=3 writes=3 events=3 audit=[success failed success success]`

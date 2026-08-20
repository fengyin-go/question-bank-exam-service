# Bug

答卷错误类型被丢失，失败事务仍写入，业务拒绝和临时错误都被统一重试。

# 触发

先提交一个已关闭考试，再提交一个首次临时失败、第二次成功的考试。

# 错误信息

`rejected_calls=2 rejected_gateway=2 rejected_err=<nil> temporary_calls=2 writes=4 temporary_err=<nil>`

# Bug

空监考配置产生 nil map，配置引用跨读取共享，关闭校验返回 typed-nil 并静默放行。

# 触发

保存空配置，修改一次读取结果后再次读取，再关闭校验并提交考生。

# 错误信息

`panicked=true settings_err=记录不存在 isolated=false validation_err=<nil>`

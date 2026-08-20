# Bug

判分上下文在多层被切断并跨请求缓存，取消后继续重试，后续请求继承旧取消状态。

# 触发

等待首次下游调用开始后取消请求，再用健康上下文探测同一考试。

# 错误信息

`early=false dispatch_err=grading upstream busy calls=3 next_err=context canceled`

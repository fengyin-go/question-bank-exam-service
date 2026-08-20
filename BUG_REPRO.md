# Bug

试卷包构建 panic 被恢复后，半初始化对象仍进入缓存，第二次读取再次 panic。

# 触发

用一条正常题和一条空题构建试卷包，收到普通错误后读取同一 paper ID。

# 错误信息

`partial=&{PaperID:paper-a Questions:[q1] Metadata:map[] Ready:false} read_err=<nil> second_read_panicked=true`

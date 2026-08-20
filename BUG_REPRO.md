# Bug

导入协调器提前完成等待，生产者阻塞在错误通道，结果计数出现竞态且后台任务残留。

# 触发

导入一条有效题目后让第二条进入错误分支，并在 worker 登记前执行等待。

# 错误信息

`imported=0 err=<nil> active_workers=1`，同时 race detector 报告 `ImportQuestionBatch.func1` 与 `ImportQuestionBatch` 并发读写。

# 题库考试系统 (exam-system)

纯 Go 标准库（`net/http`）实现的题库考试后端服务，零第三方依赖，开箱即跑。覆盖「题库 → 题目 → 组卷 → 考试 → 判分 → 成绩报表」完整闭环。

## 运行

```bash
go run ./cmd/server
# 自定义端口 / 及格线
PORT=9090 PASS_SCORE=60 go run ./cmd/server
```

环境变量：

| 变量 | 说明 | 默认 |
|------|------|------|
| `PORT` / `ADDR` | 监听地址 | `:8080` |
| `MAX_PAGE_SIZE` | 分页最大条数 | `100` |
| `PASS_SCORE` | 及格分数线（按百分制换算） | `60` |
| `LOG_LEVEL` | 日志级别（debug/info/warn/error） | `info` |

## 架构分层

```
cmd/server            入口：配置加载、依赖装配、优雅关闭
internal/app          依赖装配 store -> service -> handler
internal/config       环境变量配置
internal/model        领域模型 + Validate() + Filter + 状态机
internal/store        Store 接口 + 内存实现（锁安全）
internal/service      业务逻辑：组卷 / 判分 / 报表 / 跨实体校验
internal/handler      HTTP 路由（Go 1.22 方法路由）与 DTO
pkg/httpx             统一响应、分页、JSON 解析
pkg/idgen             Hex ID / base62 短码
pkg/logger            分级日志
```

## 核心业务

- **用户**：注册（SHA-256 密码摘要）、登录、改密、角色（admin/user）与状态管理。
- **题库**：CRUD + 分类/状态/关键字筛选，题库详情含题目构成统计（题型/难度分布）。
- **题目**：CRUD + 按题库/题型/难度/状态/关键字富查询；单选/多选/判断/填空四类题型校验；批量导入（逐题独立成败）；题目正确率报表。
- **组卷**：从题库随机抽题生成试卷（`math/rand` 洗牌）；支持按题型/难度选单抽题；试卷状态机 `draft → published → archived`；试卷快照（题目分值固化，历史考试不受题目修改影响）；试卷题目明细（可含标准答案）。
- **考试**：状态机 `not_started → in_progress → submitted → graded`；作答题目必须属于本试卷；判分时客观题自动判分并生成成绩记录与单题答题记录。
- **成绩/报表**：成绩分布（平均分/最高/最低/及格率/TOP N/十分位区间桶）、用户维度汇总、试卷维度汇总、全局统计、排行榜、题目正确率。
- **跨实体校验**：题目必须属于存在的题库；试卷必须属于存在的题库；考试必须关联存在的试卷与用户；组卷/快照处理题目不足边界。

## API 一览

统一响应：`{"code":0,"message":"ok","data":...}`；错误映射：校验失败 400、不存在 404、冲突 409、其他 500。

### 用户与认证

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/users` | 注册用户 |
| POST | `/api/auth/login` | 登录 |
| POST | `/api/users/{id}/change-password` | 修改密码 |
| GET | `/api/users` | 用户列表（role/status/keyword，分页） |
| GET / PUT / DELETE | `/api/users/{id}` | 用户详情 / 更新 / 删除 |

### 题库

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/banks` | 创建题库 |
| GET | `/api/banks` | 题库列表（category/status/keyword，分页） |
| GET | `/api/banks/{id}` | 题库详情 |
| GET | `/api/banks/{id}/detail` | 题库详情 + 题目统计（题型/难度分布） |
| PUT / DELETE | `/api/banks/{id}` | 更新 / 删除题库 |

### 题目

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/questions` | 创建题目 |
| POST | `/api/questions/import` | 批量导入题目（逐题独立成败） |
| GET | `/api/questions` | 题目列表（bank_id/type/difficulty/status/keyword，分页） |
| GET | `/api/questions/{id}` | 题目详情 |
| PUT / DELETE | `/api/questions/{id}` | 更新 / 删除题目 |
| GET | `/api/question-types` | 支持题型列表 |
| GET | `/api/questions/stats` | 某试卷题目正确率报表（`?paper_id=`，薄弱题在前） |

### 试卷

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/papers` | 手动组卷（指定题目列表） |
| POST | `/api/papers/generate` | 随机组卷（`bank_id/count/duration/difficulty`） |
| POST | `/api/papers/generate-by-selections` | 按题型/难度选单随机组卷 |
| GET | `/api/papers` | 试卷列表（bank_id/status/keyword，分页） |
| GET | `/api/papers/{id}` | 试卷详情 |
| GET | `/api/papers/{id}/detail` | 试卷题目明细（不含答案） |
| GET | `/api/papers/{id}/detail-with-answer` | 试卷题目明细（含标准答案） |
| PUT / DELETE | `/api/papers/{id}` | 更新 / 删除试卷 |
| POST | `/api/papers/{id}/publish` | 发布试卷（draft→published） |
| POST | `/api/papers/{id}/archive` | 归档试卷（published→archived） |
| POST | `/api/papers/{id}/snapshot` | 生成试卷快照（幂等） |

### 考试

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/exams` | 创建考试（跨实体校验试卷/用户） |
| GET | `/api/exams` | 考试列表（paper_id/user_id/status，分页，含试卷名与成绩） |
| GET | `/api/exams/{id}` | 考试视图（含试卷名/得分/及格信息） |
| POST | `/api/exams/{id}/start` | 开始考试（not_started→in_progress） |
| POST | `/api/exams/{id}/submit` | 提交答卷（in_progress→submitted，作答题目须属于试卷） |
| POST | `/api/exams/{id}/grade` | 自动判分（submitted→graded，生成成绩与答题记录） |
| DELETE | `/api/exams/{id}` | 删除考试 |

### 成绩

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/scores` | 成绩列表（user_id/paper_id/passed，分页） |
| GET | `/api/scores/{id}` | 成绩详情 |
| GET | `/api/exams/{id}/score` | 按考试查成绩 |
| GET | `/api/scores/ranking` | 成绩排行榜（`?paper_id=&limit=`） |
| GET | `/api/exam-answers/{examID}` | 逐题答题记录与判定结果 |

### 报表

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/reports/scores` | 某试卷成绩分布（平均/最高/最低/及格率/TOP N/区间桶） |
| GET | `/api/reports/users` | 用户维度成绩汇总（按平均分降序） |
| GET | `/api/reports/papers` | 试卷维度成绩汇总 |
| GET | `/api/reports/users/{id}/average` | 用户平均得分 |
| GET | `/api/stats/global` | 全局统计（各实体数量） |

## 测试

```bash
go test ./...
```

覆盖 `internal/store`（各实体 CRUD、唯一性、冲突、富查询）与 `internal/service`（状态机、组卷边界、判分、报表、跨实体校验），以及 `internal/handler`（HTTP 层全链路）与 `internal/model`（校验/过滤器/状态机）。

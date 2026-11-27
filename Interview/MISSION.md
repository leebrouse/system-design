# Mission: 用可解释的系统模型通过 MySQL 与 Redis 后端面试

## Why
我要准备后端或系统设计面试，能够在白板上解释 MySQL 索引、MVCC、锁与 Redis 缓存设计，并从“现象”追到“机制、边界和线上后果”，而不是只背结论。

## Success looks like
- 能针对一条 SQL 判断索引是否可用，并用 `EXPLAIN` 证明判断
- 能画出 InnoDB 行版本链与 Read View，解释同一行在两个事务中为何可见性不同
- 能说明记录锁、间隙锁、Next-Key Lock 分别在什么查询模式下出现
- 能从访问模式选择 Redis 数据类型，并说明常用命令复杂度与可靠性边界
- 能设计 Redis cache-aside，并解释不一致窗口、缓存击穿、穿透、雪崩和 Redis 故障时的降级
- 能在 90 秒内用“结论、机制、例子、取舍”四段式回答一个追问

## Constraints
- 使用中文教学
- 面向面试表达，所有关键概念都配 SQL、时间线或图示
- 优先引用 MySQL 与 Redis 官方文档
- 课程和图示可离线打开、适合打印

## Out of scope
- InnoDB 或 Redis 源码级实现
- 所有 SQL 优化器和 Redis 命令的穷举
- 特定云厂商托管数据库的逐项操作手册
- 与当前面试目标无关的运维认证内容

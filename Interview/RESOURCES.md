# MySQL 与 Redis 面试 Resources

## Knowledge

- [MySQL 8.4: Clustered and Secondary Indexes](https://dev.mysql.com/doc/refman/8.4/en/innodb-index-types.html)
  官方文档。用于：聚簇索引、二级索引为何存储主键，以及回表路径。
- [MySQL 8.4: Multiple-Column Indexes](https://dev.mysql.com/doc/refman/8.4/en/multiple-column-indexes.html)
  官方文档。用于：联合索引、最左前缀和范围查询的索引使用边界。
- [MySQL 8.4: EXPLAIN Output Format](https://dev.mysql.com/doc/refman/8.4/en/explain-output.html)
  官方文档。用于：读懂 `type`、`key`、`rows`、`filtered` 与 `Extra`，用证据判断执行计划。
- [MySQL 8.4: InnoDB Multi-Versioning](https://dev.mysql.com/doc/refman/8.4/en/innodb-multi-versioning.html)
  官方文档。用于：行内隐藏字段、undo log、旧版本重建和 purge。
- [MySQL 8.4: Consistent Nonlocking Reads](https://dev.mysql.com/doc/refman/8.4/en/innodb-consistent-read.html)
  官方文档。用于：快照读、Read View 建立时机、RR 与 RC 的可见性差异。
- [MySQL 8.4: Transaction Isolation Levels](https://dev.mysql.com/doc/refman/8.4/en/innodb-transaction-isolation-levels.html)
  官方文档。用于：四种隔离级别、RR 默认值、锁定读与幻读。
- [MySQL 8.4: InnoDB Locking](https://dev.mysql.com/doc/refman/8.4/en/innodb-locking.html)
  官方文档。用于：共享锁、排他锁、意向锁、记录锁、间隙锁和 Next-Key Lock。
- [MySQL 8.4: Deadlocks in InnoDB](https://dev.mysql.com/doc/refman/8.4/en/innodb-deadlocks.html)
  官方文档。用于：死锁条件、检测、回滚牺牲者与重试设计。
- [Redis: Cache-aside](https://redis.io/docs/latest/develop/use-cases/cache-aside/)
  官方文档。用于：按需加载、写数据库后失效缓存、TTL 边界和缓存击穿。
- [Redis: Data types](https://redis.io/docs/latest/develop/data-types/)
  官方文档总览。用于：String、Hash、List、Set、Sorted Set、Stream、Bitmap、HLL、Geo 与扩展类型。
- [Redis: Compare data types](https://redis.io/docs/latest/develop/data-types/compare-data-types/)
  官方选择指南。用于：按文档、集合和序列等访问模式选择类型，并比较功能、内存和处理成本。
- [Redis: Streams](https://redis.io/docs/latest/develop/data-types/streams/)
  官方文档。用于：追加日志、消费者组、ACK、Pending Entries 和消息重投边界。
- [Redis: HyperLogLog](https://redis.io/docs/latest/develop/data-types/probabilistic/hyperloglogs/)
  官方文档。用于：近似基数、标准误差、固定空间和不可取回成员的限制。
- [Redis: Pipelining](https://redis.io/docs/latest/develop/using-commands/pipelining/)
  官方文档。用于：RTT、批量发送、回复排队，以及 Pipeline 与事务的区别。
- [Redis: Key eviction](https://redis.io/docs/latest/develop/reference/eviction/)
  官方文档。用于：`maxmemory`、淘汰策略、近似 LRU/LFU 与命中率指标。
- [Redis: Persistence](https://redis.io/docs/latest/operate/oss_and_stack/management/persistence/)
  官方文档。用于：RDB、AOF、`fsync` 策略与持久性取舍。
- [Redis: Cluster specification](https://redis.io/docs/latest/operate/oss_and_stack/reference/cluster-spec/)
  官方文档。用于：16384 个哈希槽、重分片、异步复制和故障切换窗口。
- [Redis: Distributed locks](https://redis.io/docs/latest/develop/clients/patterns/distributed-locks/)
  官方文档。用于：`SET NX PX`、安全解锁、Redlock、异步复制与 fencing token。
- [Book: _Designing Data-Intensive Applications_](https://dataintensive.net/)
  Martin Kleppmann 的系统设计教材。用于：一致性、复制、分布式锁和故障模型的深入理解。

## Wisdom (Communities)

- [DBA Stack Exchange](https://dba.stackexchange.com/)
  高审核门槛的数据库问答社区。用于：核对执行计划、锁等待和隔离级别的真实案例。
- [Redis Community Forum](https://forum.redis.io/)
  官方社区。用于：Redis 配置、集群、持久化和客户端行为问题。
- [MySQL Community](https://dev.mysql.com/community/)
  MySQL 官方社区入口。用于：寻找版本差异、错误日志解释和真实部署经验。

## Gaps

- “缓存穿透、击穿、雪崩”是中文工程圈常见术语，Redis 官方文档未必逐词收录。本课程会把它们作为工程模式解释，并明确引用 cache-aside、TTL 与淘汰机制作为依据。
- 尚未加入特定公司的内部面试评分表。当前训练重点是机制、证据与取舍表达。

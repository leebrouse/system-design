# 短链接系统设计 Resources

## Knowledge

- [System Design Primer](https://github.com/donnemartin/system-design-primer)
  系统设计面试与练习的公开知识库。用于：理解 URL 短链练习中常见的哈希、数据库、缓存、分片和容量估算问题。
- [RFC 9110: HTTP Semantics](https://www.rfc-editor.org/rfc/rfc9110.html)
  HTTP 语义标准。用于：核对 301、302、307、308 与 `Location` 头的语义，尤其是可修改短链不应被永久缓存的问题。
- [RFC 9111: HTTP Caching](https://www.rfc-editor.org/rfc/rfc9111.html)
  HTTP 缓存标准。用于：理解浏览器、CDN 和共享缓存何时会复用重定向响应。
- [Redis cache-aside 文档](https://redis.io/docs/latest/develop/use-cases/cache-aside/)
  Redis 官方缓存模式说明。用于：设计 `code -> long_url` 的读缓存、TTL 和缓存失效路径。
- [PostgreSQL 唯一约束文档](https://www.postgresql.org/docs/current/ddl-constraints.html)
  PostgreSQL 官方约束文档。用于：说明短码唯一性的最终权威为什么应落在数据库约束上。
- [Redis Cluster 规范](https://redis.io/docs/latest/operate/oss_and_stack/reference/cluster-spec/)
  Redis 官方集群规范。用于：理解缓存层如何按 key 分片，以及多 key 操作的边界。
- [Apache Kafka 文档](https://kafka.apache.org/documentation/#introduction)
  Apache Kafka 官方文档。用于：理解点击事件如何通过异步事件流与分析写入解耦。
- [OWASP Unvalidated Redirects and Forwards Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Unvalidated_Redirects_and_Forwards_Cheat_Sheet.html)
  OWASP 官方安全指南。用于：设计目标 URL 校验、开放重定向防护和滥用治理。

## Wisdom (Communities)

- [Software Engineering Stack Exchange](https://softwareengineering.stackexchange.com/)
  高审核门槛的工程问答社区。用于：检验架构取舍、缓存一致性和规模估算中的论证是否站得住。
- [r/SystemDesign](https://www.reddit.com/r/SystemDesign/)
  用于：讨论容量估算、组件选择和面试表达。优先寻找能说明假设与取舍的答案。

## Gaps

- 尚未找到公开且持续维护的、由短链接产品团队发布的完整生产架构白皮书。
- 不同地区的短链合规、反垃圾与隐私要求差异较大，当前材料只覆盖通用安全原则。


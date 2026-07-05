# yijie-knowledge

RAG 知识库、规则库、政策库和检索服务。

## 仓库职责

- 平台规则源管理；
- 法律政策源管理；
- 文档抓取、解析、清洗；
- chunking、embedding、索引；
- 检索、rerank、citation；
- 版本管理、freshness 检查和 RAG eval。

## 技术栈

- Go；
- PostgreSQL + pgvector，占位未接入。

## 本地开发

```bash
make dev
curl http://localhost:18082/healthz
```

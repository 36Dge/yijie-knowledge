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

## Feature Delivery v2

新需求唯一入口是 [`docs/dev/codex-feature-delivery/`](docs/dev/codex-feature-delivery/README.md)。先从本仓 Git worktree 创建 `schema_version: 2` Package，owner 使用 `36Dge`；修改业务实现前完成 G0/G1/G2 和适用 G2C，逐 Slice 完成 G3，整体完成 G4。历史 v1 状态不能继承。普通 `go` CI 与 `feature-delivery/trusted-coverage-status` 都是远端准入条件。

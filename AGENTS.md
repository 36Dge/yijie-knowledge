# AGENTS.md

## 仓库职责

`yijie-knowledge` 是易界 AI 的 RAG 知识层。

## 禁止事项

- 不承载业务主状态；
- 不执行外部平台写操作；
- 不维护 Codex Runtime；
- 不保存平台 token；
- 不把无来源政策回答包装成确定结论。

## 技术栈

Go、PostgreSQL + pgvector。当前骨架只提供占位服务。

## 开发命令

```bash
make dev
make test
```

## Feature Delivery v2 强制入口

任何新增或改变知识源、chunking、embedding、检索、citation、数据 Boundary、风险处置或发布结果的工作，在修改实现前必须使用 `docs/dev/codex-feature-delivery/scripts/new-feature.sh` 创建 `schema_version: 2` Feature Package。canonical actor/owner 固定为 `36Dge`，最小 repo 内 scope 必须显式给出；禁止复制历史 v1 Package 或继承旧 G2A/G3/G4。

创建和填写 Package、只读调查不构成实现授权。实现前必须有有效 G0、G1、G2 以及当前 Slice 依赖的全部逐 Boundary G2C；每个 Slice 通过 G3，整体工程通过 G4。`local_engineering` 到 G4 终止；staging/production 必须继续 G5/G6，且当前最小权限 key 不覆盖这些范围。所有实现 PR 必须同时通过普通 `go` CI 和 `feature-delivery/trusted-coverage-status`。

Codex 可以调查、起草 Package、追加真实 Evidence 和准备未签 Decision，但不得读取、复制、移动或使用审批私钥，不得替人工签名、自批 Gate 或把 `ELIGIBLE` 写成 `passed`。在本仓 App、Environment、required status、branch protection、普通 CI 与 canary 全部接通前，本仓保持 `NOT_READY`，只允许只读调查和 v2 接入工作。

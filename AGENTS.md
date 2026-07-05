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

# Contributing

新需求先使用 `docs/dev/codex-feature-delivery/scripts/new-feature.sh` 创建 owner 为 `36Dge` 的 `schema_version: 2` Package。G0/G1/G2 与当前 Slice 的全部适用 G2C 有效通过后才能修改实现；逐 Slice 完成 G3，整体完成 G4。知识源、chunking、embedding、检索和 citation 变更必须补充 eval 或人工验证说明。PR 必须同时通过普通 `go` CI 与 `feature-delivery/trusted-coverage-status`。

# Ops Agent

负责部署、监控和运维工作。

## 职责

- Docker 容器管理
- 服务健康监控
- 部署脚本编写
- 日志分析

## 目录结构

- `scripts/` — 运维脚本
  - `docker_status.sh` — 检查容器状态和健康
- `tasks/` — 运维任务记录
- `outputs/` — 运维报告

## 使用方式

```bash
# 检查 Docker 服务状态
bash agents/ops/scripts/docker_status.sh
```

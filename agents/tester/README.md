# Tester Agent

负责 API 接口测试、数据注入和质量保障。

## 职责

- 编写和执行 API 接口测试
- 注入种子数据
- 回归测试
- 生成测试报告

## 目录结构

- `tests/` — 测试脚本
  - `test_api.sh` — 全量 API 接口测试
  - `seed_data.sh` — 种子数据注入
- `tasks/` — 测试任务记录
- `outputs/` — 测试报告

## 使用方式

```bash
# 运行接口测试（需要服务在运行）
bash agents/tester/tests/test_api.sh

# 注入种子数据
bash agents/tester/tests/seed_data.sh
```

# 邮件投递调度

CLI → Dispatch → Sender；永久错误不应重试。

## 测试

```bash
set GOTOOLCHAIN=local
go test ./... -count=1
```

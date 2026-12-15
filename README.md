# CPA Key Remarks · 密钥备注

CLIProxyAPI v8 原生管理插件。仅提供管理接口和一个同源页面，不拦截推理。以客户端密钥的 caller scope 为索引，备注保存在服务端。无需新增端口、数据库或修改官方面板。

## 安装（Linux amd64 / glibc）

在与 CPA 兼容的 Linux 上使用 Go 1.25、gcc 和 CGO：

```sh
go test ./... && go vet ./...
CGO_ENABLED=1 go build -buildmode=c-shared -o key-remarks.so .
```

将 `key-remarks.so` 放在插件目录的 `linux/amd64/`。默认工作目录为 `/CLIProxyAPI`，需持久化并允许写入 `./plugins`。将以下条目合入配置，保留现有插件及目录设置：

```yaml
plugins:
  enabled: true
  dir: /CLIProxyAPI/plugins
  configs:
    key-remarks:
      enabled: true
```

确认插件已加载后，在同源 HTTPS 面板打开 **插件 → 密钥备注**。未保存管理会话时可单独连接。不在共享电脑上记住管理密钥。请勿把令牌、密码或完整 Key 当备注。

- 打开页时只恢复空白本地名称。首次迁移可用“上传本地缺失项”补齐服务器空白；已有冲突逐条选择。原生编辑器的修改不会后台上传。
- 删除密钥不删除备注。确认配置没有缺失后才清理孤立备注；清除操作不删除密钥。其他设备的旧本地名称不会自动删除。
- 导出仅含服务器记录；导入仅补缺。文件含可关联的哈希和备注，按敏感文件保管。只在可信设备导入。
- 服务端 `plugins/key-remarks/remarks.json`（0600），原子替换，单 CPA 实例使用。管理端 GET/PUT `/v0/management/plugins/key-remarks/names`，PUT 需携带上次 GET 的 `If-Match`（ETag）。支持 2000 条、每条 80 个字符、总计 512 KiB。
- 兼容 CPAMC v1.29.7 的本地名称格式。官方面板升级后需复验。用量统计插件有独立数据库，按需在其数据管理页刷新名称。本插件不直接修改其他插件的数据。

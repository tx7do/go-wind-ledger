# 更新日志

本项目遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/) 规范，
版本号遵循 [语义化版本](https://semver.org/lang/zh-CN/)。

> 本文件自 2026-12-26 起开始记录，只记录对使用者有影响的功能性变更；
> 已发布版本的内容取自各版本的发布说明；更早的未发版提交不逐条回溯。

## [Unreleased]

自 v1.0.0 之后尚未发版的变更还没整理进本文件，暂见 [v1.0.0...main 对比](https://github.com/tx7do/go-wind-ledger/compare/v1.0.0...main)。

## [1.0.0] - 2026-12-21

> 发布说明原文：[GitHub Release v1.0.0](https://github.com/tx7do/go-wind-ledger/releases/tag/v1.0.0)

GoWind 风行记账首个正式版：Go (Kratos) 后端 + Vben Admin 管理端 + Flutter (Cupertino) 移动端的全栈记账系统。

### 功能亮点

#### 后端 (Go / Kratos)
- 注册、登录、令牌刷新全链路，登录密码 AES-CBC 加密传输
- 角色权限继承（父子角色）、角色码保留字校验、平台专用服务 `requirePlatformAdmin` 闸门
- 多租户数据隔离，跨租户写越权（BOLA/CWE-639）框架级修复——go-crud/entgo 升级至 v0.0.57，Update/Delete 全量注入租户行级谓词
- ID 类型全链定版 int64（自 uint32 收敛）
- 移除 google/wire，改为手写 `wiring.go` 依赖装配
- 未认证请求内存保护：中间件执行前即对请求体限容

#### 管理端 (Vben Admin)
- 收支流水、统计报表、租户/角色/权限管理
- 站内信浮窗重构、TableExportButton 导出、权限树/字段权限分组
- 修复 int64 时间戳经 protobuf JSON 序列化后日期解析错乱、登录页白屏等阻断问题

#### 移动端 (Flutter)
- 完成 MD3 → iOS/Cupertino 设计语言迁移，统一复用 core/widgets 的 App* 组件
- 流水、统计、账户三大模块；web 端补 CJK 字体回退，修复中文渲染方块

### 基础设施
- 对象存储 MinIO → SeaweedFS（社区版已归档），compose 钉版本 4.51
- kratos-bootstrap/rpc v0.1.4（enable_pprof 开关生效）

### 文档
- 中 / 英 / 日三语 README，品牌头部与界面预览截图齐备

**Full Changelog**: https://github.com/tx7do/go-wind-ledger/commits/v1.0.0

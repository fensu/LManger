<div align="center">

![LManger Banner](./docs/banner.jpg)

# LManger

**无 Agent、以项目为中心的多机 Docker 桌面运维客户端**

基于 **Wails v2 (Go + WebView2) + Vue 3 + TypeScript** 构建 · 纯 Go 无 CGO · 约 17MB 轻量化原生桌面体验

[![Release](https://img.shields.io/github/v/release/fensu/LManger?color=2f71e3&style=flat-square)](https://github.com/fensu/LManger/releases)
[![Build Status](https://img.shields.io/github/actions/workflow/status/fensu/LManger/release.yml?style=flat-square)](https://github.com/fensu/LManger/actions)
[![Go Version](https://img.shields.io/badge/Go-1.26-00ADD8?style=flat-square&logo=go)](https://go.dev/)
[![Wails](https://img.shields.io/badge/Wails-v2.10-df0000?style=flat-square)](https://wails.io/)
[![License](https://img.shields.io/github/license/fensu/LManger?style=flat-square)](./LICENSE)

</div>

---

## 为什么做 LManger？

多台 Linux 服务器跑着几十甚至几百个 Docker 容器，传统运维经常面临这些痛点：
- 同一个业务系统的前端 Nginx、后端 Java/Go、MySQL、Redis、ES 散落在不同机器上，每次发版或排查都要开好几个 SSH 窗口来回切；
- 不想在生产机上装各种 Agent、Portainer 或开放 2375 端口；
- 更新一个 `core.jar` 或 `dist` 目录要手敲 SFTP 上传、手动备份旧包、再重启容器；
- 线上 CPU 飙升或 GPU 显存打满时，还要手动 `top` / `nvidia-smi` → 记 PID → `cat /proc/<pid>/cgroup` 反查是哪个容器。

**LManger** 只需标准 SSH 连接，采用类 **VS Code 三栏桌面 IDE 交互**，一站式解决多机容器日常开发与运维。

---

## 核心特性

- **零 Agent 直连 & SSH 连接池**：基于 `golang.org/x/crypto/ssh` + `sftp`，内置心跳保活、断线自动重连、TCP KeepAlive 与本地容器列表缓存；自动探测服务器 `amd64` / `arm64` 架构及 CPU / 内存 / 磁盘使用率。
- **三栏桌面 IDE 布局**：第一列服务器/项目列表 → 第二列容器列表（支持按 **Docker Compose 自动分组**、秒搜与状态筛选）→ 第三列详情与运维工作区；支持**深色 / 浅色（白色）主题**与 **14px–24px 全局字号**无极适配。
- **跨机「项目视图」编排**：打破单机限制，将不同服务器上的容器绑定到同一个项目，标注中文角色（`前端` / `后端` / `数据` / `缓存` / `检索` / `队列`），支持**一键批量重启项目后端容器**，所有高危操作（重启/停止/移除/覆盖）均带二次确认防误触。
- **单文件 / 目录精准同步 & 本地路径记忆**：
  - 自动识别单文件挂载（如 `core.jar`、`application.yaml`）与目录挂载（如 `libs`、`dist`）；
  - 支持将本地路径永久绑定到对应挂载项，下次本地打包完点击 **⚡ 同步** 即可异步备份（`.bak.日期时间`）并覆盖上传；
  - 文本类挂载文件支持行尾一键用 **CodeMirror 6** 在线编辑（`Ctrl+S` 保存写回并提示重启），并支持一键 **SSH 直达该宿主机目录**。
- **实时日志流 & 内置终端**：底部可折叠抽屉集成多标签 `docker logs -f`（关键字过滤 + `ERROR`/`WARN` 高亮）、基于 `xterm.js` + SSH PTY 的内置交互终端，以及 Windows Terminal 外部唤起。
- **GPU (`nvidia-smi`) & `top` 进程反查容器雷达**：自动采集宿主机 NVIDIA GPU 算力/显存/温度及 Top 高负载进程，通过 `/proc/<pid>/cgroup` 精准反查归属 Docker 容器，一键跳转排查大模型与高负载任务；选中容器按需展示 `docker stats` 实时资源占用。
- **局域网零密码协作同步（Git 风格 Diff 合并）**：团队共用服务器时可安全同步「容器备注、项目分组与书签路径」（**绝不传输任何 SSH 密码、私钥或用户名**），拉取后通过 Git 风格对比弹窗逐条或一键确认合并。
- **加密 JSON 导入导出**：本地密码与私钥采用 **AES-256-GCM** 加密存入纯 Go SQLite，支持使用口令（`scrypt + AES-256-GCM`）一键打包导出/跨机导入完整配置。

---

## 下载与使用

前往 [GitHub Releases](https://github.com/fensu/LManger/releases) 下载对应系统安装包：
- **Windows (x64 绿色免安装版)**：`LManger-vX.Y.Z-windows-amd64-portable.zip`（解压双击 `LManger.exe` 即用）
- **macOS (Universal · Apple Silicon & Intel)**：`LManger-vX.Y.Z-macos-universal.zip`（解压拖入「应用程序」）
- **Linux (x64)**：`LManger-vX.Y.Z-linux-amd64.tar.gz`（需系统已安装 `webkit2gtk-4.0`）

### 本地源码编译
环境要求：Go 1.23+、Node.js 20+、Wails CLI v2

```bash
git clone https://github.com/fensu/LManger.git
cd LManger

# 开发模式（热重载）
wails dev

# 编译 Windows 生产版本（纯 Go，无需 CGO/GCC）
wails build
```

---

## 技术栈

| 层级 | 选型 | 说明 |
| :--- | :--- | :--- |
| 桌面框架 | Wails v2 | Go 后端 + Windows 原生 WebView2，极速编译与轻量体积 |
| 远程通信 | `golang.org/x/crypto/ssh` + `pkg/sftp` | 无 Agent 执行 Docker、PTY 终端、并发 SFTP 上传 |
| 本地存储 | `modernc.org/sqlite` | 纯 Go SQLite（零 CGO），配合 AES-256-GCM 凭据加密 |
| 前端界面 | Vue 3 + TypeScript + Tailwind CSS + Naive UI | 三栏桌面 IDE 布局，支持深色/浅色主题与大字号 |
| 编辑器 & 终端 | CodeMirror 6 + `@xterm/xterm` | 在线修改远程配置 + 内置交互式容器/宿主机终端 |

---

## 快捷键

- ``Ctrl + ` ``：展开 / 折叠底部面板（实时日志 / 终端 / 传输进度）
- `Ctrl + S`：在右侧 CodeMirror 编辑器中保存并写回远程配置文件

---

## 开源协议

本项目基于 [MIT License](./LICENSE) 开源，欢迎提交 Issue 与 Pull Request！

---

<div align="center">

### 社区支持

感谢 **[Linux.do](https://linux.do)** 社区的开源精神、技术交流与支持！

[![Linux.do](https://img.shields.io/badge/Community-Linux.do-2f71e3?style=for-the-badge)](https://linux.do)

</div>

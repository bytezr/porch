# Porch

个人 NAS 的数字门廊。常用服务、系统状态和存储信息，在一个安静的页面里相遇。

**Go + Svelte 5 + TypeScript + Vite**，原生 CSS 玻璃材质与 SVG 山景，Lucide 图标，uPlot 历史图表。前端通过 Go embed 内嵌，生产环境只运行一个二进制，不需要数据库、Node.js 或 Nginx。

## 已实现

- 服务入口、分类、搜索（`/` 或 `⌘/Ctrl K`），Samba 连接指引。
- 浏览器本地书签、浅色 / 深色 / 跟随系统、紧凑布局。
- gopsutil v4 真实 CPU、逐核心、内存、Swap、网卡流量、磁盘容量与 I/O、运行时间和进程。
- REST + SSE 实时更新，断线自动重连，过期数据提示。
- 有界内存历史（默认 15 分钟），支持交互式 CPU、内存、网络和磁盘 I/O 图表。
- 可选 HTTP 健康检查、Docker 容器列表、宿主机 SMART JSON 读取。
- 响应式界面、原生键盘可用弹窗、减少动态效果偏好、无外部字体或图片请求。

服务端 API 全部只读。健康检查未配置、传感器不可用、可选采集未启用时会明确展示状态，不生成模拟指标。

## 本地启动

需要 **Go 1.26+、Bun 1.3+**。也可在 `web/` 使用 Node.js 22.12+ 与 npm；Bun 为本仓库默认包管理器。

```sh
make install
make dev
```

打开 <http://127.0.0.1:7680>。默认监听本机回环地址，采集当前机器真实指标。

前端热更新：先运行 `make dev`，在另一个终端运行 `make dev-web`，访问 <http://127.0.0.1:5173>。Vite 将 `/api` 代理到 Go 服务。初次编译 Go 前必须先构建前端，生成 `web/dist` 供 embed 使用。

```sh
make build                  # 输出 bin/porch，内嵌前端
./bin/porch -config config.yaml
./bin/porch -listen 0.0.0.0:7680  # 需要局域网访问时显式配置
./bin/porch -version
```

仅二进制和 YAML 配置是运行所必需的文件。macOS 和 Linux 可本地运行；温度与进程读取取决于平台和当前用户权限。

## Linux NAS / Docker Compose

```sh
# 先按你的 NAS 修改 config.docker.yaml 和 compose.yaml 的数据盘路径
docker compose up -d --build
```

访问 `http://NAS-IP:7680`。Compose 使用 host network，无需映射端口，并共享 PID / UTS 命名空间以读取宿主机进程和主机名。该配置用于 **Linux 宿主机**；macOS/Windows Docker VM 的指标不代表实际物理主机。

默认容器非 root、根文件系统只读、移除所有 capabilities，开启 no-new-privileges。`/proc`、`/sys`、系统信息与文件系统挂载均只读。宿主机根目录使用非递归只读 bind，数据盘需单独挂载。需要支持 `bind.recursive` 的 Docker Compose；建议 Linux 5.12+，以可靠应用递归只读挂载，参见 [Docker 挂载文档](https://docs.docker.com/engine/storage/bind-mounts/#recursive-mounts)。

Porch 没有登录体系，适合可信局域网；需要远程访问时请放在你现有的 VPN 或带身份验证的反向代理之后。进程名、内网 IP 等指标会提供给访问者。

### 自动发布镜像到 GitHub

`.github/workflows/ci.yml` 在校验通过后，通过 GitHub Actions 构建 `linux/amd64` 和 `linux/arm64` 镜像并发布到 GHCR。当前仓库的镜像地址为 `ghcr.io/bytezr/porch`，拉取时 Docker 自动选择适合宿主机的架构。

| 触发方式 | 镜像标签 |
| --- | --- |
| 推送到 `main` | `latest`、`sha-<7 位提交号>` |
| 推送版本标签 `v0.1.0` | `0.1.0`、`0.1` |
| 推送版本标签 `v1.2.3` | `1.2.3`、`1.2`、`1` |
| Actions 页面手动运行 | 根据所选引用生成标签 |

`latest` 跟随 `main`，版本标签保留对应发布版本；预发布标签只生成完整预发布版本。PR 和其他分支的普通 push 只执行校验，不发布镜像。工作流只构建已提交并推送的代码，本地未提交文件不会进入镜像。

工作流使用 GitHub 自动提供的 `GITHUB_TOKEN`，仅发布任务申请 `packages: write` 权限，不需要额外创建 PAT 或配置仓库 Secret。镜像带有源仓库、提交号和应用版本等 OCI 标签。GitHub 的认证与仓库关联方式见 [Container registry 文档](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry)。

提交并推送工作流后，后续每次 push 到 `main` 会自动发布。发布固定版本时执行：

```sh
git tag v0.1.0
git push origin v0.1.0
```

首次发布的 GHCR 包默认是私有的。需要免登录拉取时，在 GitHub 的个人主页 **Packages → porch → Package settings → Change visibility** 中将包设为 Public；保留私有时，服务器需要使用具有 `read:packages` 权限的 PAT classic 登录 GHCR。设置方式见 [GitHub 包可见性文档](https://docs.github.com/en/packages/learn-github-packages/configuring-a-packages-access-control-and-visibility)。

服务器使用已发布镜像时，将 Compose 的 `image` 改为以下地址，并删除 `build` 配置，其余挂载和运行选项保留：

```yaml
services:
  porch:
    image: ghcr.io/bytezr/porch:0.1.0
```

```sh
docker compose pull porch
docker compose up -d --no-build porch
```

使用 `:latest` 可拉取 `main` 的最新构建；指定 `:0.1.0` 可固定发布版本。上述命令需在服务器主动执行，镜像发布工作流不包含服务器更新步骤。

### 服务入口

编辑所用配置（本地 `config.yaml`，Compose `config.docker.yaml`）：

```yaml
services:
  - id: immich
    name: Immich
    description: 珍藏每一个生活瞬间
    url: http://192.168.1.10:2283
    icon: immich
    category: 媒体
    color: purple
    check_url: http://127.0.0.1:2283
```

默认条目是可编辑示例，`nas.local` 需要替换。`url` 支持 `http` / `https` / `smb`，不接受内嵌账号密码。`check_url` 可省略：省略显示「未检测」，不把它当作在线。检测每 30 秒执行，2 秒超时，HTTP 2xx/3xx 为在线，不跟随重定向。`check_url` 由 **Porch 所在机器** 请求，`url` 由浏览器打开；可分别配置局域网地址与本机地址。最多 64 个服务。

可用图标：`immich`、`jellyfin`、`folder`、`download`、`home`、`container`、`globe`、`camera`、`music`、`film`、`cloud`、`code`、`heart`。颜色：`green`、`blue`、`purple`、`violet`、`cyan`、`sky`、`rose`、`amber`。

服务端配置只在启动时读取，修改后重启进程 / `docker compose restart porch`。界面「添加书签」仅写当前浏览器的 localStorage，不修改服务器 YAML，也不跨浏览器同步。

### 存储

Compose 中添加：

```yaml
volumes:
  - /mnt/data:/host/mnt/data:ro
```

`config.docker.yaml` 中添加：

```yaml
storage:
  - name: 系统磁盘
    path: /host/root
    kind: system
  - name: 数据仓库
    path: /host/mnt/data
    device: /dev/nvme0n1
    kind: nvme
```

容量通过实际挂载点的 statfs 读取，每 30 秒更新。每个文件系统配置一次，避免重复统计。路径不可读时显示错误。网络速率默认汇总处于 up 状态的非虚拟网卡，排除 loopback、veth、docker bridge 和常见隧道；可设置 `collector.network_interface` 指定一张网卡。磁盘 I/O 汇总物理设备并排除常见 Linux 分区、loop 与 device-mapper，复杂 RAID/多路径应核对设备统计。

### SMART（可选）

推荐在宿主机定时生成文件，再把目录只读挂载给 Porch。无需给 Web 进程设备权限或执行命令权限。

```sh
# 在 NAS 宿主机执行，按实际设备名修改
sudo install -d -m 0755 /var/lib/porch/smart
sudo sh -c 'smartctl -a -j /dev/nvme0 > /var/lib/porch/smart/nvme0.json.tmp; test -s /var/lib/porch/smart/nvme0.json.tmp && mv /var/lib/porch/smart/nvme0.json.tmp /var/lib/porch/smart/nvme0.json'
```

通过系统定时任务每 5 分钟原子更新一次。确保运行 Porch 的 UID 10001 可读取文件。

```yaml
smart:
  enabled: true
  json_directory: /var/lib/porch/smart
```

Compose 增加 `- /var/lib/porch/smart:/var/lib/porch/smart:ro`。支持 smartctl ATA/NVMe JSON 中的健康状态、温度、寿命消耗、通电小时与介质错误。文件超过 15 分钟标记过期；缺失字段显示「未提供」，不是 0 或健康。

### Docker（可选）

```yaml
docker:
  enabled: true
  socket: /var/run/docker.sock
```

需额外挂载 Docker socket 并提供 socket 的组读取权限（例如 Compose `group_add` 使用宿主机 Docker 组的 GID）。Porch 只请求 `GET /v1.44/containers/json?all=true`，每 10 秒采集。**只读挂载 socket 不能限制 Docker API 权限**；需要更严格隔离时，应使用受限 socket 代理。默认不开启、不挂载 Docker socket。

## API

所有响应为 JSON，除 SSE 外均从内存缓存读取，不按请求触发系统采集。

| 方法 | 路径 | 内容 |
| --- | --- | --- |
| GET | `/healthz` | 就绪检查 |
| GET | `/api/v1/system` | 静态主机信息与展示配置 |
| GET | `/api/v1/metrics` | 最新完整快照 |
| GET | `/api/v1/cpu`、`/memory`、`/storage`、`/disks`、`/network` | 对应指标（均为 `/api/v1/` 前缀） |
| GET | `/api/v1/processes`、`/containers`、`/services` | 进程、容器和服务 |
| GET | `/api/v1/metrics/history?minutes=5` | 时间范围内历史，受配置保留窗口限制 |
| GET | `/api/v1/metrics/stream` | SSE，事件名 `metrics`，自动重连后推送最新快照 |

采集节奏：CPU / 内存 / 网络 / I/O 默认 1 秒，温度 / 进程 5 秒，Docker 10 秒，容量 / 服务检查 30 秒，SMART 5 分钟。`collector.interval` 支持 1–30 秒，历史支持 1–60 分钟。历史使用有界 ring buffer，重启清空，无持久化。

## 开发与验证

```sh
make web
make check
make test
make build
```

```text
cmd/porch/          程序入口、信号与优雅关闭
internal/config/    严格 YAML 配置和校验
internal/collector/ 定时指标、健康检查、SMART、Docker
internal/metrics/   数据模型、内存历史和 SSE 订阅
internal/server/    REST、SSE 和静态资源
web/src/            Svelte 5 应用与可复用玻璃 / 图表 / 业务组件
web/public/         本地 SVG 山景与图标
```

Go 与 Bun 的锁定依赖分别在 `go.sum` 与 `web/bun.lock` 中。没有遥测、远程字体或远程壁纸依赖。

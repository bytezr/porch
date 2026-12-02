<script lang="ts">
  import { onMount } from 'svelte';
  import { House, LayoutGrid, HardDrive, Activity, Search, Plus, Settings2, Sun, Moon, Monitor, X, Check, Copy, Folder, Info, CircleAlert, RefreshCw, Server, ShieldCheck, Cpu } from '@lucide/svelte';
  import { portal, connect, setTheme, setCompact, addBookmark, removeBookmark } from './lib/portal.svelte';
  import type { Service, Theme, View } from './lib/types';
  import { bytes, percent, uptime, validServiceURL } from './lib/format';
  import Metrics from './components/widgets/Metrics.svelte';
  import ServiceCard from './components/widgets/ServiceCard.svelte';
  import ServiceIcon from './components/widgets/ServiceIcon.svelte';
  import Storage from './components/widgets/Storage.svelte';
  import SystemPanel from './components/widgets/SystemPanel.svelte';
  import Processes from './components/widgets/Processes.svelte';
  import Modal from './components/glass/Modal.svelte';
  import GlassCard from './components/glass/GlassCard.svelte';
  import HistoryChart from './components/charts/HistoryChart.svelte';

  type Panel = 'settings' | 'bookmark' | 'cpu' | 'memory' | 'network' | 'uptime' | 'storage' | 'config' | 'smb' | null;
  let view = $state<View>('overview');
  let panel = $state<Panel>(null);
  let query = $state('');
  let category = $state('全部');
  let now = $state(new Date());
  let searchInput = $state<HTMLInputElement>();
  let systemDark = $state(false);
  let toast = $state('');
  let toastTimer: ReturnType<typeof setTimeout>;
  let period = $state(5);
  let bookmarkName = $state('');
  let bookmarkURL = $state('');
  let bookmarkDescription = $state('');
  let bookmarkCategory = $state('工具');
  let bookmarkIcon = $state('globe');
  let bookmarkColor = $state('green');
  let formError = $state('');
  let smbService = $state<Service | null>(null);
  const nav = [{ id: 'overview' as const, label: '总览', icon: House }, { id: 'services' as const, label: '服务', icon: LayoutGrid }, { id: 'storage' as const, label: '存储', icon: HardDrive }, { id: 'system' as const, label: '系统', icon: Activity }];
  const iconChoices = ['globe', 'folder', 'camera', 'film', 'music', 'home', 'cloud', 'code'];
  const colors = ['green', 'blue', 'purple', 'cyan', 'rose', 'amber'];
  const themes = [{ id: 'light' as Theme, name: '晨间山色', icon: Sun }, { id: 'dark' as Theme, name: '暮色森林', icon: Moon }, { id: 'system' as Theme, name: '跟随系统', icon: Monitor }];
  let dark = $derived(portal.theme === 'dark' || (portal.theme === 'system' && systemDark));
  let allServices = $derived([...(portal.snapshot?.services ?? []), ...portal.bookmarks]);
  let categories = $derived(['全部', ...new Set(allServices.map(s => s.category).filter(Boolean))]);
  let filteredServices = $derived(allServices.filter(s => (category === '全部' || s.category === category) && `${s.name} ${s.description} ${s.url}`.toLowerCase().includes(query.trim().toLowerCase())));
  let onlineCount = $derived(allServices.filter(s => s.status === 'online').length);
  let snapshot = $derived(portal.snapshot);
  let system = $derived(portal.system);
  let points = $derived(portal.history.filter(p => Date.parse(p.timestamp) >= now.getTime() - period * 60000));
  let greeting = $derived(now.getHours() < 6 ? '夜深了，欢迎回家。' : now.getHours() < 12 ? '早上好，欢迎回家。' : now.getHours() < 18 ? '午后好，欢迎回家。' : '晚上好，欢迎回家。');
  let titles = $derived({ overview: greeting, services: '你的服务，触手可及。', storage: '为每一份珍藏，留好空间。', system: '安静运行，始终在这里。' });
  let subtitles = $derived({ overview: system?.site.subtitle || '数字生活，从这里开始。', services: '把常用的一切，放在顺手的地方。', storage: '从使用空间到硬盘健康，悉心照看你的数据。', system: '了解服务器的每一次呼吸。' });
  let panelTitle = $derived(panel === 'cpu' ? '处理器' : panel === 'memory' ? '内存' : panel === 'network' ? '网络流量' : panel === 'storage' ? '存储与磁盘 I/O' : '系统信息');
  const exampleConfig = `services:\n  - id: immich\n    name: Immich\n    description: 珍藏每一个生活瞬间\n    url: http://nas.local:2283\n    icon: immich\n    category: 媒体\n    color: purple\n    check_url: http://127.0.0.1:2283\n\nstorage:\n  - name: 数据仓库\n    path: /host/mnt/data\n    device: /dev/nvme0n1\n    kind: nvme\n\nsmart:\n  enabled: true\n  json_directory: /var/lib/porch/smart`;

  onMount(() => {
    const disconnect = connect();
    const timer = setInterval(() => now = new Date(), 1000);
    const media = window.matchMedia('(prefers-color-scheme: dark)');
    systemDark = media.matches;
    const handleTheme = (event: MediaQueryListEvent) => systemDark = event.matches;
    media.addEventListener('change', handleTheme);
    return () => { disconnect(); clearInterval(timer); clearTimeout(toastTimer); media.removeEventListener('change', handleTheme); };
  });
  $effect(() => { document.documentElement.dataset.theme = dark ? 'dark' : 'light'; document.querySelector('meta[name="theme-color"]')?.setAttribute('content', dark ? '#203a33' : '#e4ece8'); });
  $effect(() => { if (system?.site.title) document.title = `${system.site.title} · 数字生活的门廊`; });
  function notify(message: string) { toast = message; clearTimeout(toastTimer); toastTimer = setTimeout(() => toast = '', 3500); }
  function changeView(next: View) { view = next; query = ''; category = '全部'; window.scrollTo({ top: 0, behavior: 'smooth' }); }
  function keyboard(event: KeyboardEvent) {
    if (panel) return;
    const target = event.target as HTMLElement;
    if (target.matches('input, textarea, select, [contenteditable]')) return;
    if (event.key === '/' || ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k')) {
      event.preventDefault();
      if (view === 'storage' || view === 'system') view = 'services';
      setTimeout(() => searchInput?.focus(), 0);
    }
  }
  function openBookmark() { bookmarkName = ''; bookmarkURL = ''; bookmarkDescription = ''; bookmarkCategory = '工具'; bookmarkIcon = 'globe'; bookmarkColor = 'green'; formError = ''; panel = 'bookmark'; }
  function submitBookmark(event: SubmitEvent) {
    event.preventDefault();
    if (!bookmarkName.trim()) { formError = '请为书签起一个名字。'; return; }
    if (!validServiceURL(bookmarkURL.trim())) { formError = '请输入有效的 http://、https:// 或 smb:// 地址，且不要包含账号密码。'; return; }
    try {
      addBookmark({ id: `local-${crypto.randomUUID()}`, name: bookmarkName.trim(), description: bookmarkDescription.trim() || '我的常用服务', url: bookmarkURL.trim(), category: bookmarkCategory, icon: bookmarkIcon, color: bookmarkColor, status: 'unknown', latency_ms: null, checked_at: null, local: true });
      category = '全部'; query = ''; panel = null; notify('书签已保存到此浏览器');
    } catch (error) { formError = (error as Error).message; }
  }
  function deleteBookmark(id: string) { try { removeBookmark(id); notify('书签已删除'); } catch (error) { notify((error as Error).message); } }
  async function copy(text: string) { try { await navigator.clipboard.writeText(text); notify('已复制到剪贴板'); } catch { notify('复制不可用，请选中文字手动复制'); } }
  function openService(service: Service) { smbService = service; panel = 'smb'; }
</script>

<svelte:window onkeydown={keyboard} />

<a href="#main-content" class="skip-link">跳转到主要内容</a>
<div class="wallpaper" aria-hidden="true"></div>
<div class="app-shell" class:compact={portal.compact}>
  <header class="topbar">
    <button class="brand" onclick={() => changeView('overview')} aria-label="Porch 首页"><span class="brand-mark"><svg width="30" height="31" viewBox="0 0 32 34" fill="none" aria-hidden="true"><path d="M3 14 16 3l13 11M7 12v18h18V12M13 30V19h6v11" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"/></svg></span><span>{system?.site.title || 'Porch'}<span class="brand-period">.</span></span></button>
    <nav class="glass main-nav" aria-label="主导航">{#each nav as item}<button class:active={view === item.id} aria-current={view === item.id ? 'page' : undefined} onclick={() => changeView(item.id)}><item.icon size={16} strokeWidth={1.8} /><span>{item.label}</span></button>{/each}</nav>
    <div class="topbar-actions"><span class="connection-pill" class:live={portal.connection === 'live'}><span class="status-dot"></span>{portal.connection === 'live' ? '已连接到家' : portal.connection === 'connecting' ? '正在连接' : '连接中断'}</span><span class="topbar-divider"></span><button class="icon-button" aria-label={dark ? '切换到浅色主题' : '切换到深色主题'} onclick={() => setTheme(dark ? 'light' : 'dark')}>{#if dark}<Sun size={19} />{:else}<Moon size={19} />{/if}</button><button class="icon-button" aria-label="打开偏好设置" onclick={() => panel = 'settings'}><Settings2 size={19} /></button></div>
  </header>

  <main id="main-content">
    <section class="welcome"><div><div class="welcome-eyebrow"><span class="little-line"></span> A LITTLE SPACE, ALL YOURS</div><h1>{titles[view]}</h1><p>{subtitles[view]}</p></div><div class="date-widget"><time datetime={now.toISOString()}>{now.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', hour12: false })}</time><p>{now.toLocaleDateString('zh-CN', { month: 'long', day: 'numeric', weekday: 'long' })}</p></div></section>

    {#if portal.error}<div class="connection-notice" role="status"><CircleAlert size={17} /><div><strong>{portal.connection === 'offline' ? '暂时无法连接 Porch' : '正在恢复实时连接'}</strong><span>{portal.error}{snapshot ? ' 当前显示的是最近一次采集数据。' : ' 请确认 Go 服务已启动，页面会自动重试。'}</span></div><RefreshCw size={16} class="spin" /></div>{/if}

    {#if view === 'overview' || view === 'system'}<Metrics ondetail={(kind) => { period = (system?.history_minutes ?? 15) >= 5 ? 5 : 1; panel = kind; }} />{/if}

    {#if view === 'overview' || view === 'services'}
      <section class="services-section" aria-labelledby="services-title">
        <div class="section-heading"><div class="section-title"><h2 id="services-title">常用服务</h2><span class="count-badge">{allServices.length}</span><span class="section-caption">让喜欢的事，近一点</span></div><div class="service-tools"><div class="search-box"><Search size={15} /><input bind:this={searchInput} bind:value={query} placeholder="寻找你的服务…" aria-label="搜索服务" />{#if query}<button class="clear-search" onclick={() => query = ''} aria-label="清空搜索"><X size={13} /></button>{:else}<kbd>/</kbd>{/if}</div><button class="glass add-button" onclick={openBookmark}><Plus size={16} /><span>添加书签</span></button></div></div>
        <div class="services-toolbar"><div class="category-tabs" aria-label="服务分类">{#each categories as item}<button class:active={category === item} aria-pressed={category === item} onclick={() => category = item}>{item}</button>{/each}</div><span class="service-summary">{onlineCount > 0 ? `${onlineCount} 个在线` : '你的私人应用集'}<span class="dot-separator">·</span><button class="text-button" onclick={() => panel = 'config'}>配置服务</button></span></div>
        <div class="services-grid" class:service-grid-compact={portal.compact}>{#each filteredServices as service (service.id)}<ServiceCard {service} onremove={deleteBookmark} onopen={openService} />{:else}<div class="glass service-empty"><Search size={28} strokeWidth={1.4} /><h3>{allServices.length ? '还没找到这个服务' : snapshot ? '给你的门廊添一点内容' : '正在迎接你的服务'}</h3><p>{allServices.length ? '试试其他关键词，或切换服务分类。' : snapshot ? '在配置中添加服务，或创建一个浏览器书签。' : '连接服务器后，常用服务将在这里出现。'}</p>{#if query || category !== '全部'}<button class="secondary-button" onclick={() => { query = ''; category = '全部'; }}>显示全部服务</button>{:else if snapshot}<button class="secondary-button" onclick={openBookmark}>添加第一个书签</button>{/if}</div>{/each}</div>
        {#if view === 'services'}<div class="info-note"><Info size={16} /><p>配置服务由服务器共享，书签只保存在当前浏览器。设置 check_url 后可自动检测服务状态。</p></div>{/if}
      </section>
    {/if}

    {#if view === 'overview'}<section class="overview-bottom" aria-label="服务器与存储"><Storage ondetail={() => changeView('storage')} /><SystemPanel ondetail={() => { panel = 'uptime'; }} /></section>{/if}
    {#if view === 'storage'}<div class="storage-view"><Storage expanded ondetail={() => panel = 'config'} onio={() => { period = (system?.history_minutes ?? 15) >= 5 ? 5 : 1; panel = 'storage'; }} /></div>{/if}
    {#if view === 'system'}<div class="system-view"><SystemPanel ondetail={() => panel = 'uptime'} /><GlassCard class="hardware-panel"><div class="panel-heading"><h2><Cpu size={18} />硬件概览</h2><span class="quiet-label">HOST</span></div><dl class="detail-list"><div><dt>处理器</dt><dd>{system?.cpu_model || '—'}</dd></div><div><dt>核心</dt><dd>{system?.physical_cores ?? '—'} 物理 / {system?.logical_cores ?? '—'} 逻辑</dd></div><div><dt>内存容量</dt><dd>{snapshot?.memory.available ? bytes(snapshot.memory.total) : '—'}</dd></div><div><dt>CPU 温度</dt><dd>{snapshot?.cpu.temperature == null ? '传感器不可用' : `${snapshot.cpu.temperature.toFixed(1)} °C`}</dd></div></dl></GlassCard><Processes /></div>{/if}

    {#if snapshot?.warnings.length}<div class="collector-notice"><Info size={15} /><span>{snapshot.warnings.join('；')}</span><button class="text-button" onclick={() => panel = 'config'}>查看配置</button></div>{/if}
  </main>

  <footer class="page-footer"><div><span class="footer-brand">Porch</span><span class="footer-line"></span><span>生活在别处，数据在家里。</span></div><div class="footer-status"><span class:live={portal.connection === 'live'} class="live-indicator"></span><span>{portal.connection === 'live' ? `实时更新 · 每 ${system?.interval_seconds ?? 1} 秒` : '等待实时数据'}</span><span class="dot-separator">·</span><span>v{system?.version ?? '0.1.0'}</span></div></footer>
</div>

{#if toast}<div class="toast" role="status"><Check size={17} />{toast}</div>{/if}

{#if panel === 'settings'}<Modal title="让 Porch 更像你的家" subtitle="一点小调整，换一种舒服的感觉。" onclose={() => panel = null}>
  <div class="setting-section"><h3>外观</h3><div class="theme-options">{#each themes as theme}<button class="theme-option {theme.id}" class:selected={portal.theme === theme.id} aria-pressed={portal.theme === theme.id} onclick={() => setTheme(theme.id)}><span class="theme-preview"><theme.icon size={22} strokeWidth={1.5} /><span class="theme-preview-card"></span></span><span>{theme.name}</span>{#if portal.theme === theme.id}<span class="theme-check"><Check size={13} /></span>{/if}</button>{/each}</div></div>
  <div class="setting-row"><div><h3>紧凑服务布局</h3><p>为更多常用服务留出空间</p></div><button class="toggle" class:enabled={portal.compact} role="switch" aria-checked={portal.compact} aria-label="紧凑服务布局" onclick={() => setCompact(!portal.compact)}><span></span></button></div>
  <div class="setting-row"><div><h3>服务与采集配置</h3><p>通过 YAML 设置共享服务和挂载磁盘</p></div><button class="secondary-button" onclick={() => panel = 'config'}>配置指引</button></div>
  {#if portal.bookmarks.length}<div class="setting-section bookmark-management"><h3>本地书签 <span class="quiet-label">{portal.bookmarks.length} 个</span></h3>{#each portal.bookmarks as service}<div class="bookmark-manage-row"><ServiceIcon icon={service.icon} color={service.color} size={30} /><span>{service.name}</span><button class="text-button danger" onclick={() => deleteBookmark(service.id)}>删除</button></div>{/each}</div>{/if}
  <div class="modal-note"><ShieldCheck size={17} /><p>偏好和书签保存在此浏览器，不影响服务器配置。</p></div>
</Modal>{/if}

{#if panel === 'bookmark'}<Modal title="留一个顺手的入口" subtitle="常用的网站和服务，打开 Porch 就能找到。" onclose={() => panel = null}>
  <form onsubmit={submitBookmark} class="bookmark-form"><div class="bookmark-preview"><ServiceIcon icon={bookmarkIcon} color={bookmarkColor} size={56} /><div><h3>{bookmarkName || '你的新书签'}</h3><p>{bookmarkDescription || '让喜欢的事，近一点'}</p></div></div><div class="form-row"><label>名称 <input required maxlength="40" bind:value={bookmarkName} placeholder="例如：我的相册" /></label><label>分类 <select bind:value={bookmarkCategory}><option>工具</option><option>媒体</option><option>存储</option><option>其他</option></select></label></div><label>服务地址 <input required maxlength="2048" type="text" inputmode="url" bind:value={bookmarkURL} placeholder="https:// 或 http://nas.local:端口" /></label><label>一句话介绍 <span class="optional">可选</span><input maxlength="80" bind:value={bookmarkDescription} placeholder="用一句话，记住它的用处" /></label><div class="icon-picker" aria-label="书签图标">{#each iconChoices as icon}<button type="button" class:selected={bookmarkIcon === icon} aria-label="选择 {icon} 图标" aria-pressed={bookmarkIcon === icon} onclick={() => bookmarkIcon = icon}><ServiceIcon {icon} color={bookmarkColor} size={32} /></button>{/each}</div><div class="color-picker" aria-label="图标颜色">{#each colors as color}<button type="button" class="{color}" class:selected={bookmarkColor === color} aria-label="选择 {color} 颜色" aria-pressed={bookmarkColor === color} onclick={() => bookmarkColor = color}>{#if bookmarkColor === color}<Check size={14} />{/if}</button>{/each}</div>{#if formError}<p class="form-error" role="alert"><CircleAlert size={15} />{formError}</p>{/if}<div class="form-footer"><span><Monitor size={14} />仅保存于当前浏览器</span><button type="submit" class="primary-button"><Plus size={16} />保存书签</button></div></form>
</Modal>{/if}

{#if panel === 'config'}<Modal title="布置你的数字门廊" subtitle="编辑项目中的 config.yaml，重启 Porch 后生效。" onclose={() => panel = null} wide>
  <div class="config-intro"><div><span class="step-icon"><LayoutGrid size={19} /></span><h3>连接服务</h3><p>将 nas.local 改为 NAS 的实际地址，填写服务端口。check_url 留空时不检测状态。</p></div><div><span class="step-icon"><HardDrive size={19} /></span><h3>挂载存储</h3><p>在 Compose 中只读挂载数据目录，path 填写容器中的对应路径。</p></div><div><span class="step-icon"><ShieldCheck size={19} /></span><h3>了解硬盘</h3><p>可选启用 SMART，读取宿主机定时生成的 JSON 文件，不直接操作硬件。</p></div></div><div class="code-heading"><span>config.yaml · 配置片段</span><button class="text-button" onclick={() => copy(exampleConfig)}><Copy size={14} />复制</button></div><pre class="config-code"><code>{exampleConfig}</code></pre><div class="modal-note"><Info size={17} /><p>基础配置和部署说明见项目 README。Docker 容器需要只读挂载 /proc、/sys 与数据盘，才能读取宿主机指标。</p></div>
</Modal>{/if}

{#if panel === 'smb' && smbService}<Modal title="连接文件共享" subtitle="使用访达或文件管理器，访问 NAS 上的文件。" onclose={() => panel = null}>
  <div class="smb-icon"><Folder size={40} strokeWidth={1.3} /></div><h3 class="smb-name">{smbService.name}</h3><div class="copy-field"><code>{smbService.url}</code><button class="icon-button" aria-label="复制共享地址" onclick={() => copy(smbService!.url)}><Copy size={17} /></button></div><p class="smb-help">macOS：访达 → 前往 → 连接服务器（⌘K）。Windows：将地址转换为 \\服务器名，在资源管理器地址栏中打开。</p><a class="primary-button smb-open" href={smbService.url}>使用本机文件管理器打开</a>
</Modal>{/if}

{#if panel && ['cpu', 'memory', 'network', 'uptime', 'storage'].includes(panel)}<Modal title={panelTitle} subtitle={panel === 'uptime' ? '关于你身边这台安静的伙伴。' : '实时发生的变化，尽收眼底。'} onclose={() => panel = null} wide>
  {#if panel === 'uptime'}<div class="system-detail-hero"><span class="step-icon"><Server size={27} /></span><div><h3>{system?.hostname || '正在连接'}</h3><p>已持续运行 {snapshot ? uptime(snapshot.uptime) : '—'}</p></div><span class="badge" class:good={portal.connection === 'live'}>{portal.connection === 'live' ? '已连接' : '等待连接'}</span></div><dl class="detail-list system-details"><div><dt>操作系统</dt><dd>{system ? `${system.platform || system.os} ${system.platform_version}` : '—'}</dd></div><div><dt>内核</dt><dd>{system?.kernel_version || '—'}</dd></div><div><dt>处理器</dt><dd>{system?.cpu_model || '—'}</dd></div><div><dt>架构与核心</dt><dd>{system?.arch ?? '—'} · {system?.physical_cores ?? '—'} 物理 / {system?.logical_cores ?? '—'} 逻辑</dd></div><div><dt>启动时间</dt><dd>{system?.boot_time ? new Date(system.boot_time * 1000).toLocaleString('zh-CN') : '—'}</dd></div><div><dt>采集时间</dt><dd>{snapshot ? new Date(snapshot.timestamp).toLocaleString('zh-CN') : '—'}</dd></div><div><dt>Porch</dt><dd>v{system?.version ?? '0.1.0'} · Go + Svelte 5</dd></div></dl>
  {:else}<div class="chart-summary"><div><span>{panel === 'cpu' ? '当前使用率' : panel === 'memory' ? '已用内存' : panel === 'network' ? '下载 / 上传' : '读取 / 写入'}</span><strong>{panel === 'cpu' ? snapshot?.cpu.available ? `${percent(snapshot.cpu.usage)}%` : '—' : panel === 'memory' ? snapshot?.memory.available ? bytes(snapshot.memory.used) : '—' : panel === 'network' ? `${bytes(snapshot?.network.rx_rate ?? 0)}/s · ${bytes(snapshot?.network.tx_rate ?? 0)}/s` : `${bytes(snapshot?.io_read ?? 0)}/s · ${bytes(snapshot?.io_write ?? 0)}/s`}</strong></div><div class="period-tabs" aria-label="历史时间范围">{#each [1, 5, 15].filter(n => n <= (system?.history_minutes ?? 15)) as minutes}<button class:active={period === minutes} aria-pressed={period === minutes} onclick={() => period = minutes}>{minutes} 分钟</button>{/each}</div></div>
    {#if points.length > 1}{#key panel}<HistoryChart {points} metric={panel === 'storage' ? 'io' : panel === 'cpu' || panel === 'memory' || panel === 'network' ? panel : 'cpu'} />{/key}{:else}<div class="empty-state chart-empty"><Activity size={28} /><p>正在积累历史数据，请稍候…</p></div>{/if}
    <p class="chart-note">历史仅保存在服务器内存中，最多保留 {system?.history_minutes ?? 15} 分钟，重启后重新积累。</p>
    {#if panel === 'cpu'}<div class="detail-divider"></div><div class="panel-heading"><h3>逻辑核心</h3><span class="quiet-label">{system?.cpu_model || '—'}</span></div><div class="core-grid">{#each snapshot?.cpu.per_core ?? [] as usage, index}<div><span>核心 {index + 1}<strong>{percent(usage)}%</strong></span><div class="usage-track"><span style:width="{usage}%"></span></div></div>{/each}</div><p class="chart-note">{snapshot?.cpu.temperature == null ? 'CPU 温度传感器不可用，或当前平台尚未提供温度读数。' : `CPU 温度 ${snapshot.cpu.temperature.toFixed(1)} °C`}</p>
    {:else if panel === 'memory' && snapshot}<dl class="detail-list"><div><dt>总内存</dt><dd>{bytes(snapshot.memory.total)}</dd></div><div><dt>可用内存</dt><dd>{bytes(snapshot.memory.free)}</dd></div><div><dt>缓存</dt><dd>{bytes(snapshot.memory.cached)}</dd></div><div><dt>交换空间</dt><dd>{bytes(snapshot.memory.swap_used)} / {bytes(snapshot.memory.swap_total)}</dd></div></dl>
    {:else if panel === 'network'}<div class="table-scroll"><table><thead><tr><th>网卡</th><th>IP 地址</th><th>接收总量</th><th>发送总量</th></tr></thead><tbody>{#each snapshot?.network.interfaces ?? [] as iface}<tr><td><span class="inline-state" class:up={iface.up}></span>{iface.name}</td><td>{iface.ip || '—'}</td><td>{bytes(iface.rx_bytes)}</td><td>{bytes(iface.tx_bytes)}</td></tr>{:else}<tr><td colspan="4">暂无网卡信息</td></tr>{/each}</tbody></table></div>
    {:else if panel === 'storage'}<dl class="detail-list">{#each snapshot?.storage ?? [] as volume}<div><dt>{volume.name}<small>{volume.path}</small></dt><dd>{volume.error || `${bytes(volume.used)} / ${bytes(volume.total)}`}</dd></div>{/each}</dl>{/if}
  {/if}
</Modal>{/if}

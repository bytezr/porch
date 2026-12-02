<script lang="ts">
  import { Cpu, MemoryStick, Network, Clock3, Thermometer, CircleCheck } from '@lucide/svelte';
  import GlassCard from '../glass/GlassCard.svelte';
  import Sparkline from '../charts/Sparkline.svelte';
  import { portal } from '../../lib/portal.svelte';
  import { bytes, percent, uptime } from '../../lib/format';
  let { ondetail }: { ondetail: (kind: 'cpu' | 'memory' | 'network' | 'uptime') => void } = $props();
  let snapshot = $derived(portal.snapshot);
  let history = $derived(portal.history.slice(-60));
</script>

<section class="metrics-grid" aria-label="系统实时指标">
  <GlassCard class="metric"><button class="metric-button" onclick={() => ondetail('cpu')} aria-label="查看 CPU 详情">
    <div class="metric-heading"><span><Cpu size={17} />处理器</span><span class="metric-tag">CPU</span></div>
    <div class="metric-value">{snapshot?.cpu.available ? percent(snapshot.cpu.usage) : '—'}<span>%</span><div class="metric-aside">{#if snapshot?.cpu.temperature != null}<Thermometer size={13} />{Math.round(snapshot.cpu.temperature)}°C{:else}<span class="subtle">{portal.system?.logical_cores ?? '—'} 核心</span>{/if}</div></div>
    <Sparkline values={history.map(p => p.cpu)} max={100} height={47} />
    <div class="metric-footer"><span class="truncate">{portal.system?.cpu_model || '正在识别处理器'}</span><span>实时</span></div>
  </button></GlassCard>
  <GlassCard class="metric"><button class="metric-button" onclick={() => ondetail('memory')} aria-label="查看内存详情">
    <div class="metric-heading"><span><MemoryStick size={17} />内存</span><span class="metric-tag">MEMORY</span></div>
    <div class="metric-value">{snapshot?.memory.available ? percent(snapshot.memory.usage) : '—'}<span>%</span><div class="metric-aside subtle">{snapshot?.memory.available ? bytes(snapshot.memory.used) : '—'}</div></div>
    <div class="memory-segments" aria-hidden="true">{#each Array.from({ length: 36 }) as _, i}<span class:filled={snapshot?.memory.available && i / 36 * 100 < snapshot.memory.usage}></span>{/each}</div>
    <div class="metric-footer"><span>{snapshot?.memory.available ? `共 ${bytes(snapshot.memory.total)} · 可用 ${bytes(snapshot.memory.free)}` : '正在读取内存信息'}</span><span></span></div>
  </button></GlassCard>
  <GlassCard class="metric"><button class="metric-button" onclick={() => ondetail('network')} aria-label="查看网络详情">
    <div class="metric-heading"><span><Network size={17} />网络</span><span class="metric-tag">NETWORK</span></div>
    <div class="network-values"><div><span class="rate-direction">↓ 下载</span><strong>{snapshot?.network.available ? bytes(snapshot.network.rx_rate) : '—'}<small>/s</small></strong></div><div><span class="rate-direction upload">↑ 上传</span><strong>{snapshot?.network.available ? bytes(snapshot.network.tx_rate) : '—'}<small>/s</small></strong></div></div>
    <Sparkline values={history.map(p => p.rx)} secondary={history.map(p => p.tx)} height={43} />
    <div class="metric-footer"><span>{snapshot?.network.interfaces.find(i => i.up && i.ip)?.name ?? '等待网络信息'}</span><span class="tabular">{snapshot?.network.interfaces.find(i => i.up && i.ip)?.ip ?? '—'}</span></div>
  </button></GlassCard>
  <GlassCard class="metric uptime-metric"><button class="metric-button" onclick={() => ondetail('uptime')} aria-label="查看系统运行详情">
    <div class="metric-heading"><span><Clock3 size={17} />持续陪伴</span><span class="metric-tag">UPTIME</span></div>
    <div class="uptime-value">{snapshot ? Math.floor(snapshot.uptime / 86400) : '—'}<span>天</span><span class="uptime-hours">{snapshot ? Math.floor(snapshot.uptime % 86400 / 3600) : '—'} <small>小时</small></span></div>
    <div class="uptime-decoration" aria-hidden="true"><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span><span></span></div>
    <div class="metric-footer"><span class="uptime-status"><CircleCheck size={12} />{portal.connection === 'live' ? '实时指标已连接' : '等待实时连接'}</span><span>{snapshot && snapshot.uptime < 86400 ? uptime(snapshot.uptime) : '始终在这里'}</span></div>
  </button></GlassCard>
</section>

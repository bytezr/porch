<script lang="ts">
  import { Server, CircleCheck } from '@lucide/svelte';
  import GlassCard from '../glass/GlassCard.svelte';
  import { portal } from '../../lib/portal.svelte';
  let { ondetail }: { ondetail: () => void } = $props();
  let system = $derived(portal.system);
  let primary = $derived(portal.snapshot?.network.interfaces.find(i => i.up && i.ip));
</script>

<GlassCard class="system-panel">
  <div class="panel-heading"><h2><Server size={18} />我的服务器</h2><button class="text-button" onclick={ondetail}>系统信息</button></div>
  <div class="server-identity"><div class="server-illustration" aria-hidden="true"><div class="server-slot"></div><div class="server-slot"></div><div class="server-led"></div></div><div><h3 class="truncate">{system?.hostname ?? '正在连接…'}</h3><p>{system ? `${system.platform || system.os} ${system.platform_version}` : '你的数字生活，安放于此'}</p><span class="server-state" class:connected={portal.connection === 'live'}><span class="status-dot"></span>{portal.connection === 'live' ? '已连接' : '等待连接'}</span></div></div>
  <div class="server-facts"><div><span>局域网地址</span><strong class="tabular">{primary?.ip ?? '—'}</strong></div><div><span>系统架构</span><strong>{system?.arch ?? '—'} <span class="fact-divider">/</span> {system?.logical_cores ?? '—'} 核心</strong></div></div>
  <div class="system-bottom"><CircleCheck size={13} /><span>轻量运行，让资源留给生活</span><span class="version">v{system?.version ?? '0.1.0'}</span></div>
</GlassCard>

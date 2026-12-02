<script lang="ts">
  import { ExternalLink, Trash2 } from '@lucide/svelte';
  import ServiceIcon from './ServiceIcon.svelte';
  import type { Service } from '../../lib/types';
  import { serviceHost } from '../../lib/format';
  let { service, onremove, onopen }: { service: Service; onremove: (id: string) => void; onopen: (service: Service) => void } = $props();
</script>

<div class="glass service-card">
  <a class="service-link" href={service.url} target={service.url.startsWith('smb:') ? '_self' : '_blank'} rel="noopener noreferrer" onclick={(event) => { if (service.url.startsWith('smb:')) { event.preventDefault(); onopen(service); } }} aria-label="打开 {service.name}（{serviceHost(service.url)}）">
    <ServiceIcon icon={service.icon} color={service.color} />
    <div class="service-copy"><div class="service-title"><h3>{service.name}</h3><ExternalLink size={13} class="launch-icon" /></div><p>{service.description}</p><span class="service-address">{serviceHost(service.url)}</span></div>
  </a>
  <div class="service-status {service.status}" title={service.checked_at ? `最近检测：${new Date(service.checked_at).toLocaleTimeString('zh-CN')}` : '在 config.yaml 中设置 check_url 后启用健康检查'}><span class="status-dot"></span><span>{service.local ? '书签' : service.status === 'online' ? '在线' : service.status === 'offline' ? '离线' : '未检测'}</span>{#if service.latency_ms !== null}<span class="latency">{service.latency_ms} ms</span>{/if}</div>
  {#if service.local}<button class="remove-bookmark icon-button" aria-label="删除书签 {service.name}" onclick={() => onremove(service.id)}><Trash2 size={14} /></button>{/if}
</div>

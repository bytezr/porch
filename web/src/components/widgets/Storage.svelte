<script lang="ts">
  import { HardDrive, Database, ShieldCheck, ShieldAlert, Info, CircleHelp } from '@lucide/svelte';
  import GlassCard from '../glass/GlassCard.svelte';
  import { portal } from '../../lib/portal.svelte';
  import { bytes, percent } from '../../lib/format';
  let { expanded = false, ondetail, onio }: { expanded?: boolean; ondetail: () => void; onio?: () => void } = $props();
</script>

<GlassCard class="storage-panel">
  <div class="panel-heading"><h2><HardDrive size={18} />存储空间</h2>{#if !expanded}<button class="text-button" onclick={ondetail}>查看详情</button>{:else}<button class="text-button" onclick={onio}>磁盘 I/O</button>{/if}</div>
  <div class="volume-list">
    {#each portal.snapshot?.storage ?? [] as volume}<div class="volume-row"><div class="volume-icon">{#if volume.kind === 'system'}<HardDrive size={23} strokeWidth={1.5} />{:else}<Database size={23} strokeWidth={1.5} />{/if}</div><div class="volume-content"><div class="volume-label"><div><h3>{volume.name}</h3><span class="volume-type">{volume.kind === 'nvme' ? 'NVMe SSD' : volume.kind === 'system' ? 'SYSTEM' : 'DATA'}</span></div><span>{volume.error ? '无法读取' : `${bytes(volume.used)} / ${bytes(volume.total)}`}</span></div><div class="usage-track" role="meter" aria-label="{volume.name}使用率" aria-valuenow={volume.usage} aria-valuemin="0" aria-valuemax="100"><span class:warning={volume.usage > 85} style:width="{Math.min(100, volume.usage)}%"></span></div><div class="volume-meta"><span>{volume.error ?? `${volume.filesystem || '文件系统'} · ${volume.device || volume.path}`}</span><span>{volume.error ? '检查挂载路径' : `剩余 ${bytes(volume.free)} · ${percent(volume.usage)}%`}</span></div></div></div>{:else}<div class="empty-inline"><HardDrive size={26} /><p>{portal.snapshot ? '尚未配置存储路径' : '正在读取存储信息…'}</p></div>{/each}
  </div>
  <div class="storage-note"><ShieldCheck size={14} /><span>只读采集，安心守护每一份珍藏</span></div>
</GlassCard>

{#if expanded}
  <GlassCard class="smart-panel"><div class="panel-heading"><h2><ShieldCheck size={18} />硬盘健康</h2><span class="quiet-label">SMART</span></div>
    {#if !portal.system?.smart_enabled}<div class="empty-state"><ShieldCheck size={32} strokeWidth={1.3} /><h3>多一份了解，多一份安心</h3><p>启用 SMART 后，查看硬盘健康、温度与寿命信息。</p><button class="secondary-button" onclick={ondetail}>配置采集</button></div>
    {:else if !portal.snapshot?.disks.length}<div class="empty-state"><CircleHelp size={30} /><h3>等待硬盘数据</h3><p>请将宿主机生成的 smartctl JSON 放入配置目录。</p></div>
    {:else}<div class="disk-grid">{#each portal.snapshot.disks as disk}<div class="disk-card"><div class="disk-title"><HardDrive size={20} /><h3>{disk.model || disk.name}</h3><span class="badge" class:bad={disk.healthy === false || !!disk.error} class:good={disk.healthy === true && !disk.stale && !disk.error}>{disk.error ? '异常' : disk.stale ? '已过期' : disk.healthy === true ? '健康' : disk.healthy === false ? '警告' : '未知'}</span></div><dl class="detail-list"><div><dt>温度</dt><dd>{disk.temperature === null ? '未提供' : `${disk.temperature} °C`}</dd></div><div><dt>寿命消耗</dt><dd>{disk.percentage_used === null ? '未提供' : `${disk.percentage_used}%`}</dd></div><div><dt>通电时间</dt><dd>{disk.power_on_hours === null ? '未提供' : `${disk.power_on_hours.toLocaleString()} 小时`}</dd></div><div><dt>介质错误</dt><dd>{disk.media_errors ?? '未提供'}</dd></div></dl>{#if disk.error || disk.stale}<p class="form-error"><ShieldAlert size={14} />{disk.error ?? '数据已超过 15 分钟，请检查宿主机采集任务。'}</p>{/if}<p class="quiet-label">采集于 {new Date(disk.collected_at).toLocaleString('zh-CN')}</p></div>{/each}</div>{/if}
  </GlassCard>
  <div class="info-note"><Info size={16} /><p>容量来自配置挂载点的实际文件系统。相同文件系统的多个路径会分别展示，请勿重复计算总容量。</p></div>
{/if}

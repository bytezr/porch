<script lang="ts">
  import { Activity, Box } from '@lucide/svelte';
  import GlassCard from '../glass/GlassCard.svelte';
  import { portal } from '../../lib/portal.svelte';
  import { bytes, percent } from '../../lib/format';
</script>

<GlassCard class="process-panel"><div class="panel-heading"><h2><Activity size={18} />活跃进程</h2><span class="quiet-label">按 CPU 排序 · 每 5 秒更新</span></div><div class="table-scroll"><table><thead><tr><th>进程</th><th>PID</th><th>CPU</th><th>内存</th></tr></thead><tbody>{#each portal.snapshot?.processes ?? [] as process}<tr><td>{process.name}</td><td>{process.pid}</td><td>{percent(process.cpu)}%</td><td>{bytes(process.memory)}</td></tr>{:else}<tr><td colspan="4" class="empty-cell">暂无可读取的进程</td></tr>{/each}</tbody></table></div></GlassCard>
<GlassCard class="container-panel"><div class="panel-heading"><h2><Box size={18} />容器</h2><span class="quiet-label">Docker</span></div>{#if !portal.system?.docker_enabled}<div class="empty-state small"><Box size={30} strokeWidth={1.3} /><h3>连接你的容器</h3><p>在 config.yaml 中启用 Docker 采集，并配置 socket 读取权限。</p></div>{:else}<div class="container-list">{#each portal.snapshot?.containers ?? [] as container}<div class="container-row"><Box size={20} /><div><h3>{container.name}</h3><p class="truncate">{container.image}</p></div><span class="badge" class:good={container.state === 'running'} title={container.status}>{container.state}</span></div>{:else}<div class="empty-state small"><Box size={28} /><p>尚无容器数据，请检查连接状态。</p></div>{/each}</div>{/if}</GlassCard>

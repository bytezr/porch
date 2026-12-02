<script lang="ts">
  let { values, color = 'var(--green)', secondary = [], height = 58, max: ceiling }: { values: number[]; color?: string; secondary?: number[]; height?: number; max?: number } = $props();
  const uid = $props.id();
  const width = 300;
  let maximum = $derived(ceiling ?? Math.max(...values, ...secondary, 1) * 1.18);
  function path(data: number[]) {
    if (data.length < 2) return '';
    return data.map((v,i) => `${i === 0 ? 'M' : 'L'}${(i / (data.length - 1) * width).toFixed(2)},${(height - 3 - Math.max(0, Math.min(1, v / maximum)) * (height - 9)).toFixed(2)}`).join(' ');
  }
  let line = $derived(path(values));
</script>

<svg class="sparkline" viewBox="0 0 300 {height}" preserveAspectRatio="none" aria-hidden="true">
  <defs><linearGradient id={uid} x1="0" y1="0" x2="0" y2="1"><stop offset="0%" stop-color={color} stop-opacity="0.17" /><stop offset="100%" stop-color={color} stop-opacity="0" /></linearGradient></defs>
  {#each [0.25, 0.65] as fraction}<line x1="0" y1={height * fraction} x2="300" y2={height * fraction} stroke="currentColor" opacity="0.06" stroke-dasharray="3 5" />{/each}
  {#if line}<path d="{line} L300,{height} L0,{height} Z" fill="url(#{uid})" /><path d={line} fill="none" stroke={color} stroke-width="1.8" vector-effect="non-scaling-stroke" stroke-linecap="round" stroke-linejoin="round" />{/if}
  {#if secondary.length > 1}<path d={path(secondary)} fill="none" stroke="var(--blue)" stroke-width="1.5" vector-effect="non-scaling-stroke" stroke-linecap="round" stroke-linejoin="round" />{/if}
</svg>

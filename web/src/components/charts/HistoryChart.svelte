<script lang="ts">
  import { onMount } from 'svelte';
  import uPlot from 'uplot';
  import 'uplot/dist/uPlot.min.css';
  import type { Point } from '../../lib/types';
  import { bytes } from '../../lib/format';
  let { points, metric = 'cpu' }: { points: Point[]; metric?: 'cpu' | 'memory' | 'network' | 'io' } = $props();
  let container: HTMLDivElement;
  let plot: uPlot | undefined;
  let revision = $state(0);
  function data(): uPlot.AlignedData {
    return [points.map(p => Date.parse(p.timestamp) / 1000), points.map(p => metric === 'network' ? p.rx : metric === 'io' ? p.io_read : p[metric]), ...(metric === 'network' || metric === 'io' ? [points.map(p => metric === 'io' ? p.io_write : p.tx)] : [])];
  }
  onMount(() => {
    const color = getComputedStyle(container).getPropertyValue('--text-secondary').trim();
    const isRate = metric === 'network' || metric === 'io';
    plot = new uPlot({
      width: container.clientWidth,
      height: 240,
      padding: [16, 18, 0, 0],
      cursor: { drag: { x: false, y: false } },
      legend: { show: true, live: true },
      scales: { x: { time: true }, y: isRate ? { auto: true } : { range: [0, 100] } },
      axes: [{ stroke: color, grid: { show: false }, ticks: { show: false }, font: '12px system-ui', space: 80, values: (_u, vals) => vals.map(v => new Date(v * 1000).toLocaleTimeString('zh-CN', { hour12: false, hour: '2-digit', minute: '2-digit', second: '2-digit' })) }, { stroke: color, size: 68, grid: { stroke: 'rgba(120,140,130,.12)' }, ticks: { show: false }, font: '12px system-ui', values: (_u, vals) => vals.map(v => isRate ? `${bytes(v, 0)}/s` : `${v}%`) }],
      series: [{ label: '时间', value: (_u, v) => v ? new Date(v * 1000).toLocaleTimeString('zh-CN', { hour12: false }) : '—' }, { label: metric === 'network' ? '下载' : metric === 'io' ? '读取' : metric === 'cpu' ? 'CPU' : '内存', stroke: '#398568', fill: 'rgba(57,133,104,.09)', width: 2, value: (_u,v) => v == null ? '—' : isRate ? `${bytes(v)}/s` : `${v.toFixed(1)}%` }, ...(isRate ? [{ label: metric === 'io' ? '写入' : '上传', stroke: '#5586ba', width: 2, value: (_u: uPlot, v: number | null) => v == null ? '—' : `${bytes(v)}/s` }] : [])],
    }, data(), container);
    revision++;
    let resizeFrame = 0;
    const observer = new ResizeObserver(() => {
      cancelAnimationFrame(resizeFrame);
      resizeFrame = requestAnimationFrame(() => {
        if (plot && container.clientWidth && plot.width !== container.clientWidth) plot.setSize({ width: container.clientWidth, height: 240 });
      });
    });
    observer.observe(container);
    return () => { observer.disconnect(); cancelAnimationFrame(resizeFrame); plot?.destroy(); plot = undefined; };
  });
  $effect(() => { void revision; const next = data(); plot?.setData(next); });
</script>

<div class="history-chart" bind:this={container}></div>

<script lang="ts">
  import { Folder, Download, House, Container, Globe, Camera, Music, Film, Cloud, Code, Heart } from '@lucide/svelte';
  let { icon = 'globe', color = 'green', size = 46 }: { icon?: string; color?: string; size?: number } = $props();
  const icons = { folder: Folder, download: Download, home: House, container: Container, globe: Globe, camera: Camera, music: Music, film: Film, cloud: Cloud, code: Code, heart: Heart };
  let Icon = $derived(icons[icon as keyof typeof icons] ?? Globe);
</script>

<span class="service-icon {color}" style:--icon-size="{size}px">
  {#if icon === 'immich'}
    <svg width={size * .66} height={size * .66} viewBox="0 0 40 40" aria-hidden="true">
      <g transform="translate(20 20)"><path d="M0 0C-7-5-9-14-2-16 5-18 9-12 5-6Z" fill="#f0b9ca"/><path d="M0 0C-7-5-9-14-2-16 5-18 9-12 5-6Z" fill="#f0d59d" transform="rotate(72)"/><path d="M0 0C-7-5-9-14-2-16 5-18 9-12 5-6Z" fill="#c4e8cf" transform="rotate(144)"/><path d="M0 0C-7-5-9-14-2-16 5-18 9-12 5-6Z" fill="#b1daed" transform="rotate(216)"/><path d="M0 0C-7-5-9-14-2-16 5-18 9-12 5-6Z" fill="#d1c0f0" transform="rotate(288)"/><circle r="3" fill="white"/></g>
    </svg>
  {:else if icon === 'jellyfin'}
    <svg width={size * .63} height={size * .63} viewBox="0 0 36 36" aria-hidden="true"><path d="M16.1 4.6a2.2 2.2 0 0 1 3.8 0L33.1 28a2.2 2.2 0 0 1-1.9 3.3H4.8A2.2 2.2 0 0 1 2.9 28Z" fill="none" stroke="#e9d9ff" stroke-width="2.4"/><path d="m18 13 7 12H11Z" fill="#e4c9ff"/></svg>
  {:else}<Icon size={size * .51} strokeWidth={1.8} />{/if}
</span>

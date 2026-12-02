<script lang="ts">
  import { onMount } from 'svelte';
  import { X } from '@lucide/svelte';
  import type { Snippet } from 'svelte';
  let { title, subtitle = '', children, onclose, wide = false }: { title: string; subtitle?: string; children: Snippet; onclose: () => void; wide?: boolean } = $props();
  let dialog: HTMLDialogElement;
  const uid = $props.id();
  onMount(() => {
    const previous = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    dialog.showModal();
    return () => { document.body.style.overflow = previous; };
  });
</script>

<dialog bind:this={dialog} class:wide aria-labelledby={uid} onclose={onclose} onclick={(event) => { if (event.target === dialog) { const bounds = dialog.getBoundingClientRect(); if (event.clientX < bounds.left || event.clientX > bounds.right || event.clientY < bounds.top || event.clientY > bounds.bottom) dialog.close(); } }}>
  <div class="modal-header"><div><p class="eyebrow">YOUR PORCH</p><h2 id={uid}>{title}</h2>{#if subtitle}<p class="modal-subtitle">{subtitle}</p>{/if}</div><button class="icon-button" aria-label="关闭弹窗" onclick={() => dialog.close()}><X size={20} /></button></div>
  <div class="modal-body">{@render children()}</div>
</dialog>

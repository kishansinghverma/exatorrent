<script lang="ts">
  import { onDestroy } from 'svelte';
  import { SignOut, Connect, manuallyDisconnected } from './core';

  onDestroy(() => {
    document.title = 'exatorrent';
  });
</script>
<svelte:head><title>exatorrent — {$manuallyDisconnected ? 'Disconnected' : 'Connection lost'}</title></svelte:head>
<section class="surface auth-panel text-center">
  <div class="status-symbol"><svg aria-hidden="true" class="h-6 w-6" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path stroke-linecap="round" stroke-linejoin="round" d="M12 3v9M6.3 5.7a8 8 0 1011.4 0" /></svg></div>
  <h1 class="hero-title">{$manuallyDisconnected ? 'Disconnected' : 'Connection lost'}</h1>
  <p class="hero-description">Reconnect to continue managing your torrents.</p>
  <div class="flex flex-col gap-3 mt-6">
    <button type="button" class="primary-button" on:click={() => Connect(true)}>Reconnect</button>
    <button type="button" class="control" on:click={() => SignOut()}>Sign out</button>
  </div>
</section>

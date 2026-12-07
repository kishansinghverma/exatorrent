<script lang="ts">
  import { onMount } from 'svelte';
  import { socket, Connect, Disconnect, isAdmin } from './core';
  import slocation from 'slocation';

  onMount(() => {
    if (socket == null || socket == undefined || socket?.readyState === WebSocket.CLOSED) {
      console.log('Attempting to Connect');
      slocation.goto('/');
      Connect();
    }
  });
</script>

<header class="app-header">
  <div class="header-inner">
    <div class="header-top">
      <button type="button" class="brand" aria-label="exatorrent home" on:click={() => slocation.goto('/')}>
        <span class="brand-mark" aria-hidden="true"><svg class="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M7 16V4m0 0L3 8m4-4l4 4m6 0v12m0 0l4-4m-4 4l-4-4" /></svg></span>
        exatorrent
      </button>
      <div class="header-actions">
        {#if $slocation.pathname !== '/'}
          <button type="button" class="control" aria-label="Go back" on:click={() => history.length > 2 ? history.back() : slocation.goto('/')}>
            <svg class="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true"><path stroke-linecap="round" stroke-linejoin="round" d="M10 19l-7-7 7-7M3 12h18" /></svg>
          </button>
        {/if}
        <button type="button" class="control" aria-label="Notifications" on:click={() => slocation.goto('/notifications')}>
          <svg class="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true"><path stroke-linecap="round" stroke-linejoin="round" d="M18 8a6 6 0 00-12 0c0 7-3 7-3 9h18c0-2-3-2-3-9M10 21h4" /></svg>
        </button>
        <button type="button" class="control" aria-label="Disconnect" title="Disconnect" on:click={Disconnect}>
          <svg class="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true"><path stroke-linecap="round" stroke-linejoin="round" d="M12 3v9M6.3 5.7a8 8 0 1011.4 0" /></svg>
        </button>
      </div>
    </div>
    <nav class="header-nav" aria-label="Main navigation">
      {#each [{path: '/', label: 'Overview'}, {path: '/torrents', label: 'Torrents'}, ...($isAdmin ? [{path: '/users', label: 'Users'}, {path: '/stats', label: 'System'}] : []), {path: '/settings', label: 'Settings'}] as item}
        <button type="button" aria-current={$slocation.pathname === item.path ? 'page' : undefined} on:click={() => slocation.goto(item.path)}>{item.label}</button>
      {/each}
    </nav>
  </div>
</header>

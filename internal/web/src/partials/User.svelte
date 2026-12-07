<script lang="ts">
  import slocation from 'slocation';
  import { onMount } from 'svelte';
  import { torrentsforuser, Send, adminmode, isAdmin } from './core';

  let username = $slocation.pathname?.split('/').reverse()[0];

  onMount(() => {
    if ($isAdmin === false) {
      slocation.goto('/');
    }
    torrentsforuser.set([]);
    adminmode.set(true);
    Send({ command: 'listtorrentsforuser', data1: username, aop: 1 });
  });
</script>

<div class="mx-auto max-w-3xl">
  {#if Array.isArray($torrentsforuser) && $torrentsforuser?.length}
    {#each $torrentsforuser as trnt (trnt)}
      <button
        type="button"
        class="surface text-slate-700 text-left p-5 mb-3 w-full control"
        on:click={() => {
          if (typeof trnt === 'string' && trnt?.length > 0) {
            slocation.goto(`/torrent/${trnt}`);
          }
        }}>
        <div class="break-all mx-1 mb-1 font-bold">
          {trnt}
        </div>
      </button>
    {/each}
  {:else}
    <p class="empty-state">User owns no Torrents</p>
  {/if}
</div>

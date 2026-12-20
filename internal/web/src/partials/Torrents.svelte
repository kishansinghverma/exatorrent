<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { downloadslist, Send, adminmode, isAdmin, terrormsg } from './core';
  import TorrentCard from './TorrentCard.svelte';

  onMount(() => {
    if ($adminmode === false) {
      Send({ command: 'listtorrents' });
      Send({ command: 'gettorrents' });
    } else {
      Send({ command: 'listalltorrents', aop: 1 });
      Send({ command: 'getalltorrents', aop: 1 });
    }
  });

  onDestroy(() => {
    console.log('on destroy');
    Send({ command: 'stopstream' });
  });

  let checam = (b: boolean) => {
    b ? (Send({ command: 'listalltorrents', aop: 1 }), Send({ command: 'getalltorrents', aop: 1 })) : Send({ command: 'gettorrents' });
  };

  $: checam($adminmode);
</script>

<div class="mx-auto max-w-3xl">
  {#if $terrormsg?.has === false}
    {#if $isAdmin === true && $adminmode === true}
      <div class="toggle-row">
        <label for="admin-mode-toggle" class="bg-slate-100 col-span-3 appearance-none w-full flex-grow px-3 py-2 border-none text-slate-600 min-w-0">Admin Mode</label>
        <div class="flex items-center justify-end w-full my-2 mr-2">
          <label for="admin-mode-toggle" class="flex items-center cursor-pointer">
            <div class="relative">
              <input id="admin-mode-toggle" type="checkbox" class="rounded text-teal-700 bg-slate-100 form-checkbox" bind:checked={$adminmode} />
            </div>
          </label>
        </div>
      </div>
    {/if}

    {#each $downloadslist?.data as dl (dl.infohash)}
      <TorrentCard state={dl.state} name={dl?.name} infohash={dl.infohash} bytescompleted={dl?.bytescompleted} bytesmissing={dl?.bytesmissing} length={dl?.length} queued={dl?.queued} seeding={dl?.seeding} downloadrate={dl?.downloadrate} />
    {:else}
      <div class="empty-state"><h2>No torrents yet</h2><p>Add a torrent from Overview to get started.</p></div>
    {/each}
  {:else}
    <p class="empty-state">{$terrormsg?.msg}</p>
  {/if}
</div>

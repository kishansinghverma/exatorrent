<script lang="ts">
  import { fileSize, Send, adminmode } from './core';
  import slocation from 'slocation';

  export let state: string = '';
  export let name: string | undefined = '';
  export let infohash: string = '';
  export let bytescompleted: number | undefined = 0;
  export let downloadrate: number | undefined;
  export let bytesmissing: number | undefined = 0;
  export let length: number | undefined = 0;
  export let queued: boolean | undefined = false;
  export let seeding: boolean | undefined = false;
  export let isTorrentPage: boolean = false;
  export let locked: boolean = false;

  let progpercentage = 0;

  let refresh = () => {
    if (isTorrentPage === false) {
      Send({
        command: 'listtorrents'
      });
    } else if (isTorrentPage === true) {
      Send({
        command: 'listtorrentinfo',
        data1: infohash
      });
    }
  };

  $: progpercentage = length && bytescompleted != null ? Math.min(100, Math.max(0, (bytescompleted / length) * 100)) : 0;
</script>

<div class="surface torrent-card">
  <div class="torrent-card-header">
    <div class="torrent-meta">
      <span class="status-badge" class:active={state === 'active'} class:loading={state === 'loading' || (state === 'inactive' && queued)}>{state === 'active' ? (seeding ? 'Seeding' : 'Downloading') : state === 'inactive' ? (queued ? 'Queued' : 'Paused') : state === 'loading' ? 'Fetching metadata' : state === 'removed' ? 'Removed' : 'Loading'}</span>
      <code class="truncate min-w-0 max-w-full" title={infohash}>{infohash}</code>
    </div>
    <h2 class="torrent-title mb-4">
      {#if !isTorrentPage}<button type="button" class="text-left" on:click={() => slocation.goto(`/torrent/${infohash}`)}>{name || infohash || 'Loading torrent…'}</button>{:else}{name || infohash || 'Loading torrent…'}{/if}
    </h2>
    {#if state === 'active' || state === 'inactive'}
      <div class="space-y-2 mt-1">
        <div class="progress-track" role="progressbar" aria-label="Torrent download progress" aria-valuemin="0" aria-valuemax="100" aria-valuenow={progpercentage}>
          <div class="progress-fill" style="width:{progpercentage ? progpercentage : 0}%"></div>
        </div>
        <div class="torrent-progress-meta text-slate-600 flex flex-wrap gap-2 justify-between text-xs font-medium tabular-nums mt-3">
          <div class="torrent-progress-remaining">{fileSize(bytescompleted)} / {fileSize(length)} · {fileSize(bytesmissing ?? 0)} Remaining</div>
          <div class="flex items-center gap-3 whitespace-nowrap">
            <span>
              {progpercentage?.toLocaleString('en-US', {
                maximumFractionDigits: 2,
                minimumFractionDigits: 2
              })} %
            </span>
            {#if state === 'active' && downloadrate !== undefined}
              <span aria-label={`Download speed ${fileSize(downloadrate)} per second`}>↓ {fileSize(downloadrate)}/s</span>
            {/if}
          </div>
        </div>
      </div>
    {/if}
  </div>

  <div class="torrent-actions">
    {#if state === 'active' || state === 'loading' || state === 'inactive'}
      <button
        type="button"
        aria-label={`Remove torrent ${name ?? infohash}`}
        class="grid"
        on:click={() => {
          Send({
            command: 'removetorrent',
            data1: infohash,
            ...($adminmode === true && { aop: 1 })
          });
        }}>
        <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 mx-auto" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 14l2-2m0 0l2-2m-2 2l-2-2m2 2l2 2m7-2a9 9 0 11-18 0 9 9 0 0118 0z" />
        </svg>
        <p class="text-slate-500 text-sm">Remove</p>
      </button>
    {:else if state === 'removed'}
      <button
        type="button"
        aria-label={`Delete torrent files for ${name ?? infohash}`}
        class="grid"
        on:click={() => {
          Send({
            command: 'deletetorrent',
            data1: infohash,
            ...($adminmode === true && { aop: 1 })
          });
          if (isTorrentPage === true) {
            slocation.goto('/');
          } else if (isTorrentPage === false) {
            refresh();
            Send({ command: 'gettorrents' });
          }
        }}>
        <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 mx-auto" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
        </svg>
        <p class="text-slate-500 text-sm">Delete</p>
      </button>
    {/if}

    {#if state === 'loading'}
      <button type="button" class="grid" disabled aria-label={`Loading ${name ?? infohash}`}>
        <svg class="animate-spin h-6 w-6 mx-auto text-slate-900" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z" />
        </svg>
        <p class="text-slate-500 text-sm">Loading</p>
      </button>
    {:else if state === 'active' || (state === 'inactive' && queued)}
      <button
        type="button"
        aria-label={queued ? `Remove ${name ?? infohash} from queue` : `Stop torrent ${name ?? infohash}`}
        class="grid"
        on:click={() => {
          Send({
            command: 'stoptorrent',
            data1: infohash,
            ...($adminmode === true && { aop: 1 })
          });
          refresh();
        }}>
        <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 mx-auto" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 9v6m4-6v6m7-3a9 9 0 11-18 0 9 9 0 0118 0z" />
        </svg>
        <p class="text-slate-500 text-sm">{queued ? 'Dequeue' : 'Stop'}</p>
      </button>
    {:else if state === 'removed'}
      <button
        type="button"
        aria-label={`Add torrent ${name ?? infohash}`}
        class="grid"
        on:click={() => {
          Send({
            command: 'addinfohash',
            data1: infohash
          });
          refresh();
        }}>
        <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 mx-auto" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v3m0 0v3m0-3h3m-3 0H9m12 0a9 9 0 11-18 0 9 9 0 0118 0z" />
        </svg>
        <p class="text-slate-500 text-sm">Add</p>
      </button>
    {:else if state === 'inactive'}
      <button
        type="button"
        aria-label={`Start torrent ${name ?? infohash}`}
        class="grid"
        on:click={() => {
          Send({
            command: 'starttorrent',
            data1: infohash,
            ...($adminmode === true && { aop: 1 })
          });
          refresh();
        }}>
        <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 mx-auto" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M14.752 11.168l-3.197-2.132A1 1 0 0010 9.87v4.263a1 1 0 001.555.832l3.197-2.132a1 1 0 000-1.664z" />
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
        </svg>
        <p class="text-slate-500 text-sm">Start</p>
      </button>
    {/if}

    {#if isTorrentPage === false}
      <button
        type="button"
        aria-label={`View torrent ${name ?? infohash}`}
        class="grid"
        on:click={() => {
          slocation.goto(`/torrent/${infohash}`);
        }}>
        <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 mx-auto" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M14 5l7 7m0 0l-7 7m7-7H3" />
        </svg>
        <p class="text-slate-500 text-sm">View</p>
      </button>
    {:else}
      <button
        type="button"
        aria-label={`${locked ? 'Unlock' : 'Lock'} torrent ${name ?? infohash}`}
        class="grid"
        on:click={() => {
          Send({
            command: 'toggletorrentlock',
            data1: infohash
          });
          setTimeout(() => {
            Send({ command: 'istorrentlocked', data1: infohash });
          }, 1000);
        }}>
        {#if locked === true}
          <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 mx-auto" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
          </svg>
          <p class="text-slate-500 text-sm">Locked</p>
        {:else}
          <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 mx-auto" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 11V7a4 4 0 118 0m-4 8v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2z" />
          </svg>
          <p class="text-slate-500 text-sm">Unlocked</p>
        {/if}
      </button>
    {/if}
  </div>
</div>

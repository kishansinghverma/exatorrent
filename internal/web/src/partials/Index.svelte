<script lang="ts">
  import { dontstart, Send, isAdmin } from './core';
  import slocation from 'slocation';
  import { toast } from 'svelte-sonner';
  let ismetainfo = true;
  let torrentinput = '';
  let trntfilestring = '';
  let trntfileinput: HTMLInputElement;

  let addfunc = () => {
    if (ismetainfo === true) {
      if (torrentinput === '') {
        toast.error('Empty Input');
        return;
      }
      if (torrentinput.startsWith('magnet:')) {
        console.log('Adding Magnet', torrentinput, $dontstart);
        Send({
          command: 'addmagnet',
          data1: torrentinput,
          data2: $dontstart === 'true' ? 'true' : 'false'
        });
        torrentinput = '';
      } else {
        console.log('Adding Infohash', torrentinput, $dontstart);
        Send({
          command: 'addinfohash',
          data1: torrentinput,
          data2: $dontstart === 'true' ? 'true' : 'false'
        });
        torrentinput = '';
      }
    } else {
      if (trntfilestring === '') {
        toast.error('File Invalid');
        return;
      }
      console.log('Adding Torrent', trntfilestring, $dontstart);
      Send({
        command: 'addtorrent',
        data1: trntfilestring,
        data2: $dontstart === 'true' ? 'true' : 'false'
      });
      trntfilestring = '';
    }
  };

  let entertoadd = (event: KeyboardEvent) => {
    if (event.code === 'Enter') {
      addfunc();
    }
  };

  function readtrnt(e: Event) {
    let f = (e.target as HTMLInputElement).files[0];
    if (f.size > 20971520) {
      toast.error('Error: Maximum Torrent File Size is 20MB');
      return;
    }
    let reader = new FileReader();
    reader.onload = (e) => {
      trntfilestring = btoa(e.target.result as string);
    };
    reader.readAsBinaryString(f);
    (e.target as HTMLInputElement).value = null;
  }
</script>
<section class="surface add-panel" aria-labelledby="add-torrent-heading">
  <h2 id="add-torrent-heading">Add a torrent</h2>
  <p class="text-sm text-slate-500 mt-2">Paste a magnet link or infohash, or choose a torrent file.</p>
  <div class="input-tabs" role="group" aria-label="Torrent source">
    <button type="button" aria-pressed={ismetainfo} on:click={() => ismetainfo = true}>Magnet / infohash</button>
    <button type="button" aria-pressed={!ismetainfo} on:click={() => ismetainfo = false}>Torrent file</button>
  </div>
  {#if ismetainfo}
    <label class="field-label" for="torrentinput">Magnet link or infohash</label>
    <input id="torrentinput" type="text" class="w-full" required placeholder="Paste your magnet link or infohash" bind:value={torrentinput} on:keydown={entertoadd} />
  {:else}
    <label class="field-label" for="torrentfile">Torrent file</label>
    <input class="file-upload" accept=".torrent,application/x-bittorrent" bind:this={trntfileinput} on:change={(e) => readtrnt(e)} id="torrentfile" name="torrentfile" type="file" />
    <p class="text-xs text-slate-500 mt-2">.torrent files, up to 20 MB.</p>
    {#if trntfilestring}<p class="text-sm text-teal-700 mt-2">Torrent file ready to add.</p>{/if}
  {/if}
  <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mt-5">
    <p class="text-sm text-slate-500">{$dontstart === 'true' ? 'New torrents will start paused.' : 'Downloads start as soon as they are added.'}</p>
    <button type="button" class="primary-button px-6 shrink-0" on:click={addfunc}>Add torrent</button>
  </div>
</section>
<div class="shortcut-grid">
  <button type="button" class="action-tile" on:click={() => slocation.goto('/torrents')}>
    <svg aria-hidden="true" class="h-6 w-6" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path stroke-linecap="round" stroke-linejoin="round" d="M7 16V4m0 0L3 8m4-4l4 4m6 0v12m0 0l4-4m-4 4l-4-4" /></svg>
    <span>Torrents</span><small>Follow progress and browse files.</small>
  </button>
  <button type="button" class="action-tile" on:click={() => slocation.goto('/settings')}>
    <svg aria-hidden="true" class="h-6 w-6" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path stroke-linecap="round" stroke-linejoin="round" d="M4 7h16M4 17h16M8 4v6m8 4v6" /></svg>
    <span>Settings</span><small>Preferences and account details.</small>
  </button>
  {#if $isAdmin}
  <button type="button" class="action-tile" on:click={() => slocation.goto('/users')}>
    <svg aria-hidden="true" class="h-6 w-6" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path stroke-linecap="round" stroke-linejoin="round" d="M16 21v-2a4 4 0 00-4-4H6a4 4 0 00-4 4v2M16 3a4 4 0 010 8M22 21v-2a4 4 0 00-3-3.87M13 7a4 4 0 11-8 0 4 4 0 018 0z" /></svg>
    <span>Users</span><small>Accounts and access permissions.</small>
  </button>
  <button type="button" class="action-tile" on:click={() => slocation.goto('/stats')}>
    <svg aria-hidden="true" class="h-6 w-6" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path stroke-linecap="round" stroke-linejoin="round" d="M4 19h16M7 15V9m5 6V5m5 10v-4" /></svg>
    <span>System</span><small>Server health and client status.</small>
  </button>
  {/if}
</div>

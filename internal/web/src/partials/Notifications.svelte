<script lang="ts">
  import slocation from 'slocation';
  import { resplist } from './core';
</script>

<div class="mx-auto max-w-3xl">
  {#if $resplist?.has === true}
    <button
      type="button"
      class="w-full my-2 flex justify-center py-2 px-4 border border-transparent text-sm font-medium rounded-xl text-slate-900 bg-slate-100 focus:outline-none control"
      on:click={() => {
        resplist.set({ has: false, data: [] });
      }}>
      Clear All
    </button>
    {#each $resplist?.data as resp}
      <button
        type="button"
        class="surface text-slate-700 text-left p-5 mb-3 w-full control"
        disabled={!resp?.infohash}
        on:click={() => {
          if (typeof resp?.infohash === 'string' && resp?.infohash.length > 0) {
            slocation.goto(`/torrent/${resp?.infohash}`);
          }
        }}>
        <div class="break-all mx-1 mb-1 font-bold">
          {resp?.message}
        </div>
        <div class="text-slate-600 flex justify-between text-sm font-medium tabular-nums">
          <div class="break-all mx-1">
            {resp?.type}
            {resp?.state}
            {resp?.infohash ? `( ${resp?.infohash} )` : ''}
          </div>
        </div>
      </button>
    {/each}
  {:else}
    <p class="empty-state">No Notifications</p>
  {/if}
</div>

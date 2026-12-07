<script lang="ts">
  import { Send, fileviewpath, fileviewinfohash, fsfileinfo, fileType, socket, fileSize, encodePathSegments } from './core';
  import slocation from 'slocation';
  import { onDestroy, onMount } from 'svelte';

  let stream = false;
  let ft = 'unknown';

  onMount(() => {
    if (socket == null || socket == undefined || socket?.readyState === WebSocket.CLOSED) {
      slocation.goto('/');
    }
    Send({
      command: 'getfsfileinfo',
      data1: $fileviewinfohash,
      data2: $fileviewpath
    });
    ft = fileType($fileviewpath);
  });

  onDestroy(() => {
    document.title = 'exatorrent';
  });
</script>

<svelte:head>
  <title>{$fsfileinfo?.name}</title>
</svelte:head>

<div class="mx-auto max-w-3xl">
  <nav class="file-toolbar" aria-label="File navigation">
    <button
      type="button"
      aria-label="Go back"
      class="flex-shrink-0 focus:outline-none bg-slate-100 m-2 px-3 rounded-xl control"
      on:click={() => {
        history.length > 2 ? history.back() : slocation.goto('/');
      }}>
      <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 text-slate-700" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 19l-7-7m0 0l7-7m-7 7h18" />
      </svg>
    </button>

    <button
      type="button"
      aria-label="Go to home"
      class="brand"
      on:click={() => {
        slocation.goto('/');
      }}>
      <span>exatorrent</span>
    </button>

  </nav>

  <section class="surface file-details">
  <div class="flex justify-center mb-5">
    <!-- svelte-ignore a11y-media-has-caption -->
    {#if ft === 'video'}
      <video aria-label={`Preview ${$fsfileinfo?.name}`} controls src="/api/{stream ? 'stream' : 'torrent'}/{$fileviewinfohash}/{encodePathSegments($fileviewpath)}"></video>
    {:else if ft === 'audio'}
      <audio aria-label={`Preview ${$fsfileinfo?.name}`} controls src="/api/{stream ? 'stream' : 'torrent'}/{$fileviewinfohash}/{encodePathSegments($fileviewpath)}"></audio>
    {/if}
  </div>

  <h1 class="text-center">{$fsfileinfo?.name || $fileviewpath}</h1>
  <p class="text-center text-slate-500 font-sans truncate">({fileSize($fsfileinfo?.size)})</p>

  <div class="toggle-row">
    <label for="stream-api-toggle" class="col-span-3 appearance-none w-full flex-grow px-3 py-2 border-none text-slate-600 mx-1 min-w-0">Stream while downloading</label>
    <div class="flex items-center justify-end w-full my-2 mr-2">
      <label for="stream-api-toggle" class="flex items-center cursor-pointer mx-1">
        <div class="relative">
          <input id="stream-api-toggle" type="checkbox" class="rounded text-teal-700 bg-slate-100 form-checkbox mx-1" bind:checked={stream} />
        </div>
      </label>
    </div>
  </div>

  {#if ft === 'video' || ft === 'audio'}
    <a class="bg-amber-100 w-full my-2 flex justify-center py-2 px-4 border border-transparent text-sm font-medium rounded-xl focus:outline-none text-amber-900" href="vlc://{location.origin}/api/{stream ? 'stream' : 'torrent'}/{$fileviewinfohash}/{encodePathSegments($fileviewpath)}?token={localStorage.getItem('exasession')}" target="_blank" rel="noopener noreferrer">
      Play in VLC
    </a>

    <a class="flex md:hidden bg-slate-100 w-full my-2 justify-center py-2 px-4 border border-transparent text-sm font-medium rounded-xl text-slate-900 focus:outline-none control" href="intent://{location.host}/api/{stream ? 'stream' : 'torrent'}/{$fileviewinfohash}/{encodePathSegments($fileviewpath)}?token={localStorage.getItem('exasession')}#Intent;type=video/any;package=is.xyz.mpv;scheme={location.protocol.slice(0, -1)};end;" target="_blank" rel="noopener noreferrer">
      Play in MPV
    </a>
  {/if}

  <input type="text" aria-label="Direct file URL" class="bg-slate-100 rounded-xl w-full my-2 py-2 px-4 text-sm text-slate-600 truncate" readonly value="{location.origin}/api/{stream ? 'stream' : 'torrent'}/{$fileviewinfohash}/{encodePathSegments($fileviewpath)}" />

  <a href="{location.origin}/api/{stream ? 'stream' : 'torrent'}/{$fileviewinfohash}/{encodePathSegments($fileviewpath)}?token={localStorage.getItem('exasession')}" target="_blank" rel="noopener noreferrer" download class="primary-button w-full my-3 flex justify-center py-2 px-4 text-sm">
    Download file
  </a>
  </section>
</div>

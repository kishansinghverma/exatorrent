<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { Send, adminmode, torrentstats, isAdmin, usersfortorrent, torctime, torrentinfo, fileSize, fsdirinfo, torrentfiles, fileviewpath, fileviewinfohash, istrntlocked, encodePathSegments, syncjobs } from './core';
  import slocation from 'slocation';
  import TorrentCard from './TorrentCard.svelte';
  import type { DlObject, SyncJob } from './core';
  import ProgStat from './ProgStat.svelte';
  import { toast } from 'svelte-sonner';

  onMount(() => {
    torrentinfo.set({} as DlObject);
    Send({ command: 'listtorrentinfo', data1: infohash });
    Send({ command: 'gettorrentinfo', data1: infohash });
    Send({ command: 'istorrentlocked', data1: infohash });
    Send({ command: 'getsyncjobs' });
  });

  onDestroy(() => {
    Send({ command: 'stopstream' });
    document.title = 'exatorrent';
  });

  let infohash = $slocation.pathname?.split('/').reverse()[0];
  let fileProgressOpen = false;
  let browseFilesOpen = false;
  let trntStatsOpen = false;
  let trntUsersOpen = false;
  let miscOpen = false;
  let firsttimetis = true;
  let trackerfilestring = '';
  let trckrfileinput: HTMLInputElement;

  let readtracker = (e: Event) => {
    trackerfilestring = '';
    let f = (e.target as HTMLInputElement).files[0];
    if (f.size > 20971520) {
      toast.error('Error: Maximum Tracker File Size is 20MB');
      return;
    }
    let reader = new FileReader();
    reader.onload = (e) => {
      trackerfilestring = btoa(e.target.result as string);
      Send({
        command: 'addtrackerstotorrent',
        data1: infohash,
        data2: trackerfilestring,
        ...($adminmode === true && { aop: 1 })
      });
    };
    reader.readAsBinaryString(f);
    (e.target as HTMLInputElement).value = null;
  };

  let fileProgressaction = () => {
    if (fileProgressOpen === false) {
      Send({
        command: 'gettorrentfiles',
        data1: infohash
      });
      fileProgressOpen = true;
    } else {
      fileProgressOpen = false;
    }
  };

  let browseFilesaction = () => {
    if (browseFilesOpen === false) {
      Send({
        command: 'getfsdirinfo',
        data1: infohash
      });
      browseFilesOpen = true;
    } else {
      browseFilesOpen = false;
    }
  };

  let trntStatsaction = () => {
    if (trntStatsOpen === false) {
      Send({
        command: 'gettorrentstats',
        data1: infohash
      });
      trntStatsOpen = true;
    } else {
      trntStatsOpen = false;
    }
  };

  let uwottaction = () => {
    if (trntUsersOpen === false) {
      Send({
        command: 'listusersfortorrent',
        data1: infohash,
        aop: 1
      });
      trntUsersOpen = true;
    } else {
      trntUsersOpen = false;
    }
  };

  let miscaction = () => {
    miscOpen = !miscOpen;
    if (firsttimetis === true) {
      Send({
        command: 'gettorrentinfostat',
        data1: infohash
      });
      firsttimetis = false;
    }
  };

  const syncPct = (job: SyncJob) => (job.totalbytes > 0 ? Math.min(100, Math.max(0, (job.bytessent / job.totalbytes) * 100)) : job.state === 'completed' ? 100 : 0);

  const syncStateLabel = (state: string) =>
    state === 'waiting' ? 'Queued (waiting for download)' : state === 'queued' ? 'Queued' : state === 'uploading' ? 'Syncing' : state === 'completed' ? 'Synced' : state === 'canceled' ? 'Canceled' : state === 'error' ? 'Failed' : state;

  $: torrentComplete = ($torrentinfo?.length ?? 0) > 0 && ($torrentinfo?.bytesmissing ?? 0) === 0 && ($torrentinfo?.bytescompleted ?? 0) >= ($torrentinfo?.length ?? 0);
  $: torrentSyncJobs = Object.values($syncjobs).filter((job) => job.infohash === infohash);
  $: torrentSyncFileJobs = torrentSyncJobs.filter((job) => job.path !== '');
  $: torrentWaitingJob = torrentSyncJobs.find((job) => job.path === '' && job.state === 'waiting');
  $: torrentSyncUploading = torrentSyncJobs.some((job) => job.state === 'queued' || job.state === 'uploading');
  $: torrentSyncWaiting = torrentSyncJobs.some((job) => job.state === 'waiting');
  $: torrentSyncActive = torrentSyncUploading || torrentSyncWaiting;
  $: torrentSyncCanStart = $torrentinfo?.state === 'active' || $torrentinfo?.state === 'inactive' || $torrentinfo?.state === 'loading';
  $: torrentSyncSent = torrentSyncFileJobs.reduce((acc, job) => acc + (job.bytessent ?? 0), 0);
  $: torrentSyncTotal = torrentSyncFileJobs.reduce((acc, job) => acc + (job.totalbytes ?? 0), 0);
  $: torrentSyncSpeed = torrentSyncFileJobs.reduce((acc, job) => acc + (job.state === 'uploading' ? job.speedbps ?? 0 : 0), 0);
  $: torrentSyncPct = torrentSyncTotal > 0 ? Math.min(100, Math.max(0, (torrentSyncSent / torrentSyncTotal) * 100)) : 0;
</script>

<svelte:head>
  <title>{$torrentinfo?.name} ({$torrentinfo?.infohash})</title>
</svelte:head>

<div class="mx-auto max-w-3xl">
  <TorrentCard state={$torrentinfo?.state} name={$torrentinfo?.name} infohash={$torrentinfo?.infohash} bytescompleted={$torrentinfo?.bytescompleted} bytesmissing={$torrentinfo?.bytesmissing} length={$torrentinfo?.length} queued={$torrentinfo?.queued} seeding={$torrentinfo?.seeding} downloadrate={$torrentinfo?.downloadrate} locked={$istrntlocked} isTorrentPage={true} />

  <div class="bg-white grid grid-flow-col text-slate-900 p-2 surface mb-4">
    {#if $adminmode === false}
      <div class="text-center">
        <button
          type="button"
          class="archive-action"
          on:click={() => {
            Send({
              command: 'abandontorrent',
              data1: infohash
            });
            slocation.goto('/');
          }}>
          <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 mx-auto" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <circle cx="12" cy="12" r="9" stroke-width="2" />
            <path stroke-linecap="round" stroke-width="2" d="m5.6 5.6 12.8 12.8" />
          </svg>
          <p class="text-slate-500 text-sm font-normal">Abandon</p>
        </button>
      </div>
    {/if}

    <div class="text-center">
      <a href="/api/torrent/{infohash}/?dl=tar" target="_blank" rel="noopener noreferrer" download class="archive-action">

          <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 mx-auto" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 8h14M5 8a2 2 0 110-4h14a2 2 0 110 4M5 8v10a2 2 0 002 2h10a2 2 0 002-2V8m-9 4h4" />
          </svg>
          <p class="text-slate-500 text-sm">Tar</p>

      </a>
    </div>

    <div class="text-center">
      <a href="/api/torrent/{infohash}/?dl=zip" target="_blank" rel="noopener noreferrer" download class="archive-action">

          <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 mx-auto" viewBox="0 0 20 20" fill="currentColor">
            <path d="M4 3a2 2 0 100 4h12a2 2 0 100-4H4z" />
            <path fill-rule="evenodd" d="M3 8h14v7a2 2 0 01-2 2H5a2 2 0 01-2-2V8zm5 3a1 1 0 011-1h2a1 1 0 110 2H9a1 1 0 01-1-1z" clip-rule="evenodd" />
          </svg>
          <p class="text-slate-500 text-sm">Zip</p>

      </a>
    </div>

    <div class="text-center">
      <button
        type="button"
        disabled={!torrentSyncCanStart && !torrentSyncActive}
        aria-label={torrentSyncUploading ? `Cancel FileJump upload for ${$torrentinfo?.name ?? infohash}` : torrentSyncWaiting ? `Cancel queued FileJump upload for ${$torrentinfo?.name ?? infohash}` : torrentComplete ? 'Upload completed files to FileJump' : 'Queue FileJump upload (starts when download finishes)'}
        title={torrentSyncUploading ? 'Cancel FileJump upload' : torrentSyncWaiting ? 'Cancel queued FileJump upload' : torrentComplete ? 'Upload to FileJump' : 'Queue upload — starts automatically when download finishes'}
        class="archive-action disabled:opacity-40"
        on:click={() => {
          if (torrentSyncActive) {
            Send({ command: 'cancelsync', data1: infohash });
          } else {
            Send({ command: 'syncfilejump', data1: infohash });
          }
        }}>
        {#if torrentSyncUploading}
          <svg class="animate-spin h-5 w-5 mx-auto text-teal-700" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
          </svg>
          <p class="text-teal-700 text-sm">Syncing</p>
        {:else if torrentSyncWaiting}
          <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 mx-auto text-teal-700" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
          <p class="text-teal-700 text-sm">Queued Upload</p>
        {:else if torrentComplete}
          <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 mx-auto" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 16a4 4 0 01-.88-7.903A5 5 0 1115.9 6L16 6a5 5 0 011 9.9M15 13l-3-3m0 0l-3 3m3-3v12" />
          </svg>
          <p class="text-slate-500 text-sm">Upload</p>
        {:else}
          <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 mx-auto" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
          <p class="text-slate-500 text-sm">Queue Upload</p>
        {/if}
      </button>
    </div>
  </div>

  {#if torrentWaitingJob && torrentSyncFileJobs.length === 0}
    <div class="bg-white text-slate-900 p-4 surface mb-4 text-xs font-medium text-teal-700">
      FileJump upload queued — will start automatically when download completes.
    </div>
  {:else if torrentSyncFileJobs.length > 0}
    <div class="bg-white text-slate-900 p-4 surface mb-4 space-y-2">
      <div class="flex flex-wrap justify-between items-center gap-2 text-xs font-medium text-slate-600 tabular-nums">
        <span class="font-semibold text-slate-800">
          FileJump Sync ({torrentSyncFileJobs.filter((j) => j.state === 'completed').length}/{torrentSyncFileJobs.length} file{torrentSyncFileJobs.length === 1 ? '' : 's'})
        </span>
        <div class="flex items-center gap-3">
          <span>{torrentSyncPct.toLocaleString('en-US', { maximumFractionDigits: 2, minimumFractionDigits: 2 })} %</span>
          {#if torrentSyncUploading}
            <span>↑ {fileSize(torrentSyncSpeed)}/s</span>
          {/if}
        </div>
      </div>
      <div class="progress-track" role="progressbar" aria-label="Torrent FileJump sync progress" aria-valuemin="0" aria-valuemax="100" aria-valuenow={torrentSyncPct}>
        <div class="progress-fill" style="width:{torrentSyncPct}%"></div>
      </div>
      <div class="text-xs text-slate-500 tabular-nums">{fileSize(torrentSyncSent)} / {fileSize(torrentSyncTotal)}</div>
    </div>
  {/if}

  {#if $torrentinfo?.state === 'active' || $torrentinfo?.state === 'inactive'}
    <div class="bg-white grid grid-flow-row text-slate-900 p-2 focus:outline-none focus:appearance-none active:appearance-none focus-within:appearance-none noHL surface section-card mb-4">
      <div class="flex items-center justify-between flex-wrap py-1 px-3">
        <button type="button" class="w-0 flex-1 flex items-center text-left" aria-expanded={fileProgressOpen} on:click={fileProgressaction}>
          <p class="ml-3 font-semibold truncate">File Progress</p>
        </button>

        {#if fileProgressOpen === true}
          <button
            type="button"
            aria-label="Refresh File Progress"
            class="flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 noHL control"
            on:click={() => {
              Send({
                command: 'gettorrentfiles',
                data1: infohash
              });
            }}>
            <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
            </svg>
          </button>
        {/if}

        <button type="button" aria-label={`${fileProgressOpen ? 'Collapse' : 'Expand'} File Progress`} aria-expanded={fileProgressOpen} class="-mr-1 flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 mx-1 noHL control" on:click={fileProgressaction}>
          {#if fileProgressOpen === true}
            <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 15l7-7 7 7" />
            </svg>
          {:else}
            <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
            </svg>
          {/if}
        </button>
      </div>

      <div class="flex flex-col">
        {#if fileProgressOpen === true}
          {#each $torrentfiles as file (file.path)}
            {@const fileComplete = file.length > 0 && file.bytescompleted >= file.length}
            {@const syncJob = $syncjobs[`${infohash}|${file.path}`]}
            {@const isUploading = syncJob?.state === 'queued' || syncJob?.state === 'uploading'}
            {@const isWaiting = syncJob?.state === 'waiting'}
            {@const isSyncing = isUploading || isWaiting}
            <div class="text-slate-700 bg-slate-100 px-3 py-3 rounded-xl w-full my-1">
              <div class="file-progress-row">
                <button
                  type="button"
                  class="w-0 flex-1 flex text-left"
                  on:click={() => {
                    fileviewpath.set(file?.path);
                    fileviewinfohash.set(infohash);
                    slocation.goto('/file');
                  }}>
                  <p class="font-semibold truncate">
                    {file?.displaypath}
                  </p>
                </button>

                {#if file?.priority === 1}
                  <button
                    type="button"
                    aria-label={`Pause ${file.displaypath}`}
                    class="-mr-1 flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 mx-1 control"
                    on:click={() => {
                      Send({
                        command: 'stopfile',
                        data1: infohash,
                        data2: file?.path,
                        ...($adminmode === true && {
                          aop: 1
                        })
                      });
                      setTimeout(() => {
                        Send({
                          command: 'gettorrentfiles',
                          data1: infohash
                        });
                      }, 1000);
                    }}>
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 9v6m4-6v6m7-3a9 9 0 11-18 0 9 9 0 0118 0z" />
                    </svg>
                  </button>
                {:else if file?.priority === 0}
                  <button
                    type="button"
                    aria-label={`Start ${file.displaypath}`}
                    class="-mr-1 flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 mx-1 control"
                    on:click={() => {
                      Send({
                        command: 'startfile',
                        data1: infohash,
                        data2: file?.path,
                        ...($adminmode === true && {
                          aop: 1
                        })
                      });
                      setTimeout(() => {
                        Send({
                          command: 'gettorrentfiles',
                          data1: infohash
                        });
                      }, 1000);
                    }}>
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M14.752 11.168l-3.197-2.132A1 1 0 0010 9.87v4.263a1 1 0 001.555.832l3.197-2.132a1 1 0 000-1.664z" />
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                    </svg>
                  </button>
                {/if}

                <button
                  type="button"
                  disabled={file.length <= 0 && !isSyncing}
                  aria-label={isUploading ? `Cancel FileJump upload for ${file.displaypath}` : isWaiting ? `Cancel queued upload for ${file.displaypath}` : fileComplete ? `Upload ${file.displaypath} to FileJump` : `Queue upload for ${file.displaypath} (starts when complete)`}
                  title={isUploading ? 'Cancel FileJump upload' : isWaiting ? 'Cancel queued upload' : fileComplete ? 'Upload to FileJump' : 'Queue upload — starts when the file finishes downloading'}
                  class="-mr-1 flex items-center p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 ml-2 noHL control disabled:opacity-40"
                  on:click={() => {
                    if (isSyncing) {
                      Send({ command: 'cancelsync', data1: infohash, data2: file.path });
                    } else {
                      Send({ command: 'syncfilejump', data1: infohash, data2: file.path });
                    }
                  }}>
                  {#if isUploading}
                    <svg class="animate-spin h-6 w-6 text-teal-700" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                      <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
                      <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
                    </svg>
                  {:else if isWaiting}
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 text-teal-700" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
                    </svg>
                  {:else if syncJob?.state === 'completed'}
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 text-emerald-700" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
                    </svg>
                  {:else if fileComplete}
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 16a4 4 0 01-.88-7.903A5 5 0 1115.9 6L16 6a5 5 0 011 9.9M15 13l-3-3m0 0l-3 3m3-3v12" />
                    </svg>
                  {:else}
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
                    </svg>
                  {/if}
                </button>

                {#if fileComplete}
                  <a
                    href={`/api/stream/${infohash}/${encodePathSegments(file.path)}`}
                    download
                    aria-label={`Download ${file.displaypath}`}
                    title="Download file"
                    class="-mr-1 flex items-center p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 ml-2 noHL control">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 3v12m0 0l-4-4m4 4l4-4M5 17v3h14v-3" />
                    </svg>
                  </a>
                {:else}
                  <button
                    type="button"
                    disabled
                    aria-label={`Download ${file.displaypath} (available when complete)`}
                    title="Available when the file is fully downloaded"
                    class="-mr-1 flex items-center p-2 rounded-xl bg-slate-100 flex-shrink-0 ml-2 noHL control">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 3v12m0 0l-4-4m4 4l4-4M5 17v3h14v-3" />
                    </svg>
                  </button>
                {/if}
              </div>

              <ProgStat bytescompleted={file?.bytescompleted} length={file?.length} />

              {#if syncJob}
                {@const pct = syncPct(syncJob)}
                <div class="space-y-1.5 mt-2 pt-2 border-t border-slate-200">
                  <div class="flex flex-wrap justify-between gap-2 text-xs font-medium text-slate-600 tabular-nums">
                    <span>FileJump: {syncStateLabel(syncJob.state)}{syncJob.totalparts > 0 ? ` (${syncJob.partsdone}/${syncJob.totalparts} parts)` : ''}</span>
                    <div class="flex items-center gap-3">
                      <span>{pct.toLocaleString('en-US', { maximumFractionDigits: 2, minimumFractionDigits: 2 })} %</span>
                      {#if syncJob.state === 'uploading' || (syncJob.state === 'completed' && syncJob.speedbps > 0)}
                        <span>↑ {fileSize(syncJob.speedbps)}/s</span>
                      {/if}
                    </div>
                  </div>
                  {#if syncJob.state !== 'waiting'}
                    <div class="progress-track" role="progressbar" aria-label={`FileJump sync progress for ${file.displaypath}`} aria-valuemin="0" aria-valuemax="100" aria-valuenow={pct}>
                      <div class="progress-fill" style="width:{pct}%"></div>
                    </div>
                    <div class="text-xs text-slate-500 tabular-nums flex flex-wrap justify-between gap-2">
                      <span>{fileSize(syncJob.bytessent)} / {fileSize(syncJob.totalbytes)}</span>
                      {#if syncJob.error}
                        <span class="text-rose-700">{syncJob.error}</span>
                      {/if}
                    </div>
                  {/if}
                </div>
              {/if}
            </div>
          {/each}
        {/if}
      </div>
    </div>
  {/if}

  <div class="bg-white grid grid-flow-row text-slate-900 p-2 focus:outline-none noHL surface section-card mb-4">
    <div class="flex items-center justify-between flex-wrap py-1 px-3">
      <button type="button" class="w-0 flex-1 flex items-center text-left" aria-expanded={browseFilesOpen} on:click={browseFilesaction}>
        <p class="ml-3 font-semibold truncate">Browse Files</p>
      </button>

      {#if browseFilesOpen === true}
        <button
          type="button"
          aria-label="Refresh Browse Files"
          class="flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 control"
          on:click={() => {
            Send({
              command: 'getfsdirinfo',
              data1: infohash
            });
          }}>
          <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
          </svg>
        </button>
      {/if}

      <button type="button" aria-label={`${browseFilesOpen ? 'Collapse' : 'Expand'} Browse Files`} aria-expanded={browseFilesOpen} class="-mr-1 flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 mx-1 control" on:click={browseFilesaction}>
        {#if browseFilesOpen === true}
          <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 15l7-7 7 7" />
          </svg>
        {:else}
          <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
          </svg>
        {/if}
      </button>
    </div>

    <div class="flex flex-col">
      {#if browseFilesOpen === true}
        {#each $fsdirinfo as file (file.path)}
          <div class="text-slate-700 bg-slate-50 px-3 py-3 rounded-xl w-full my-1">
            <div class="flex flex-col justify-between flex-wrap py-1">
              <button
                type="button"
                aria-label={`Open ${file?.name}`}
                class="w-full text-left"
                on:click={() => {
                  if (file?.isdir === true) {
                    Send({
                      command: 'getfsdirinfo',
                      data1: infohash,
                      data2: file?.path
                    });
                  } else if (file?.isdir === false) {
                    fileviewpath.set(file?.path);
                    fileviewinfohash.set(infohash);
                    slocation.goto('/file');
                  }
                }}>
                <p class="font-medium break-all text-left">
                  {file?.name}
                </p>
              </button>

              <div class="grid grid-flow-col">
                <p class="py-2 font-normal break-all">
                  {#if file?.isdir === false}{fileSize(file?.size)}{:else}Directory{/if}
                </p>

                <div class="flex flex-row justify-end gap-1 flex-wrap py-1">
                  {#if file?.isdir === true}
                    <a href="/api/torrent/{infohash}/{encodePathSegments(file?.path ?? '')}/?dl=zip" target="_blank" rel="noopener noreferrer" aria-label={`Download ${file?.name} as ZIP`} class="-mr-1 flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 mx-1 noHL control" download>
                        <svg aria-hidden="true" xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 mx-auto" viewBox="0 0 20 20" fill="currentColor">
                          <path d="M4 3a2 2 0 100 4h12a2 2 0 100-4H4z" />
                          <path fill-rule="evenodd" d="M3 8h14v7a2 2 0 01-2 2H5a2 2 0 01-2-2V8zm5 3a1 1 0 011-1h2a1 1 0 110 2H9a1 1 0 01-1-1z" clip-rule="evenodd" />
                        </svg>
                    </a>

                    <a href="/api/torrent/{infohash}/{encodePathSegments(file?.path ?? '')}/?dl=tar" target="_blank" rel="noopener noreferrer" aria-label={`Download ${file?.name} as TAR`} class="-mr-1 flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 mx-1 noHL control" download>
                        <svg aria-hidden="true" xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 mx-auto" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 8h14M5 8a2 2 0 110-4h14a2 2 0 110 4M5 8v10a2 2 0 002 2h10a2 2 0 002-2V8m-9 4h4" />
                        </svg>
                    </a>
                  {/if}

                  {#if $torrentinfo?.state === 'removed'}
                    <button
                      type="button"
                      aria-label={`Delete ${file?.name}`}
                      class="-mr-1 flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 mx-1 noHL control"
                      on:click={() => {
                        Send({
                          command: 'deletefilepath',
                          data1: infohash,
                          data2: file?.path,
                          ...($adminmode === true && {
                            aop: 1
                          })
                        });
                      }}>
                      <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                      </svg>
                    </button>
                  {/if}
                </div>
              </div>
            </div>
          </div>
        {/each}
      {/if}
    </div>
  </div>

  {#if $torrentinfo?.state === 'active' || $torrentinfo?.state === 'inactive' || $torrentinfo?.state === 'loading'}
    <div class="bg-white grid grid-flow-row text-slate-900 p-2 focus:outline-none noHL surface section-card mb-4">
      <div class="flex items-center justify-between flex-wrap py-1 px-3">
        <button type="button" class="w-0 flex-1 flex items-center text-left" aria-expanded={trntStatsOpen} on:click={trntStatsaction}>
          <p class="ml-3 font-semibold truncate">Stats</p>
        </button>

        {#if trntStatsOpen === true}
          <button
            type="button"
            aria-label="Refresh Torrent Stats"
            class="flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 control"
            on:click={() => {
              Send({
                command: 'gettorrentstats',
                data1: infohash
              });
            }}>
            <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
            </svg>
          </button>
        {/if}

        <button type="button" aria-label={`${trntStatsOpen ? 'Collapse' : 'Expand'} Stats`} aria-expanded={trntStatsOpen} class="-mr-1 flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 mx-1 control" on:click={trntStatsaction}>
          {#if trntStatsOpen === true}
            <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 15l7-7 7 7" />
            </svg>
          {:else}
            <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
            </svg>
          {/if}
        </button>
      </div>

      <div class="flex flex-col">
        {#if trntStatsOpen === true}
          <div class="m-1 p-1 break-all">
            Total Peers: {$torrentstats?.TotalPeers}
          </div>
          <div class="m-1 p-1 break-all">
            Pending Peers: {$torrentstats?.PendingPeers}
          </div>
          <div class="m-1 p-1 break-all">
            Active Peers: {$torrentstats?.ActivePeers}
          </div>
          <div class="m-1 p-1 break-all">
            Connected Seeders: {$torrentstats?.ConnectedSeeders}
          </div>
          <div class="m-1 p-1 break-all">
            Half Open Peers: {$torrentstats?.HalfOpenPeers}
          </div>
          <div class="m-1 p-1 break-all">
            Written: {fileSize($torrentstats?.BytesWritten)}
          </div>
          <div class="m-1 p-1 break-all">
            WrittenData: {fileSize($torrentstats?.BytesWrittenData)}
          </div>
          <div class="m-1 p-1 break-all">
            Read: {fileSize($torrentstats?.BytesRead)}
          </div>
          <div class="m-1 p-1 break-all">
            ReadData: {fileSize($torrentstats?.BytesReadData)}
          </div>
          <div class="m-1 p-1 break-all">
            ReadUsefulData: {fileSize($torrentstats?.BytesReadUsefulData)}
          </div>
          <div class="m-1 p-1 break-all">
            Seed Ratio: {($torrentstats?.BytesWrittenData / $torrentstats.BytesReadData).toLocaleString('en-US', {
              maximumFractionDigits: 5,
              minimumFractionDigits: 5
            })}
          </div>

          <div class="m-1 p-1 break-all">
            Chunks Written: {$torrentstats?.ChunksWritten}
          </div>
          <div class="m-1 p-1 break-all">
            Chunks Read: {$torrentstats?.ChunksRead}
          </div>
          <div class="m-1 p-1 break-all">
            Chunks Read Useful: {$torrentstats?.ChunksReadUseful}
          </div>
          <div class="m-1 p-1 break-all">
            Chunks Read Wasted: {$torrentstats?.ChunksReadWasted}
          </div>
          <div class="m-1 p-1 break-all">
            Metadata Chunks Read: {$torrentstats?.MetadataChunksRead}
          </div>
          <div class="m-1 p-1 break-all">
            Piece Dirtied Good: {$torrentstats?.PiecesDirtiedGood}
          </div>
          <div class="m-1 p-1 break-all">
            Piece Dirtied Bad: {$torrentstats?.PiecesDirtiedBad}
          </div>
        {/if}
      </div>
    </div>
  {/if}

  {#if $isAdmin === true}
    <div class="bg-white grid grid-flow-row text-slate-900 p-2 focus:outline-none noHL surface section-card mb-4">
      <div class="flex items-center justify-between flex-wrap py-1 px-3">
        <button type="button" class="w-0 flex-1 flex items-center text-left" aria-expanded={trntUsersOpen} on:click={uwottaction}>
          <p class="ml-3 font-semibold truncate">Users who Own this Torrent</p>
        </button>

        {#if trntUsersOpen === true}
          <button
            type="button"
            aria-label="Refresh Torrent Owners"
            class="flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 control"
            on:click={() => {
              Send({
                command: 'listusersfortorrent',
                data1: infohash,
                aop: 1
              });
            }}>
            <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
            </svg>
          </button>
        {/if}

        <button type="button" aria-label={`${trntUsersOpen ? 'Collapse' : 'Expand'} Torrent Owners`} aria-expanded={trntUsersOpen} class="-mr-1 flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 mx-1 control" on:click={uwottaction}>
          {#if trntUsersOpen === true}
            <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 15l7-7 7 7" />
            </svg>
          {:else}
            <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
            </svg>
          {/if}
        </button>
      </div>

      <div class="flex flex-col">
        {#if trntUsersOpen === true}
          {#each $usersfortorrent as eachuser (eachuser)}
            <div class="text-slate-700 bg-slate-100 px-3 py-3 rounded-xl w-full my-1">
              <div class="flex items-center justify-between flex-wrap py-1">
                <div class="w-0 flex-1 flex">
                  <p class="font-medium break-all">
                    {eachuser}
                  </p>
                </div>

                <button
                  type="button"
                  aria-label={`Remove ${eachuser} from this torrent`}
                  class="-mr-1 flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 mx-1 control"
                  on:click={() => {
                    Send({
                      command: 'abandontorrent',
                      data1: infohash,
                      data2: eachuser,
                      aop: 1
                    });
                  }}>
                  <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                  </svg>
                </button>
              </div>
            </div>
          {/each}
        {/if}
      </div>
    </div>
  {/if}

  <div class="bg-white grid grid-flow-row text-slate-900 p-2 focus:outline-none focus:appearance-none active:appearance-none focus-within:appearance-none noHL surface section-card mb-4">
    <div class="flex items-center justify-between flex-wrap py-1 px-3">
      <button type="button" class="w-0 flex-1 flex items-center text-left" aria-expanded={miscOpen} on:click={miscaction}>
        <p class="ml-3 font-semibold truncate">Misc</p>
      </button>

      {#if miscOpen === true}
        <button
          type="button"
          aria-label="Refresh Torrent Information"
          class="flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 noHL control"
          on:click={() => {
            Send({
              command: 'gettorrentinfostat',
              data1: infohash
            });
          }}>
          <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
          </svg>
        </button>
      {/if}

      <button type="button" aria-label={`${miscOpen ? 'Collapse' : 'Expand'} Misc`} aria-expanded={miscOpen} class="-mr-1 flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 mx-1 noHL control" on:click={miscaction}>
        {#if miscOpen === true}
          <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 15l7-7 7 7" />
          </svg>
        {:else}
          <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
          </svg>
        {/if}
      </button>
    </div>

    <div class="flex flex-col">
      {#if miscOpen === true}
        {#if $torrentinfo?.state === 'active' || $torrentinfo?.state === 'inactive' || $torrentinfo?.state === 'loading'}
          <div class="m-1 p-1 break-all text-center">
            Added at {$torctime.addedat}
          </div>
          <div class="m-1 p-1 break-all text-center">
            {#if $torrentinfo?.state === 'active'}Started At {$torctime.startedat}{/if}
          </div>
          <div class="m-2">
            <label class="field-label" for="tracker-file">Add trackers from a text file</label>
            <input accept=".txt" bind:this={trckrfileinput} on:change={(e) => readtracker(e)} id="tracker-file" name="tracker-file" type="file" class="file-upload" />
          </div>
          <button
            class="m-2 bg-slate-100 py-3 max-w-3xl rounded-xl justify-center control"
            on:click={() => {
              Send({
                command: 'gettorrentmetainfo',
                data1: infohash
              });
            }}>Download Torrent File</button>
        {/if}
        {#if $isAdmin === true && $adminmode === true}
          <button
            class="m-2 bg-slate-100 py-3 max-w-3xl rounded-xl justify-center control"
            on:click={() => {
              Send({
                command: 'changedataload',
                data1: infohash,
                data2: 'upload',
                data3: 'allow',
                aop: 1
              });
            }}>Allow Data Upload</button>
          <button
            class="m-2 bg-slate-100 py-3 max-w-3xl rounded-xl justify-center control"
            on:click={() => {
              Send({
                command: 'changedataload',
                data1: infohash,
                data2: 'upload',
                data3: 'disallow',
                aop: 1
              });
            }}>Disallow Data Upload</button>
          <button
            class="m-2 bg-slate-100 py-3 max-w-3xl rounded-xl justify-center control"
            on:click={() => {
              Send({
                command: 'changedataload',
                data1: infohash,
                data2: 'download',
                data3: 'allow',
                aop: 1
              });
            }}>Allow Data Download</button>
          <button
            class="m-2 bg-slate-100 py-3 max-w-3xl rounded-xl justify-center control"
            on:click={() => {
              Send({
                command: 'changedataload',
                data1: infohash,
                data2: 'download',
                data3: 'disallow',
                aop: 1
              });
            }}>Disallow Data Download</button>
        {/if}
      {/if}
    </div>
  </div>
</div>

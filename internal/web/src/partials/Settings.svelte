<script lang="ts">
  import {
    dontstart,
    Send,
    SignOut,
    socket,
    adminmode,
    isAdmin,
    engconfig,
    fileSize,
    diskstats,
    nooftrackersintrackerdb,
    isPasswordLengthValid,
    minPasswordLength
  } from './core';
  import slocation from 'slocation';
  import { toast } from 'svelte-sonner';

  let ds = false;
  if ($dontstart === 'true') {
    ds = true;
  }

  let toggledontstart = (ds: boolean) => {
    console.log('dontstart changed to', ds);
    ds ? (localStorage.setItem('dontstart', 'true'), ($dontstart = 'true')) : (localStorage.setItem('dontstart', 'false'), ($dontstart = 'false'));
  };

  $: toggledontstart(ds);

  let editmode: boolean = false;
  let newpassword: string = '';

  let diskstatsOpen = false;
  let miscOpen = false;
  let miscfirsttime = true;

  let trdelno: string;
  let srno: string;

  let changepw = () => {
    if (!isPasswordLengthValid(newpassword)) {
      toast.error(`Password must be at least ${minPasswordLength} characters`);
      return;
    }
    Send({
      command: 'updatepw',
      data1: newpassword
    });

    socket?.readyState === WebSocket.OPEN ? socket?.close() : console.log('socket already closed');
    SignOut();
  };

  let engsettingsOpen = false;
  let engsettingsstring = '';
  let maxActiveDownloads = 0;

  let whenengconfigChange = (ec: { maxactivedownloads?: number }) => {
    maxActiveDownloads = Number(ec?.maxactivedownloads ?? 0);
    engsettingsstring = JSON.stringify(ec, null, 2);
  };

  let updateMaxActiveDownloads = (value: number | string) => {
    const parsedValue = Math.max(0, Math.floor(Number(value) || 0));
    maxActiveDownloads = parsedValue;
    try {
      const cfg = engsettingsstring ? JSON.parse(engsettingsstring) : {};
      cfg.maxactivedownloads = parsedValue;
      engsettingsstring = JSON.stringify(cfg, null, 2);
    } catch {
      // Leave JSON textarea intact if the user is mid-edit.
    }
  };

  $: whenengconfigChange($engconfig);

  let diskusageaction = () => {
    if (diskstatsOpen === false) {
      Send({
        command: 'diskusage'
      });
      diskstatsOpen = true;
    } else {
      diskstatsOpen = false;
    }
  };

  let miscsettingsaction = () => {
    miscOpen = !miscOpen;
    if (miscfirsttime === true) {
      Send({
        command: 'nooftrackersintrackerdb',
        aop: 1
      });
    }
  };

  let enginesettingsOpen = () => {
    if (engsettingsOpen === false) {
      Send({
        command: 'getconfig',
        aop: 1
      });
      engsettingsOpen = true;
    } else {
      engsettingsOpen = false;
    }
  };
</script>

<div class="mx-auto max-w-3xl">
  <div
    class="bg-white grid grid-flow-row text-slate-900 p-2 focus:outline-none noHL surface section-card mb-4">
    <div class="flex items-center justify-between flex-wrap py-1 px-3">
      <div class="w-0 flex-1 flex items-center">
        <p class="mx-1 font-semibold truncate">
          Account
          {#if localStorage.getItem('exausertype') === 'admin'} <span
            class="text-xs font-semibold inline-block py-1 px-2 rounded-xl text-slate-600 bg-slate-100 ml-3 last:mr-0 mr-1">admin</span>{/if}
        </p>
      </div>
    </div>

    <div class="flex flex-col">
      <div class="input-group my-2">
        {#if editmode === false}
          <input id="settings-username" name="username" type="text" aria-label="Username"
                 class="bg-slate-100 appearance-none rounded-xl w-full flex-grow px-3 py-2 border-none placeholder-slate-500 text-slate-900 focus:outline-none min-w-0"
                 placeholder={localStorage.getItem('exausername')} disabled />
          <button
            type="button"
            aria-label="Change password"
            class="focus:outline-none"
            on:click={() => {
              editmode = true;
            }}>
            <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 text-slate-500 my-2 mx-2 flex-grow min-w-0" fill="none"
                 viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2"
                    d="M15 7a2 2 0 012 2m4 0a6 6 0 01-7.743 5.743L11 17H9v2H7v2H4a1 1 0 01-1-1v-2.586a1 1 0 01.293-.707l5.964-5.964A6 6 0 1121 9z" />
            </svg>
          </button>
        {:else if editmode === true}
          <input id="password" name="password" type="password" autocomplete="new-password" aria-label="New password"
                 class="bg-slate-100 appearance-none rounded-xl w-full flex-grow px-3 py-2 border-none placeholder-slate-500 text-slate-700 focus:outline-none min-w-0"
                 placeholder="Enter New Password" bind:value={newpassword} />
          <button
            type="button"
            aria-label="Cancel password change"
            class="focus:outline-none"
            on:click={() => {
              editmode = false;
            }}>
            <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 text-rose-700 my-2 mx-2 flex-grow min-w-0" fill="none"
                 viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
          <button type="button" aria-label="Save password" class="focus:outline-none" on:click={changepw}>
            <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 text-emerald-700 my-2 mx-2 flex-grow min-w-0" fill="none"
                 viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
            </svg>
          </button>
        {/if}
      </div>
      <div
        class="toggle-row">
        <label for="dont-start-toggle"
          class="bg-slate-100 col-span-3 appearance-none rounded-xl w-full flex-grow px-3 py-2 border-none text-slate-600 min-w-0">
          Add new torrents paused
        </label>
        <div class="flex items-center justify-end w-full my-2 mr-2">
          <label for="dont-start-toggle" class="flex items-center cursor-pointer">
            <div class="relative">
              <input id="dont-start-toggle" type="checkbox" class="rounded text-teal-700 bg-slate-100 form-checkbox" bind:checked={ds} />
            </div>
          </label>
        </div>
      </div>
      {#if $isAdmin === true}
        <div
          class="toggle-row">
          <label for="admin-mode-toggle"
            class="bg-slate-100 col-span-3 appearance-none w-full flex-grow px-3 py-2 border-none text-slate-600 min-w-0">
            Admin Mode
          </label>
          <div class="flex items-center justify-end w-full my-2 mr-2">
            <label for="admin-mode-toggle" class="flex items-center cursor-pointer">
              <div class="relative">
                <input id="admin-mode-toggle" type="checkbox" class="rounded text-teal-700 bg-slate-100 form-checkbox"
                       bind:checked={$adminmode} />
              </div>
            </label>
          </div>
        </div>
      {/if}
    </div>
  </div>
</div>

<div class="mx-auto max-w-3xl">
  <div
    class="bg-white grid grid-flow-row text-slate-900 p-2 focus:outline-none noHL surface section-card mb-4">
    <div class="flex items-center justify-between flex-wrap py-1 px-3">
        <button type="button" class="w-0 flex-1 flex items-center text-left" aria-expanded={diskstatsOpen} on:click={diskusageaction}>
        <p class="ml-3 font-semibold truncate">Disk Usage</p>
        </button>

      {#if diskstatsOpen === true}
        <button
          type="button"
          aria-label="Refresh Disk Usage"
          class="flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 control"
          on:click={() => {
            Send({
              command: 'diskusage'
            });
          }}>
          <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2"
                  d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
          </svg>
        </button>
      {/if}

      <button type="button" aria-label={`${diskstatsOpen ? 'Collapse' : 'Expand'} Disk Usage`} aria-expanded={diskstatsOpen} class="-mr-1 flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 mx-1 control"
              on:click={diskusageaction}>
        {#if diskstatsOpen === true}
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
      {#if diskstatsOpen === true}
        <div class="m-1 p-1 break-all">
          Total: {fileSize($diskstats?.total)}
        </div>
        <div class="m-1 p-1 break-all">
          Free: {fileSize($diskstats?.free)}
        </div>
        <div class="m-1 p-1 break-all">
          Used: {fileSize($diskstats?.used)} ({$diskstats?.usedPercent} %)
        </div>
      {/if}
    </div>
  </div>
</div>

{#if $isAdmin === true}
  <div class="mx-auto max-w-3xl">
    <div
      class="bg-white grid grid-flow-row text-slate-900 p-2 focus:outline-none noHL surface section-card mb-4">
      <div class="flex items-center justify-between flex-wrap py-1 px-3">
        <button type="button" class="w-0 flex-1 flex items-center text-left" aria-expanded={miscOpen} on:click={miscsettingsaction}>
          <p class="ml-3 font-semibold truncate">Misc Settings</p>
        </button>

        {#if miscOpen === true}
          <button
            type="button"
            aria-label="Refresh Tracker Count"
            class="flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 control"
            on:click={() => {
              Send({
                command: 'nooftrackersintrackerdb',
                aop: 1
              });
            }}>
            <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24"
                 stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2"
                    d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
            </svg>
          </button>
        {/if}

        <button type="button" aria-label={`${miscOpen ? 'Collapse' : 'Expand'} Misc Settings`} aria-expanded={miscOpen} class="-mr-1 flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 mx-1 control"
                on:click={miscsettingsaction}>
          {#if miscOpen === true}
            <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24"
                 stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 15l7-7 7 7" />
            </svg>
          {:else}
            <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24"
                 stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
            </svg>
          {/if}
        </button>
      </div>

      <div class="flex flex-col">
        {#if miscOpen === true}
          <div class="m-1 p-1 break-all">
            Total Number of Trackers in TrackerDB: {$nooftrackersintrackerdb}
          </div>
          <button
            class="m-2 bg-slate-100 py-3 max-w-3xl rounded-xl justify-center control"
            on:click={() => {
              Send({
                command: 'deletetrackersintrackerdb',
                data1: 'all',
                aop: 1
              });
            }}>Delete All Trackers in TrackerDB
          </button>
          <button
            class="m-2 bg-slate-100 py-3 max-w-3xl rounded-xl justify-center control"
            on:click={() => {
              Send({
                command: 'trackerdbrefresh',
                aop: 1
              });
            }}>Refresh TrackerDB
          </button>
          <button
            class="m-2 bg-slate-100 py-3 max-w-3xl rounded-xl justify-center control"
            on:click={() => {
              Send({
                command: 'stoponseedratio',
                aop: 1
              });
            }}>Seed Ratio Check
          </button>
          <div class="flex flex-col mt-1">
            <label class="field-label" for="tracker-delete-count">Number of trackers to remove</label>
            <input id="tracker-delete-count" type="text" inputmode="numeric" aria-label="Number of trackers to delete" bind:value={trdelno} required
                   class="m-1 bg-slate-100 appearance-none rounded-xl max-w-3xl px-3 py-2 border border-slate-300 placeholder-slate-500 text-slate-700 focus:outline-none sm:text-sm mx-1"
                   placeholder="For example, 10" />
            <button
              type="button"
              class="m-1 bg-slate-100 py-3 max-w-3xl rounded-xl justify-center noHL control"
              on:click={() => {
                Send({
                  command: 'deletetrackersintrackerdb',
                  data1: trdelno,
                  aop: 1
                });
              }}>
              Delete Trackers
            </button>
          </div>
          <div class="flex flex-col mt-3">
            <label class="field-label" for="seed-ratio-threshold">Seed ratio threshold</label>
            <input id="seed-ratio-threshold" type="text" inputmode="decimal" aria-label="Seed ratio threshold" bind:value={srno} required
                   class="mt-3 bg-slate-100 appearance-none rounded-xl max-w-3xl px-3 py-2 border border-slate-300 placeholder-slate-500 text-slate-700 focus:outline-none sm:text-sm mx-1"
                   placeholder="For example, 2.0" />
            <button
              type="button"
              class="m-1 bg-slate-100 py-3 max-w-3xl rounded-xl justify-center noHL control"
              on:click={() => {
                Send({
                  command: 'stoponseedratio',
                  data1: srno,
                  aop: 1
                });
              }}>
              Stop Torrents
            </button>
          </div>
        {/if}
      </div>
    </div>
  </div>

  <div class="mx-auto max-w-3xl">
    <div
      class="bg-white grid grid-flow-row text-slate-900 p-2 focus:outline-none noHL surface section-card mb-4">
      <div class="flex items-center justify-between flex-wrap py-1 px-3">
        <button type="button" class="w-0 flex-1 flex items-center text-left" aria-expanded={engsettingsOpen} on:click={enginesettingsOpen}>
          <p class="ml-3 font-semibold truncate">Engine Settings</p>
        </button>

        {#if engsettingsOpen === true}
          <button
            class="bg-teal-700 p-2 rounded-xl focus:outline-none flex-shrink-0 mx-1 text-white primary-button"
            type="button"
            aria-label="Update Engine Settings"
            on:click={() => {
              if (engsettingsstring?.length === 0) {
                toast.error('Empty Config!');
              } else {
                let b64config = window.btoa(engsettingsstring);
                Send({
                  command: 'updateconfig',
                  data1: b64config,
                  aop: 1
                });
              }
            }}>Update
          </button>
          <button
            type="button"
            aria-label="Load Engine Settings"
            class="flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 mx-1 control"
            on:click={() => {
              Send({
                command: 'getconfig',
                aop: 1
              });
            }}>
            <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24"
                 stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2"
                    d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
            </svg>
          </button>
        {/if}

        <button type="button" aria-label={`${engsettingsOpen ? 'Collapse' : 'Expand'} Engine Settings`} aria-expanded={engsettingsOpen} class="-mr-1 flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 mx-1 control"
                on:click={enginesettingsOpen}>
          {#if engsettingsOpen === true}
            <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24"
                 stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 15l7-7 7 7" />
            </svg>
          {:else}
            <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24"
                 stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
            </svg>
          {/if}
        </button>
      </div>

      <div class="flex flex-col gap-1">
        {#if engsettingsOpen === true && $engconfig != null}
          <div class="p-3 rounded-xl bg-slate-50 border border-slate-200 mb-2">
            <label class="block text-sm font-medium text-slate-700 mb-1" for="max-active-downloads">
              Max Active Downloads
            </label>
            <input
              id="max-active-downloads"
              type="number"
              min="0"
              step="1"
              class="form-input bg-white border border-slate-300 text-slate-900 rounded-xl w-32"
              bind:value={maxActiveDownloads}
              on:input={() => updateMaxActiveDownloads(maxActiveDownloads)} />
            <p class="text-xs text-slate-500 mt-1">
              0 = unlimited. Extra torrents queue automatically and start once active downloads finish.
            </p>
          </div>
          <textarea
            aria-label="Engine settings JSON"
            class="form-textarea bg-slate-50 border-1 border-slate-300 max-w-3xl text-slate-900 resize-y appearance-none min-h-64 rounded-xl"
            bind:value={engsettingsstring}></textarea>
        {/if}
      </div>
    </div>
  </div>
{/if}

<div class="mx-auto max-w-3xl flex items-center mt-2">
  <button
    type="button"
    class="w-full my-2 flex justify-center py-3 px-4 border border-transparent text-sm font-medium rounded-xl text-slate-900 bg-white focus:outline-none"
    on:click={() => {
      slocation.goto('/about');
    }}>About exatorrent
  </button>
</div>

<script lang="ts">
  import { Send, userconnlist, userlist, isAdmin, isPasswordLengthValid, minPasswordLength } from './core';
  import slocation from 'slocation';
  import { onMount } from 'svelte';
  import { toast } from 'svelte-sonner';
  import Useredit from './Useredit.svelte';

  onMount(() => {
    if ($isAdmin === false) {
      slocation.goto('/');
    }
  });

  let userconnlistOpen = false;
  let manageUsersOpen = false;
  let addUserOpen = false;
  let newusername = '';
  let newpassword = '';
  let newusertype: 'user' | 'disabled' | 'admin' = 'user';
  let pwbox: HTMLInputElement;
  let pwvisible = false;

  let toggleinput = () => {
    pwvisible = !pwvisible;
    pwbox.type = pwvisible ? 'text' : 'password';
  };

  let addUser = () => {
    if (!isPasswordLengthValid(newpassword)) {
      toast.error(`Password must be at least ${minPasswordLength} characters`);
      return;
    }
    Send({
      command: 'adduser',
      data1: newusername,
      data2: newpassword,
      data3: newusertype,
      aop: 1
    });
  };

  let typenotostring = (t: number): 'user' | 'disabled' | 'admin' => {
    switch (t) {
      case 0:
        return 'user';
      case 1:
        return 'admin';
      case -1:
        return 'disabled';
    }
  };

  let userconnlistaction = () => {
    if (userconnlistOpen === false) {
      Send({
        command: 'listuserconns',
        aop: 1
      });
      userconnlistOpen = true;
    } else {
      userconnlistOpen = false;
    }
  };

  let manageUsersaction = () => {
    if (manageUsersOpen === false) {
      Send({
        command: 'getusers',
        aop: 1
      });
      manageUsersOpen = true;
    } else {
      manageUsersOpen = false;
    }
  };

  let useraddaction = () => {
    if (addUserOpen === false) {
      addUserOpen = true;
    } else {
      addUserOpen = false;
    }
  };
</script>

<div class="mx-auto max-w-3xl">
  <div class="bg-white grid grid-flow-row text-slate-900 p-2 focus:outline-none noHL surface section-card mb-4">
    <div class="flex items-center justify-between flex-wrap py-1 px-3">
      <button type="button" class="w-0 flex-1 flex items-center text-left" aria-expanded={userconnlistOpen} on:click={userconnlistaction}>
        <p class="ml-3 font-semibold truncate">User Connections</p>
      </button>

      {#if userconnlistOpen === true}
        <button
          type="button"
          aria-label="Refresh User Connections"
          class="flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 control"
          on:click={() => {
            Send({
              command: 'listuserconns',
              aop: 1
            });
          }}>
          <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
          </svg>
        </button>
      {/if}

      <button type="button" aria-label={`${userconnlistOpen ? 'Collapse' : 'Expand'} User Connections`} aria-expanded={userconnlistOpen} class="-mr-1 flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 mx-1 control" on:click={userconnlistaction}>
        {#if userconnlistOpen === true}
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
      {#if userconnlistOpen === true}
        {#each $userconnlist as eachuser (eachuser?.username)}
          <div class="text-slate-700 bg-slate-50 px-1 py-3 rounded-xl w-full my-1">
            <div>
              <div class="flex items-center justify-between flex-wrap py-1 mr-1">
                <div class="w-0 flex-1 flex">
                  <p class="font-medium break-all mx-1">
                    {eachuser?.username}
                    {#if eachuser?.isadmin === true}(admin){/if}
                  </p>
                </div>

                <button
                  type="button"
                  aria-label={`Disconnect ${eachuser?.username}`}
                  class="-mr-1 flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 mx-1 control"
                  on:click={() => {
                    Send({
                      command: 'kickuser',
                      data1: eachuser?.username,
                      aop: 1
                    });
                  }}>
                  <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                  </svg>
                </button>
              </div>
            </div>
            <p class="text-sm font-normal truncate mx-1">
              Connected at {new Date(eachuser?.contime)?.toLocaleString()}
            </p>
          </div>
        {/each}
      {/if}
    </div>
  </div>
</div>

<div class="mx-auto max-w-3xl">
  <div class="bg-white grid grid-flow-row text-slate-900 p-2 focus:outline-none noHL surface section-card mb-4">
    <div class="flex items-center justify-between flex-wrap py-1 px-3">
      <button type="button" class="w-0 flex-1 flex items-center text-left" aria-expanded={manageUsersOpen} on:click={manageUsersaction}>
        <p class="ml-3 font-semibold truncate">Manage Users</p>
      </button>

      {#if manageUsersOpen === true}
        <button
          type="button"
          aria-label="Refresh User List"
          class="flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 control"
          on:click={() => {
            Send({
              command: 'getusers',
              aop: 1
            });
          }}>
          <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
          </svg>
        </button>
      {/if}

      <button type="button" aria-label={`${manageUsersOpen ? 'Collapse' : 'Expand'} Manage Users`} aria-expanded={manageUsersOpen} class="-mr-1 flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 mx-1 control" on:click={manageUsersaction}>
        {#if manageUsersOpen === true}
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
      {#if manageUsersOpen === true}
        {#each $userlist as eachuser (eachuser?.Username)}
          <Useredit username={eachuser?.Username} selected={typenotostring(eachuser?.UserType)} timestring={new Date(eachuser?.CreatedAt)?.toLocaleString()} />
        {/each}
      {/if}
    </div>
  </div>
</div>

<div class="mx-auto max-w-3xl">
  <div class="bg-white grid grid-flow-row text-slate-900 p-2 focus:outline-none noHL surface section-card mb-4">
    <div class="flex items-center justify-between flex-wrap py-1 px-3">
      <button type="button" class="w-0 flex-1 flex items-center text-left" aria-expanded={addUserOpen} on:click={useraddaction}>
        <p class="ml-3 font-semibold truncate">Add User</p>
      </button>

      <button type="button" aria-label={`${addUserOpen ? 'Collapse' : 'Expand'} Add User`} aria-expanded={addUserOpen} class="-mr-1 flex p-2 rounded-xl bg-slate-100 focus:outline-none flex-shrink-0 mx-1 control" on:click={useraddaction}>
        {#if addUserOpen === true}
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
      {#if addUserOpen === true}
        <div class="mt-2">
          <label for="username" class="field-label">Username</label>

          <input id="username" name="email" type="text" bind:value={newusername} required class="bg-slate-100 appearance-none rounded-xl w-full px-3 py-2 border border-slate-200 placeholder-slate-500 text-slate-700 focus:outline-none" placeholder="Username" />

          <label for="password" class="field-label">Password</label>

          <div class="input-group my-2">
            <input
              id="password"
              name="password"
              type="password"
              autocomplete="new-password"
              bind:value={newpassword}
              bind:this={pwbox}
              required
              class="bg-slate-100 appearance-none rounded-xl w-full flex-grow px-3 py-2 border-none placeholder-slate-500 text-slate-700 focus:outline-none min-w-0"
              placeholder="Password" />
          <button type="button" aria-label={pwvisible ? 'Hide password' : 'Show password'} class="focus:outline-none focus:text-teal-700" on:click={toggleinput}>
              <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 text-slate-500 my-2 mx-2 flex-grow min-w-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                {#if pwvisible}
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    stroke-width="2"
                    d="M13.875 18.825A10.05 10.05 0 0112 19c-4.478 0-8.268-2.943-9.543-7a9.97 9.97 0 011.563-3.029m5.858.908a3 3 0 114.243 4.243M9.878 9.878l4.242 4.242M9.88 9.88l-3.29-3.29m7.532 7.532l3.29 3.29M3 3l3.59 3.59m0 0A9.953 9.953 0 0112 5c4.478 0 8.268 2.943 9.543 7a10.025 10.025 0 01-4.132 5.411m0 0L21 21" />
                {:else}
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                {/if}
              </svg>
            </button>
          </div>

          <label class="field-label" for="new-user-role">Account role</label>
          <select id="new-user-role" aria-label="New user role" class="bg-slate-100 rounded-xl w-full flex-grow px-3 py-2 border-none placeholder-slate-500 text-slate-700 focus:outline-none min-w-0" bind:value={newusertype}>
            <option value="user">User</option>
            <option value="disabled">Disabled</option>
            <option value="admin">Admin</option>
          </select>

          <button type="button" on:click={addUser} class="w-full my-2 py-2 px-4 text-sm font-medium rounded-xl bg-teal-700 outline-none focus:outline-none text-white primary-button">Add User</button>
        </div>
      {/if}
    </div>
  </div>
</div>

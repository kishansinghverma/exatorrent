<script lang="ts">
  // Password box visibility toggle
  import { toast } from 'svelte-sonner';

  let pwvisible = false;
  let pwbox: HTMLInputElement;
  function toggleinput() {
    pwvisible = !pwvisible;
    pwbox.type = pwvisible ? 'text' : 'password';
  }
  // Signing in
  let exausername: string;
  let exapassword: string;
  import { Connect, isPasswordLengthValid } from './core';
  import { onMount } from 'svelte';
  onMount(() => {
    let un = localStorage.getItem('exausername');
    let pw = localStorage.getItem('exapassword');
    if (un != '' && un != undefined && un != null) {
      if (pw != '' && pw != undefined && pw != null) {
        Connect();
      } else {
        return;
      }
    } else {
      return;
    }
  });
  function signIn() {
    if (exausername != '' && exausername != undefined && exausername != null) {
      if (exapassword != '' && exapassword != undefined && exapassword != null) {
        if (!(exausername.length > 5) || !isPasswordLengthValid(exapassword)) {
          toast.error('Invalid Credentials');
          return;
        }
        localStorage.setItem('exausername', exausername);
        localStorage.setItem('exapassword', exapassword);
        Connect(true);
      } else {
        toast.error('Password Field Cannot be Empty');
        return;
      }
    } else {
      toast.error('Username Field Cannot be Empty');
      return;
    }
    return;
  }

</script>
<section class="surface auth-panel">
  <div class="brand mb-6"><span class="brand-mark"><svg aria-hidden="true" class="h-6 w-6" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path stroke-linecap="round" stroke-linejoin="round" d="M7 16V4m0 0L3 8m4-4l4 4m6 0v12m0 0l4-4m-4 4l-4-4" /></svg></span>exatorrent</div>
  <h1 class="hero-title">Welcome back</h1>
  <p class="hero-description">Sign in to manage your torrents.</p>
  <form class="mt-6" on:submit|preventDefault={signIn}>
    <label for="username" class="field-label">Username</label>
    <input id="username" name="username" autocomplete="username" type="text" bind:value={exausername} required class="w-full" placeholder="Enter your username" />
    <label for="password" class="field-label">Password</label>
    <div class="input-group">
      <input id="password" name="password" autocomplete="current-password" type="password" bind:value={exapassword} bind:this={pwbox} required placeholder="Enter your password" />
      <button type="button" aria-label={pwvisible ? 'Hide password' : 'Show password'} on:click={toggleinput}><svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6 text-slate-500 my-2 mx-2 flex-grow min-w-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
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
          </svg></button>
    </div>
    <button type="submit" class="primary-button w-full mt-6">Sign in</button>
  </form>
</section>

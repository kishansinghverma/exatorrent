<script lang="ts">
  import slocation from 'slocation';
  import { isAdmin, isDisConnected, manuallyDisconnected } from './partials/core';

  import Index from './partials/Index.svelte';
  import Notifications from './partials/Notifications.svelte';
  import Signin from './partials/Signin.svelte';
  import Top from './partials/Top.svelte';
  import Torrents from './partials/Torrents.svelte';
  import Disconnect from './partials/Disconnect.svelte';
  import Settings from './partials/Settings.svelte';
  import Torrent from './partials/Torrent.svelte';
  import Stats from './partials/Stats.svelte';
  import Users from './partials/Users.svelte';
  import File from './partials/File.svelte';
  import About from './partials/About.svelte';
  import User from './partials/User.svelte';
  import { Toaster } from 'svelte-sonner';

  const pages: Record<string, [string, string]> = {
    '/': ['Your downloads, organized.', 'Add a torrent, follow its progress, and access your files.'],
    '/torrents': ['Torrents', 'Manage your downloads and the files you share.'],
    '/settings': ['Settings', 'Make exatorrent work the way you want.'],
    '/users': ['Users & access', 'Manage accounts, permissions, and active connections.'],
    '/stats': ['System', 'Keep an eye on your server and torrent client.'],
    '/notifications': ['Activity', 'Updates from your torrents and account.'],
    '/about': ['About exatorrent', 'A simple home for your torrents.']
  };
  $: page = pages[$slocation.pathname] ?? ($slocation.pathname.startsWith('/torrent/') ? ['Torrent details', 'Files, progress, and sharing in one place.'] : $slocation.pathname.startsWith('/user/') ? ['User torrents', 'Torrents linked to this account.'] : null);
</script>

<svelte:head>
  <title>exatorrent</title>
  <meta name="theme-color" content="#f5f7fa" />
  <link rel="icon" href="data:image/svg+xml;utf8,<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 24 24' stroke='mediumslateblue'><path stroke-linecap='round' stroke-linejoin='round' stroke-width='2' d='M7 16V4m0 0L3 8m4-4l4 4m6 0v12m0 0l4-4m-4 4l-4-4' /></svg>" />
</svelte:head>

<a class="skip-link" href="#main-content">Skip to content</a>

{#if $isDisConnected === false && $slocation.pathname !== '/signin' && $slocation.pathname !== '/file'}
  <Top />
{/if}

<main id="main-content" class="app-main" tabindex="-1">
{#if page && !$isDisConnected}
  <div class="page-heading"><h1>{page[0]}</h1><p>{page[1]}</p></div>
{/if}

{#if $manuallyDisconnected || ($isDisConnected === true && $slocation.pathname !== '/signin' && $slocation.pathname !== '/file')}
  <Disconnect />
{:else if $slocation.pathname === '/'}
  <Index />
{:else if $slocation.pathname === '/signin'}
  <Signin />
{:else if $slocation.pathname === '/notifications'}
  <Notifications />
{:else if $slocation.pathname === '/torrents'}
  <Torrents />
{:else if $slocation.pathname === '/settings'}
  <Settings />
{:else if $slocation.pathname === '/file'}
  <File />
{:else if $slocation.pathname === '/stats' && $isAdmin === true}
  <Stats />
{:else if $slocation.pathname === '/users' && $isAdmin === true}
  <Users />
{:else if $slocation.pathname.startsWith('/user/') && $isAdmin === true}
  <User />
{:else if $slocation.pathname.startsWith('/torrent/')}
  <Torrent />
{:else if $slocation.pathname === '/about'}
  <About />
{:else}
  <div class="mx-auto max-w-3xl">
    <p class="text-xl text-center text-rose-700 font-sans">Not Found</p>
  </div>
{/if}

</main>

<Toaster position="top-right" theme="light" richColors />

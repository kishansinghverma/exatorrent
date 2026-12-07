<script lang="ts">
  import { onMount } from 'svelte';
  import { versionstr, versionchecked, Send } from './core';

  onMount(() => {
    if ($versionchecked === false) {
      Send({
        command: 'version'
      });
    }
  });
</script>
<section class="surface max-w-3xl mx-auto p-6 sm:p-8">
  <h2 class="text-xl font-semibold text-slate-900">Open source. Built for your files.</h2>
  <p class="text-slate-600 mt-3 leading-relaxed">exatorrent is a torrent client you can use from your browser. Download, stream, and manage your files from one place.</p>
  <dl class="about-details"><div><dt>Version</dt><dd>{$versionstr || 'Loading…'}</dd></div><div><dt>License</dt><dd>GPLv3</dd></div></dl>
  <a class="control inline-flex px-5" href="https://github.com/varbhat/exatorrent" target="_blank" rel="noopener noreferrer">View source on GitHub <span aria-hidden="true" class="ml-2">↗</span></a>
</section>

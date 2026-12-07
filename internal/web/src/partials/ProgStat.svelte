<script lang="ts">
  import { fileSize } from './core';

  export let bytescompleted: number;
  export let length: number;

  let progress: number;

  $: progress = length ? Math.min(100, Math.max(0, (bytescompleted / length) * 100)) : 0;
</script>

<div class="space-y-2 mt-1">
  <div class="progress-track" role="progressbar" aria-label="File download progress" aria-valuemin="0" aria-valuemax="100" aria-valuenow={progress}>
    <div class="progress-fill" style="width:{progress ? progress : 0}%"></div>
  </div>
  <div class="text-slate-600 flex flex-wrap gap-2 justify-between text-xs font-medium">
    <div class="break-all">
      {fileSize(bytescompleted)} / {fileSize(length)}
    </div>
    <div>
      {progress?.toLocaleString('en-US', {
        maximumFractionDigits: 2,
        minimumFractionDigits: 2
      })} %
    </div>
  </div>
</div>

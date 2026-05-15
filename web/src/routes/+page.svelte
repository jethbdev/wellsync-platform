<script lang="ts">
   	import { toast } from 'svelte-sonner';

</script>
<button onclick={() => {
  toast.success("Success message")
}}>click me</button>
<h1>Welcome to SvelteKit</h1>
<p>Visit <a href="https://svelte.dev/docs/kit">svelte.dev/docs/kit</a> to read the documentation</p>

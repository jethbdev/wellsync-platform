<script lang="ts">
	import ChevronDownIcon from "@lucide/svelte/icons/chevron-down";
	import { Button } from "$lib/components/ui/button/index.js";
	import * as DropdownMenu from "$lib/components/ui/dropdown-menu/index.js";

	type Workspace = { id: string; name: string };
	type Project = { id: string; name: string; workspaceId: string };

	const workspaces: Workspace[] = [
		{ id: "ws-acme", name: "Acme Growth" },
		{ id: "ws-northwind", name: "Northwind Labs" },
	];

	const projects: Project[] = [
		{ id: "pr-website", name: "Website Revamp", workspaceId: "ws-acme" },
		{ id: "pr-mobile", name: "Mobile App", workspaceId: "ws-acme" },
		{ id: "pr-api", name: "API Platform", workspaceId: "ws-northwind" },
		{ id: "pr-data", name: "Data Warehouse", workspaceId: "ws-northwind" },
	];

	let workspaceId = $state("ws-acme");
	let projectId = $state("pr-website");

	const workspace = $derived(workspaces.find((w) => w.id === workspaceId)!);
	const projectsInWorkspace = $derived(projects.filter((p) => p.workspaceId === workspaceId));
	const project = $derived(projects.find((p) => p.id === projectId)!);

	function selectWorkspace(id: string) {
		workspaceId = id;
		const first = projects.find((p) => p.workspaceId === id);
		if (first) projectId = first.id;
	}

	function selectProject(id: string) {
		projectId = id;
	}
</script>

<div
	class="text-muted-foreground flex min-w-0 items-center gap-1 text-sm font-medium"
	aria-label="Workspace and project"
>
	<DropdownMenu.DropdownMenu>
		<DropdownMenu.DropdownMenuTrigger>
			{#snippet child({ props })}
				<Button
					{...props}
					variant="ghost"
					size="sm"
					class="text-foreground h-auto max-w-[11rem] gap-1 px-1.5 py-0.5 font-medium shadow-none hover:bg-muted/80"
					aria-label="Switch workspace"
				>
					<span class="truncate">{workspace.name}</span>
					<ChevronDownIcon class="text-muted-foreground size-3 shrink-0 opacity-80" aria-hidden="true" />
				</Button>
			{/snippet}
		</DropdownMenu.DropdownMenuTrigger>
		<DropdownMenu.DropdownMenuContent align="start" class="min-w-[12rem]">
			{#each workspaces as w (w.id)}
				<DropdownMenu.DropdownMenuItem class="cursor-pointer" onclick={() => selectWorkspace(w.id)}>
					{w.name}
				</DropdownMenu.DropdownMenuItem>
			{/each}
		</DropdownMenu.DropdownMenuContent>
	</DropdownMenu.DropdownMenu>

	<span class="text-muted-foreground/80 px-0.5 select-none" aria-hidden="true">/</span>

	<DropdownMenu.DropdownMenu>
		<DropdownMenu.DropdownMenuTrigger>
			{#snippet child({ props })}
				<Button
					{...props}
					variant="ghost"
					size="sm"
					class="text-foreground h-auto max-w-[11rem] gap-1 px-1.5 py-0.5 font-medium shadow-none hover:bg-muted/80"
					aria-label="Switch project"
				>
					<span class="truncate">{project?.name ?? "Select project"}</span>
					<ChevronDownIcon class="text-muted-foreground size-3 shrink-0 opacity-80" aria-hidden="true" />
				</Button>
			{/snippet}
		</DropdownMenu.DropdownMenuTrigger>
		<DropdownMenu.DropdownMenuContent align="start" class="min-w-[12rem]">
			{#each projectsInWorkspace as p (p.id)}
				<DropdownMenu.DropdownMenuItem class="cursor-pointer" onclick={() => selectProject(p.id)}>
					{p.name}
				</DropdownMenu.DropdownMenuItem>
			{/each}
		</DropdownMenu.DropdownMenuContent>
	</DropdownMenu.DropdownMenu>
</div>

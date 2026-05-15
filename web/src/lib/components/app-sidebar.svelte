<script lang="ts" module>
	import SquareTerminalIcon from "@lucide/svelte/icons/square-terminal";
	import LayoutGridIcon from "@lucide/svelte/icons/layout-grid";
	import DiamondIcon from "@lucide/svelte/icons/diamond";
	import CircleAlertIcon from "@lucide/svelte/icons/circle-alert";
	import SparklesIcon from "@lucide/svelte/icons/sparkles";
	import SunMediumIcon from "@lucide/svelte/icons/sun-medium";
	import BotIcon from "@lucide/svelte/icons/bot";
	import BookOpenIcon from "@lucide/svelte/icons/book-open";
	import Settings2Icon from "@lucide/svelte/icons/settings-2";
	import LifeBuoyIcon from "@lucide/svelte/icons/life-buoy";
	import SendIcon from "@lucide/svelte/icons/send";
	import FrameIcon from "@lucide/svelte/icons/frame";
	import PieChartIcon from "@lucide/svelte/icons/pie-chart";
	import MapIcon from "@lucide/svelte/icons/map";
	import CommandIcon from "@lucide/svelte/icons/command";

	const sharedData = {
		user: {
			name: "shadcn",
			email: "m@example.com",
			avatar: "/avatars/shadcn.jpg",
		},
		navSecondary: [
			{
				title: "Support",
				url: "#",
				icon: LifeBuoyIcon,
			},
			{
				title: "Feedback",
				url: "#",
				icon: SendIcon,
			},
		],
	};

	const pulseData = {
		navMain: [
			{
				title: "Overview",
				url: "#",
				icon: LayoutGridIcon,
				isActive: true,
				items: [
					{
						title: "Dashboard",
						url: "#",
					},
				],
			},
			{
				title: "Runs",
				url: "#",
				icon: DiamondIcon,
				items: [
					{
						title: "Runs",
						url: "#",
					},
				],
			},
			{
				title: "Health",
				url: "#",
				icon: CircleAlertIcon,
				items: [
					{
						title: "Failures",
						url: "#",
					},
				],
			},
			{
				title: "Automation",
				url: "#",
				icon: SparklesIcon,
				items: [
					{
						title: "AI Actions",
						url: "#",
					},
				],
			},
			{
				title: "Settings",
				url: "#",
				icon: SunMediumIcon,
				items: [
					{
						title: "Settings",
						url: "#",
					},
				],
			},
		],
		projects: [],
	};

	const forgeData = {
		navMain: [
			{
				title: "Playground",
				url: "#",
				icon: SquareTerminalIcon,
				isActive: true,
				items: [
					{
						title: "Dashboard",
						url: "#",
					},
					{
						title: "Starred",
						url: "#",
					},
					{
						title: "Settings",
						url: "#",
					},
				],
			},
			{
				title: "Models",
				url: "#",
				icon: BotIcon,
				items: [
					{
						title: "Genesis",
						url: "#",
					},
					{
						title: "Explorer",
						url: "#",
					},
					{
						title: "Quantum",
						url: "#",
					},
				],
			},
			{
				title: "Documentation",
				url: "#",
				icon: BookOpenIcon,
				items: [
					{
						title: "Introduction",
						url: "#",
					},
					{
						title: "Get Started",
						url: "#",
					},
					{
						title: "Tutorials",
						url: "#",
					},
					{
						title: "Changelog",
						url: "#",
					},
				],
			},
			{
				title: "Settings",
				url: "#",
				icon: Settings2Icon,
				items: [
					{
						title: "General",
						url: "#",
					},
					{
						title: "Team",
						url: "#",
					},
					{
						title: "Billing",
						url: "#",
					},
					{
						title: "Limits",
						url: "#",
					},
				],
			},
		],
		projects: [
			{
				name: "Design Engineering",
				url: "#",
				icon: FrameIcon,
			},
			{
				name: "Sales & Marketing",
				url: "#",
				icon: PieChartIcon,
			},
			{
				name: "Travel",
				url: "#",
				icon: MapIcon,
			},
		],
	};
</script>

<script lang="ts">
	import type { ComponentProps } from "svelte";
	import { page } from "$app/state";
	import * as Sidebar from "$lib/components/ui/sidebar/index.js";
	import NavMain from "./nav-main.svelte";
	import NavProjects from "./nav-projects.svelte";
	import NavSecondary from "./nav-secondary.svelte";
	import NavUser from "./nav-user.svelte";

	let { ref = $bindable(null), ...restProps }: ComponentProps<typeof Sidebar.Root> = $props();
	let isForgeMode = $derived(page.url.pathname.startsWith("/forge"));
	let activeData = $derived(isForgeMode ? forgeData : pulseData);
</script>

<Sidebar.Root
	bind:ref
	class="top-(--header-height) h-[calc(100svh-var(--header-height))]!"
	{...restProps}
>
	<Sidebar.Content>
		<NavMain items={activeData.navMain} label={isForgeMode ? "Platform" : "Pulse"} useItemsAsGroupLabels={!isForgeMode} />
		{#if activeData.projects.length}
			<NavProjects projects={activeData.projects} />
		{/if}
		<NavSecondary items={sharedData.navSecondary} class="mt-auto" />
	</Sidebar.Content>
	<Sidebar.Footer>
		<NavUser user={sharedData.user} />
	</Sidebar.Footer>
</Sidebar.Root>

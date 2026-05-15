<script lang="ts">
	import BellIcon from "@lucide/svelte/icons/bell";
	import CircleIcon from "@lucide/svelte/icons/circle";

	import * as Avatar from "$lib/components/ui/avatar/index.js";
	import { Button } from "$lib/components/ui/button/index.js";
	import * as DropdownMenu from "$lib/components/ui/dropdown-menu/index.js";

	type NotificationItem = {
		name: string;
		message: string;
		target: string;
		type: string;
		timeAgo: string;
		status: "active" | "inactive";
		highlight?: boolean;
	};

	const notifications: NotificationItem[] = [
		{
			name: "Terry Franci",
			message: "requests permission to change",
			target: "Project - Nganter App",
			type: "Project",
			timeAgo: "5 min ago",
			status: "active",
		},
		{
			name: "Alena Franci",
			message: "requests permission to change",
			target: "Project - Nganter App",
			type: "Project",
			timeAgo: "8 min ago",
			status: "active",
		},
		{
			name: "Jocelyn Kenter",
			message: "requests permission to change",
			target: "Project - Nganter App",
			type: "Project",
			timeAgo: "15 min ago",
			status: "active",
			highlight: true,
		},
		{
			name: "Brandon Philips",
			message: "requests permission to change",
			target: "Project - Nganter App",
			type: "Project",
			timeAgo: "1 hr ago",
			status: "inactive",
		},
	];

	const unreadCount = notifications.filter((item) => item.status === "active").length;

	function initials(name: string) {
		return name
			.split(" ")
			.slice(0, 2)
			.map((part) => part[0])
			.join("")
			.toUpperCase();
	}
</script>

<DropdownMenu.Root>
	<DropdownMenu.Trigger>
		{#snippet child({ props })}
			<Button
				variant="ghost"
				size="icon"
				class="relative rounded-full border border-border/70"
				aria-label="Open notifications"
				{...props}
			>
				<BellIcon class="size-4" />
				{#if unreadCount > 0}
					<span class="bg-primary absolute top-1.5 right-1.5 size-1.5 rounded-full"></span>
				{/if}
			</Button>
		{/snippet}
	</DropdownMenu.Trigger>

	<DropdownMenu.Content
		align="end"
		sideOffset={10}
		class="w-[360px] rounded-lg p-0"
	>
		<DropdownMenu.Label class="border-b px-4 py-3 text-base font-semibold tracking-tight">Notification</DropdownMenu.Label>
		<DropdownMenu.Group class="max-h-84 space-y-2 overflow-y-auto px-3 py-3">
			{#each notifications as item}
				<DropdownMenu.Item class={`rounded-xl p-2.5 ${item.highlight ? "bg-accent/60" : "bg-transparent"}`}>
					<div class="flex items-start gap-3">
						<div class="relative">
							<Avatar.Root class="size-10 border">
								<Avatar.Fallback class="bg-muted text-foreground text-xs font-semibold">
									{initials(item.name)}
								</Avatar.Fallback>
							</Avatar.Root>
							<CircleIcon
								class={`absolute -right-0.5 -bottom-0.5 size-3 fill-current ${item.status === "active" ? "text-emerald-400" : "text-rose-400"}`}
							/>
						</div>
						<div class="min-w-0 flex-1">
							<p class="text-sm leading-5">
								<span class="font-semibold">{item.name}</span>
								{" "}{item.message}{" "}
								<span class="font-semibold">{item.target}</span>
							</p>
							<p class="text-muted-foreground mt-1 text-xs">{item.type} • {item.timeAgo}</p>
						</div>
					</div>
				</DropdownMenu.Item>
			{/each}
		</DropdownMenu.Group>
		<DropdownMenu.Separator />
		<div class="px-3 py-3">
			<DropdownMenu.Item class="h-10 w-full justify-center rounded-xl border text-sm font-medium">
				View All Notification
			</DropdownMenu.Item>
		</div>
	</DropdownMenu.Content>
</DropdownMenu.Root>

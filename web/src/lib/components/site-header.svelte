<script lang="ts">
	import AppSwitcher from "./app-switcher.svelte";
	import ContextSwitcher from "./context-switcher.svelte";
	import Notification from "./notification.svelte";
</script>

<header class="bg-background sticky top-0 z-50 flex w-full items-center border-b">
	<div class="flex h-(--header-height) w-full items-center gap-2">
		<!-- <Button class="size-8" variant="ghost" size="icon" onclick={sidebar.toggle}>
			<SidebarIcon />
		</Button> -->
		<AppSwitcher />
		<ContextSwitcher />
		<div class="ms-auto me-2">
			<Notification />
		</div>
		<!-- <Separator orientation="vertical" class="me-2 h-4" /> -->
		<!-- <Breadcrumb.Root class="hidden sm:block">
			<Breadcrumb.List>
				<Breadcrumb.Item>
					<Breadcrumb.Link href="##">Build Your Application</Breadcrumb.Link>
				</Breadcrumb.Item>
				<Breadcrumb.Separator />
				<Breadcrumb.Item>
					<Breadcrumb.Page>Data Fetching</Breadcrumb.Page>
				</Breadcrumb.Item>
			</Breadcrumb.List>
		</Breadcrumb.Root> -->
		<!-- <SearchForm class="w-full sm:ms-auto sm:w-auto" /> -->
	</div>
</header>

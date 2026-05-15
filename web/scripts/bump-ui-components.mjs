/**
 * One-shot: bump shadcn-svelte UI density (~one Tailwind step).
 * Run from web/: node scripts/bump-ui-components.mjs
 */
import { readdirSync, readFileSync, statSync, writeFileSync } from "node:fs";
import { join } from "node:path";

const root = join(import.meta.dirname, "../src/lib/components/ui");

function walk(dir, out = []) {
	for (const name of readdirSync(dir)) {
		const p = join(dir, name);
		if (statSync(p).isDirectory()) walk(p, out);
		else if (p.endsWith(".svelte")) out.push(p);
	}
	return out;
}

/** @type {Array<[RegExp, string]>} Order matters. */
const pairs = [
	// Typography: bump `text-xs` before `text-sm` so former-xs becomes sm then base in one pass.
	[/\bfile:text-sm\b/g, "file:text-base"],
	[/\bmd:text-sm\b/g, "md:text-base"],
	[/\bdata-\[size=md\]:text-sm\b/g, "data-[size=md]:text-base"],
	[/\bdata-\[size=sm\]:text-xs\b/g, "data-[size=sm]:text-sm"],
	[/\bgroup-data-\[size=sm\]\/card:text-sm\b/g, "group-data-[size=sm]/card:text-base"],

	// Standalone `text-base` (not `md:text-base`, etc.) → one step up after xs/sm pass.
	[/(?<!:)\btext-base\b/g, "__TEXTBASE__"],
	[/\btext-xs\b/g, "text-sm"],
	[/\btext-sm\b/g, "text-base"],
	[/\b__TEXTBASE__\b/g, "text-lg"],

	[/\bfile:h-7\b/g, "file:h-8"],

	// Heights / sizes (high first)
	[/\bh-12\b/g, "h-14"],
	[/\bh-11\b/g, "h-12"],
	[/\bh-10\b/g, "h-11"],
	[/\bh-9\b/g, "h-10"],
	[/\bh-8\b/g, "h-9"],
	[/\bh-7\b/g, "h-8"],
	[/\bh-6\b/g, "h-7"],
	[/\bh-5\b/g, "h-6"],
	[/\bh-4\b/g, "h-5"],
	[/\bmin-h-12\b/g, "min-h-14"],
	[/\bmin-h-11\b/g, "min-h-12"],
	[/\bmin-h-10\b/g, "min-h-11"],
	[/\bmin-h-9\b/g, "min-h-10"],
	[/\bmin-h-8\b/g, "min-h-9"],
	[/\bmin-w-12\b/g, "min-w-14"],
	[/\bmin-w-11\b/g, "min-w-12"],
	[/\bmin-w-10\b/g, "min-w-11"],
	[/\bmin-w-9\b/g, "min-w-10"],
	[/\bmin-w-8\b/g, "min-w-9"],
	[/\bmin-w-7\b/g, "min-w-8"],
	[/\bmin-w-6\b/g, "min-w-7"],
	[/\bmin-w-5\b/g, "min-w-6"],

	[/\bsize-12\b/g, "size-14"],
	[/\bsize-11\b/g, "size-12"],
	[/\bsize-10\b/g, "size-11"],
	[/\bsize-9\b/g, "size-10"],
	[/\bsize-8\b/g, "size-9"],
	[/\bsize-7\b/g, "size-8"],
	[/\bsize-6\b/g, "size-7"],
	[/\bsize-5\b/g, "size-6"],
	[/\bsize-4\b/g, "size-5"],
	[/\bsize-3\.5\b/g, "size-4"],
	[/\bsize-3\b/g, "size-4"],
	[/\bsize-2\.5\b/g, "size-3"],

	[/\bw-5\b/g, "w-6"],

	// Gaps
	[/\bgap-8\b/g, "gap-9"],
	[/\bgap-7\b/g, "gap-8"],
	[/\bgap-6\b/g, "gap-7"],
	[/\bgap-5\b/g, "gap-6"],
	[/\bgap-4\b/g, "gap-5"],
	[/\bgap-3\b/g, "gap-4"],
	[/\bgap-2\.5\b/g, "gap-3"],
	[/\bgap-2\b/g, "gap-2.5"],
	[/\bgap-1\.5\b/g, "gap-2"],
	[/\bgap-1\b/g, "gap-1.5"],

	// Padding / margin (coarse; avoid p-0)
	[/\bpx-8\b/g, "px-9"],
	[/\bpx-7\b/g, "px-8"],
	[/\bpx-6\b/g, "px-7"],
	[/\bpx-5\b/g, "px-6"],
	[/\bpx-4\b/g, "px-5"],
	[/\bpx-3\b/g, "px-4"],
	[/\bpx-2\.5\b/g, "px-3"],
	[/\bpx-2\b/g, "px-2.5"],
	[/\bpx-1\.5\b/g, "px-2"],
	[/\bpx-1\b/g, "px-1.5"],

	[/\bpy-8\b/g, "py-9"],
	[/\bpy-7\b/g, "py-8"],
	[/\bpy-6\b/g, "py-7"],
	[/\bpy-5\b/g, "py-6"],
	[/\bpy-4\b/g, "py-5"],
	[/\bpy-3\b/g, "py-4"],
	[/\bpy-2\.5\b/g, "py-3"],
	[/\bpy-2\b/g, "py-2.5"],
	[/\bpy-1\.5\b/g, "py-2"],
	[/\bpy-1\b/g, "py-1.5"],

	[/\bp-8\b/g, "p-9"],
	[/\bp-7\b/g, "p-8"],
	[/\bp-6\b/g, "p-7"],
	[/\bp-5\b/g, "p-6"],
	[/\bp-4\b/g, "p-5"],
	[/\bp-3\b/g, "p-4"],
	[/\bp-2\.5\b/g, "p-3"],
	[/\bp-2\b/g, "p-2.5"],
	[/\bp-1\.5\b/g, "p-2"],
	[/\bp-1\b/g, "p-1.5"],

	[/\bpr-8\b/g, "pr-9"],
	[/\bpr-6\b/g, "pr-7"],
	[/\bpr-4\b/g, "pr-5"],
	[/\bpr-2\b/g, "pr-2.5"],
	[/\bpr-1\.5\b/g, "pr-2"],
	[/\bpl-8\b/g, "pl-9"],
	[/\bpl-6\b/g, "pl-7"],
	[/\bpl-4\b/g, "pl-5"],
	[/\bpl-2\.5\b/g, "pl-3"],
	[/\bpl-2\b/g, "pl-2.5"],
	[/\bpl-1\.5\b/g, "pl-2"],
	[/\bpt-8\b/g, "pt-9"],
	[/\bpt-6\b/g, "pt-7"],
	[/\bpt-4\b/g, "pt-5"],
	[/\bpb-8\b/g, "pb-9"],
	[/\bpb-6\b/g, "pb-7"],
	[/\bpb-4\b/g, "pb-5"],

	[/\bmt-8\b/g, "mt-9"],
	[/\bmt-6\b/g, "mt-7"],
	[/\bmt-4\b/g, "mt-5"],

	// Button radius caps
	[/rounded-\[min\(var\(--radius-md\),8px\)\]/g, "rounded-[min(var(--radius-md),9px)]"],
	[/rounded-\[min\(var\(--radius-md\),10px\)\]/g, "rounded-[min(var(--radius-md),11px)]"],

	// Switch track (slightly larger)
	[/data-\[size=default\]:h-\[18\.4px\]/g, "data-[size=default]:h-[20px]"],
	[/data-\[size=default\]:w-\[32px\]/g, "data-[size=default]:w-[35px]"],
	[/data-\[size=sm\]:h-\[14px\]/g, "data-[size=sm]:h-[16px]"],
	[/data-\[size=sm\]:w-\[24px\]/g, "data-[size=sm]:w-[26px]"],

	[/\bp-\[3px\]/g, "p-[4px]"],
];

let changed = 0;
for (const file of walk(root)) {
	let s = readFileSync(file, "utf8");
	const orig = s;
	for (const [re, rep] of pairs) s = s.replace(re, rep);
	if (s !== orig) {
		writeFileSync(file, s);
		changed++;
	}
}

console.log(`Updated ${changed} files under src/lib/components/ui`);

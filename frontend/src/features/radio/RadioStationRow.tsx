import { Radio } from "lucide-react";
import type { RadioStation } from "#/lib/api/radio";

export function RadioStationRow({ station }: { station: RadioStation }) {
	return (
		<li className="flex min-h-14 items-center gap-3 sm:gap-4">
			<span
				aria-hidden="true"
				className="grid size-11 shrink-0 place-items-center rounded-[4px] bg-muted text-muted-foreground"
			>
				<Radio className="size-2/5" />
			</span>
			<div className="min-w-0 flex-1">
				<p className="truncate text-sm font-semibold">{station.name}</p>
				<p className="mt-1 truncate text-sm text-muted-foreground">
					{station.stream_url}
				</p>
			</div>
		</li>
	);
}

import { Badge } from "#/components/ui/badge";

export function LiveIndicator() {
	return (
		<Badge variant="destructive" className="font-semibold tracking-wide">
			<span aria-hidden="true" className="size-1.5 rounded-full bg-current" />
			LIVE
		</Badge>
	);
}

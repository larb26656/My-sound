import { Badge } from "#/components/ui/badge";

export function LiveIndicator({
	backgroundColor,
	textColor,
}: {
	backgroundColor?: string | null;
	textColor?: string | null;
}) {
	if (backgroundColor && textColor) {
		return (
			<span
				className="inline-flex h-5 w-fit items-center justify-center gap-1 rounded-4xl px-2 text-xs font-semibold leading-none tracking-wide"
				style={{ backgroundColor: textColor, color: backgroundColor }}
			>
				<span
					aria-hidden="true"
					className="size-1.5 shrink-0 rounded-full bg-red-500"
				/>
				<span className="translate-y-px leading-none">LIVE</span>
			</span>
		);
	}
	return (
		<Badge variant="destructive" className="font-semibold tracking-wide">
			<span aria-hidden="true" className="size-1.5 rounded-full bg-current" />
			LIVE
		</Badge>
	);
}

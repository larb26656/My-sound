import { ArrowDown, ArrowUp } from "lucide-react";
import { Button } from "#/components/ui/button";

export function CollectionReorderButtons({
	trackId,
	title,
	index,
	count,
	busy,
	onMove,
}: {
	trackId: string;
	title: string;
	index: number;
	count: number;
	busy: boolean;
	onMove: (offset: -1 | 1) => void;
}) {
	const moves = [
		{ offset: -1, label: "up", Icon: ArrowUp, atEdge: index === 0 },
		{ offset: 1, label: "down", Icon: ArrowDown, atEdge: index === count - 1 },
	] as const;

	return (
		<div data-track={trackId} className="flex shrink-0 items-center">
			{moves.map(({ offset, label, Icon, atEdge }) => (
				<Button
					key={label}
					variant="ghost"
					size="icon-lg"
					className="aria-disabled:opacity-40"
					aria-label={`Move ${title} ${label}`}
					data-move={label}
					disabled={busy || atEdge}
					focusableWhenDisabled
					onClick={() => onMove(offset)}
				>
					<Icon className="size-4" />
				</Button>
			))}
		</div>
	);
}

import { ArrowDown, ArrowUp, type LucideIcon } from "lucide-react";
import { Button } from "#/components/ui/button";

export type MoveDirection = "up" | "down";

/** Focus the given move button of a Track's row inside `container`. */
export function focusMoveButton(
	container: HTMLElement | null,
	trackId: string,
	direction: MoveDirection,
) {
	const row = Array.from(
		container?.querySelectorAll<HTMLElement>("[data-track]") ?? [],
	).find((child) => child.dataset.track === trackId);
	row?.querySelector<HTMLElement>(`[data-move="${direction}"]`)?.focus();
}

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
		{ offset: -1, direction: "up", Icon: ArrowUp, atEdge: index === 0 },
		{
			offset: 1,
			direction: "down",
			Icon: ArrowDown,
			atEdge: index === count - 1,
		},
	] as const satisfies readonly {
		direction: MoveDirection;
		offset: -1 | 1;
		Icon: LucideIcon;
		atEdge: boolean;
	}[];

	return (
		<div data-track={trackId} className="flex shrink-0 items-center">
			{moves.map(({ offset, direction, Icon, atEdge }) => (
				<Button
					key={direction}
					variant="ghost"
					size="icon-lg"
					className="aria-disabled:opacity-40"
					aria-label={`Move ${title} ${direction}`}
					data-move={direction}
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

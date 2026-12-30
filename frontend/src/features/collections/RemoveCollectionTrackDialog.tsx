import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { useRemoveTrackFromCollection } from "#/hooks/queries";
import type { Collection, CollectionTrack } from "#/lib/api/collections";
import { collectionTypeInfo } from "./collection-types";

export function RemoveCollectionTrackDialog({
	collection,
	track,
	onClose,
	onRemoved,
}: {
	collection: Collection;
	track: CollectionTrack;
	onClose: () => void;
	onRemoved: () => void;
}) {
	const { item, noun } = collectionTypeInfo[collection.type];
	const removal = useRemoveTrackFromCollection(collection.id);

	return (
		<Dialog
			open
			onOpenChange={(open) => {
				if (!open && !removal.isPending) onClose();
			}}
		>
			<DialogContent>
				<DialogHeader>
					<DialogTitle>Remove from this {noun}?</DialogTitle>
					<DialogDescription className="break-words">
						{`"${track.title}" stays in your library and in any playlists.`}
					</DialogDescription>
				</DialogHeader>
				{removal.isError && (
					<p role="alert" className="text-destructive">
						{removal.error.message}
					</p>
				)}
				<DialogFooter>
					<Button
						variant="outline"
						disabled={removal.isPending}
						onClick={onClose}
					>
						Cancel
					</Button>
					<Button
						variant="destructive"
						disabled={removal.isPending}
						onClick={() => removal.mutate(track.id, { onSuccess: onRemoved })}
					>
						{removal.isPending ? "Removing..." : `Remove ${item}`}
					</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}

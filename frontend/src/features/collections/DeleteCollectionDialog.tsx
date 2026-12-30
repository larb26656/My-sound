import { useNavigate } from "@tanstack/react-router";
import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { useDeleteCollection } from "#/hooks/queries";
import type { CollectionDetail } from "#/lib/api/collections";
import { collectionTypeInfo } from "./collection-types";

declare module "@tanstack/react-router" {
	interface HistoryState {
		/** Confirmation to show once on the Collections list. */
		collectionsNotice?: string;
	}
}

/** Confirms deletion, then returns to the Collections list. */
export function DeleteCollectionDialog({
	collection,
	onClose,
}: {
	collection: CollectionDetail;
	onClose: () => void;
}) {
	const { label, noun, items } = collectionTypeInfo[collection.type];
	const navigate = useNavigate();
	const deletion = useDeleteCollection(collection.id, () =>
		navigate({
			to: "/collections",
			replace: true,
			state: { collectionsNotice: `${label} "${collection.name}" deleted.` },
		}),
	);

	return (
		<Dialog
			open
			onOpenChange={(open) => {
				if (!open && !deletion.isPending) onClose();
			}}
		>
			<DialogContent>
				<DialogHeader>
					<DialogTitle className="break-words">
						{`Delete "${collection.name}"?`}
					</DialogTitle>
					<DialogDescription>
						{collection.tracks.length > 0
							? `This ${noun} will be deleted. Its ${items} stay in your library and in any playlists.`
							: `This ${noun} will be deleted.`}
					</DialogDescription>
				</DialogHeader>
				{deletion.isError && (
					<p role="alert" className="text-destructive">
						{deletion.error.message}
					</p>
				)}
				<DialogFooter>
					<Button
						variant="outline"
						disabled={deletion.isPending}
						onClick={onClose}
					>
						Cancel
					</Button>
					<Button
						variant="destructive"
						disabled={deletion.isPending}
						onClick={() => deletion.mutate()}
					>
						{deletion.isPending ? "Deleting..." : `Delete ${noun}`}
					</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}

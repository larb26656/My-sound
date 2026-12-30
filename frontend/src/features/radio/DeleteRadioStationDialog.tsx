import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { useDeleteRadioStation } from "#/hooks/queries";
import { isApiError } from "#/lib/api";
import type { RadioStation } from "#/lib/api/radio";

/** Asks before deleting the given station; closed while `station` is absent. */
export function DeleteRadioStationDialog({
	station,
	onClose,
}: {
	station?: RadioStation;
	onClose: () => void;
}) {
	const deleteStation = useDeleteRadioStation();

	function close() {
		deleteStation.reset();
		onClose();
	}

	return (
		<Dialog
			open={!!station}
			onOpenChange={(open) => {
				if (!open && !deleteStation.isPending) close();
			}}
		>
			<DialogContent>
				<DialogHeader>
					<DialogTitle>Delete radio station?</DialogTitle>
					<DialogDescription className="break-words">
						“{station?.name}” will be removed from your radio stations.
					</DialogDescription>
				</DialogHeader>
				{deleteStation.isError && (
					<p role="alert" className="text-sm text-destructive">
						{isApiError(deleteStation.error)
							? deleteStation.error.message
							: "Could not delete this radio station. Please try again."}
					</p>
				)}
				<DialogFooter>
					<Button
						variant="outline"
						disabled={deleteStation.isPending}
						onClick={close}
					>
						Cancel
					</Button>
					<Button
						variant="destructive"
						disabled={deleteStation.isPending}
						onClick={() => {
							if (!station) return;
							deleteStation.mutate(station.id, { onSuccess: close });
						}}
					>
						{deleteStation.isPending ? "Deleting..." : "Delete station"}
					</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}

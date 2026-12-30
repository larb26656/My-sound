import { useMemo } from "react";
import { useEditRadioStation } from "#/hooks/queries";
import type { RadioStation } from "#/lib/api/radio";
import { RadioStationFormDialog } from "./RadioStationFormDialog";

/** Edits the given station; the dialog is closed while `station` is absent. */
export function EditRadioStationDialog({
	station,
	onClose,
}: {
	station?: RadioStation;
	onClose: () => void;
}) {
	const editStation = useEditRadioStation();
	const initialValues = useMemo(
		() => ({
			name: station?.name ?? "",
			stream_url: station?.stream_url ?? "",
		}),
		[station],
	);

	function close() {
		editStation.reset();
		onClose();
	}

	return (
		<RadioStationFormDialog
			open={!!station}
			title="Edit radio station"
			submitLabel="Save changes"
			pendingLabel="Saving..."
			initialValues={initialValues}
			pending={editStation.isPending}
			error={editStation.error}
			onSubmit={(values) => {
				if (!station) return;
				editStation.mutate({ id: station.id, values }, { onSuccess: close });
			}}
			onClose={close}
		/>
	);
}

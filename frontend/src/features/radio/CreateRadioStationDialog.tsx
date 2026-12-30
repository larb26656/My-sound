import { useCreateRadioStation } from "#/hooks/queries";
import {
	RadioStationFormDialog,
	type RadioStationFormValues,
} from "./RadioStationFormDialog";

const emptyValues: RadioStationFormValues = { name: "", stream_url: "" };

export function CreateRadioStationDialog({
	open,
	onOpenChange,
}: {
	open: boolean;
	onOpenChange: (open: boolean) => void;
}) {
	const createStation = useCreateRadioStation();

	return (
		<RadioStationFormDialog
			open={open}
			allowCover
			title="Add radio station"
			submitLabel="Add station"
			pendingLabel="Adding..."
			initialValues={emptyValues}
			mutation={createStation}
			onClose={() => onOpenChange(false)}
		/>
	);
}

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

	function close() {
		createStation.reset();
		onOpenChange(false);
	}

	return (
		<RadioStationFormDialog
			open={open}
			title="Add radio station"
			submitLabel="Add station"
			pendingLabel="Adding..."
			initialValues={emptyValues}
			pending={createStation.isPending}
			error={createStation.error}
			onSubmit={(values) => createStation.mutate(values, { onSuccess: close })}
			onClose={close}
		/>
	);
}

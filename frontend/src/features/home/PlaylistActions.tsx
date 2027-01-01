import { ListPlus, Pencil } from "lucide-react";
import { AdaptiveMenu } from "#/components/AdaptiveMenu";

export function PlaylistActions({
	onEdit,
	onAddTracks,
}: {
	onEdit: () => void;
	onAddTracks: () => void;
}) {
	return (
		<AdaptiveMenu
			label="Playlist options"
			title="Playlist options"
			actions={[
				{ label: "Edit playlist", icon: Pencil, onSelect: onEdit },
				{ label: "Add tracks", icon: ListPlus, onSelect: onAddTracks },
			]}
		/>
	);
}

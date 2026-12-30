import { Image, ListPlus, Pencil } from "lucide-react";
import { AdaptiveMenu } from "#/components/AdaptiveMenu";

export function PlaylistActions({
	onEdit,
	onEditCover,
	onAddTracks,
}: {
	onEdit: () => void;
	onEditCover: () => void;
	onAddTracks: () => void;
}) {
	return (
		<AdaptiveMenu
			label="Playlist options"
			title="Playlist options"
			actions={[
				{ label: "Edit playlist", icon: Pencil, onSelect: onEdit },
				{ label: "Edit cover", icon: Image, onSelect: onEditCover },
				{ label: "Add tracks", icon: ListPlus, onSelect: onAddTracks },
			]}
		/>
	);
}

import { useState } from "react";
import { FilterButton } from "#/components/FilterButton";
import { Input } from "#/components/ui/input";

export function CollectionTrackFilter({
	query,
	onChange,
	disabled,
}: {
	query: string;
	onChange: (query: string) => void;
	disabled?: boolean;
}) {
	const [draft, setDraft] = useState(query);
	const active = query.trim() !== "";

	return (
		<FilterButton
			mode="apply"
			active={active}
			disabled={disabled}
			onClear={() => {
				setDraft("");
				onChange("");
			}}
			onApply={() => onChange(draft)}
			onCancel={() => setDraft(query)}
			onOpenChange={(open) => {
				if (open) setDraft(query);
			}}
		>
			<div className="grid gap-2 text-sm">
				<p className="font-medium">Search</p>
				<Input
					value={draft}
					disabled={disabled}
					aria-label="Search titles or artists"
					placeholder="Search titles or artists"
					onChange={(event) => setDraft(event.target.value)}
				/>
			</div>
		</FilterButton>
	);
}

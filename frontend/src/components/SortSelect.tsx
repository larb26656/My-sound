import {
	Select,
	SelectContent,
	SelectItem,
	SelectTrigger,
	SelectValue,
} from "#/components/ui/select";

export type SortOption<T extends string> = {
	value: T;
	label: string;
};

export function SortSelect<T extends string>({
	label,
	value,
	options,
	onChange,
	disabled,
	align = "end",
}: {
	label: string;
	value: T;
	options: readonly SortOption<T>[];
	onChange: (value: T) => void;
	disabled?: boolean;
	align?: "start" | "end";
}) {
	return (
		<Select<T>
			items={[...options]}
			value={value}
			disabled={disabled}
			onValueChange={(next) => {
				if (next && next !== value) onChange(next);
			}}
		>
			<SelectTrigger aria-label={label} variant="ghost" className="min-w-0">
				<SelectValue />
			</SelectTrigger>
			<SelectContent alignItemWithTrigger={false} align={align}>
				{options.map((option) => (
					<SelectItem key={option.value} value={option.value}>
						{option.label}
					</SelectItem>
				))}
			</SelectContent>
		</Select>
	);
}

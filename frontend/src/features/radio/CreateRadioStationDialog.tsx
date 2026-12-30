import { zodResolver } from "@hookform/resolvers/zod";
import { useEffect } from "react";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";
import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import {
	Field,
	FieldDescription,
	FieldError,
	FieldGroup,
	FieldLabel,
} from "#/components/ui/field";
import { Input } from "#/components/ui/input";
import { useCreateRadioStation } from "#/hooks/queries";
import { isApiError } from "#/lib/api";

// The URL parser repairs forms such as "http:live" and "https:///live", so
// require an explicit scheme and host before parsing.
function isStreamUrl(value: string) {
	if (!/^https?:\/\/[^/?#\\]/i.test(value) || /\s/.test(value)) return false;
	try {
		return new URL(value).hostname !== "";
	} catch {
		return false;
	}
}

export const radioStationSchema = z.object({
	name: z.string().trim().min(1, "Please enter a station name"),
	stream_url: z
		.string()
		.trim()
		.min(1, "Please enter a stream URL")
		.refine(
			(value) => value === "" || isStreamUrl(value),
			"Enter a valid HTTP or HTTPS URL",
		),
});

type RadioStationFormValues = z.infer<typeof radioStationSchema>;

const emptyValues: RadioStationFormValues = { name: "", stream_url: "" };

export function CreateRadioStationDialog({
	open,
	onOpenChange,
}: {
	open: boolean;
	onOpenChange: (open: boolean) => void;
}) {
	const createStation = useCreateRadioStation();
	const form = useForm<RadioStationFormValues>({
		resolver: zodResolver(radioStationSchema),
		defaultValues: emptyValues,
	});

	useEffect(() => {
		if (open) form.reset(emptyValues);
	}, [open, form.reset]);

	function close() {
		createStation.reset();
		onOpenChange(false);
	}

	return (
		<Dialog
			open={open}
			onOpenChange={(nextOpen) => {
				if (!nextOpen && !createStation.isPending) close();
			}}
		>
			<DialogContent>
				<DialogHeader>
					<DialogTitle>Add radio station</DialogTitle>
				</DialogHeader>
				<form
					onSubmit={form.handleSubmit((values) =>
						createStation.mutate(values, { onSuccess: close }),
					)}
					noValidate
					className="space-y-4"
				>
					<FieldGroup>
						<Controller
							name="name"
							control={form.control}
							render={({ field, fieldState }) => (
								<Field data-invalid={fieldState.invalid}>
									<FieldLabel htmlFor="radio-station-name">Name</FieldLabel>
									<Input
										{...field}
										id="radio-station-name"
										autoFocus
										aria-invalid={fieldState.invalid}
										aria-describedby={
											fieldState.invalid
												? "radio-station-name-error"
												: undefined
										}
									/>
									{fieldState.invalid && (
										<FieldError
											id="radio-station-name-error"
											errors={[fieldState.error]}
										/>
									)}
								</Field>
							)}
						/>
						<Controller
							name="stream_url"
							control={form.control}
							render={({ field, fieldState }) => (
								<Field data-invalid={fieldState.invalid}>
									<FieldLabel htmlFor="radio-station-url">
										Stream URL
									</FieldLabel>
									<Input
										{...field}
										id="radio-station-url"
										type="url"
										inputMode="url"
										autoCapitalize="none"
										autoCorrect="off"
										spellCheck={false}
										placeholder="https://example.com/stream"
										aria-invalid={fieldState.invalid}
										aria-describedby={
											fieldState.invalid
												? "radio-station-url-hint radio-station-url-error"
												: "radio-station-url-hint"
										}
									/>
									<FieldDescription id="radio-station-url-hint">
										Use a direct link to the audio stream, starting with http://
										or https://.
									</FieldDescription>
									{fieldState.invalid && (
										<FieldError
											id="radio-station-url-error"
											errors={[fieldState.error]}
										/>
									)}
								</Field>
							)}
						/>
					</FieldGroup>
					{createStation.isError && (
						<p role="alert" className="text-sm text-destructive">
							{isApiError(createStation.error)
								? createStation.error.message
								: "Could not save this radio station. Please try again."}
						</p>
					)}
					<DialogFooter>
						<Button
							type="button"
							variant="outline"
							disabled={createStation.isPending}
							onClick={close}
						>
							Cancel
						</Button>
						<Button type="submit" disabled={createStation.isPending}>
							{createStation.isPending ? "Adding..." : "Add station"}
						</Button>
					</DialogFooter>
				</form>
			</DialogContent>
		</Dialog>
	);
}

import { zodResolver } from "@hookform/resolvers/zod";
import type { UseMutationResult } from "@tanstack/react-query";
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
import { isApiError } from "#/lib/api";
import type { RadioStation } from "#/lib/api/radio";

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

const radioStationSchema = z.object({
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

export type RadioStationFormValues = z.infer<typeof radioStationSchema>;

/**
 * The form shared by creating and editing a station. It closes after
 * `mutation` succeeds and resets `mutation` whenever it closes. Keep `initialValues`
 * stable while the dialog is open; a new object discards the user's input.
 */
export function RadioStationFormDialog({
	open,
	title,
	submitLabel,
	pendingLabel,
	initialValues,
	mutation,
	onClose,
}: {
	open: boolean;
	title: string;
	submitLabel: string;
	pendingLabel: string;
	initialValues: RadioStationFormValues;
	mutation: Pick<
		UseMutationResult<RadioStation, Error, RadioStationFormValues>,
		"isPending" | "error" | "mutate" | "reset"
	>;
	onClose: () => void;
}) {
	const { isPending: pending, error } = mutation;
	const form = useForm<RadioStationFormValues>({
		resolver: zodResolver(radioStationSchema),
		defaultValues: initialValues,
	});

	useEffect(() => {
		if (open) form.reset(initialValues);
	}, [open, initialValues, form.reset]);

	function close() {
		mutation.reset();
		onClose();
	}

	return (
		<Dialog
			open={open}
			onOpenChange={(nextOpen) => {
				if (!nextOpen && !pending) close();
			}}
		>
			<DialogContent>
				<DialogHeader>
					<DialogTitle>{title}</DialogTitle>
				</DialogHeader>
				<form
					onSubmit={form.handleSubmit((values) =>
						mutation.mutate(values, { onSuccess: close }),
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
					{error && (
						<p role="alert" className="text-sm text-destructive">
							{isApiError(error)
								? error.message
								: "Could not save this radio station. Please try again."}
						</p>
					)}
					<DialogFooter>
						<Button
							type="button"
							variant="outline"
							disabled={pending}
							onClick={close}
						>
							Cancel
						</Button>
						<Button type="submit" disabled={pending}>
							{pending ? pendingLabel : submitLabel}
						</Button>
					</DialogFooter>
				</form>
			</DialogContent>
		</Dialog>
	);
}

import { type Control, Controller, useWatch } from "react-hook-form";
import { z } from "zod";
import {
	Field,
	FieldContent,
	FieldDescription,
	FieldError,
	FieldGroup,
	FieldLabel,
	FieldLegend,
	FieldSet,
	FieldTitle,
} from "#/components/ui/field";
import { Input } from "#/components/ui/input";
import { RadioGroup, RadioGroupItem } from "#/components/ui/radio-group";
import { Textarea } from "#/components/ui/textarea";
import type { CreateCollectionInput } from "#/lib/api/collections";
import { collectionTypeInfo, collectionTypes } from "./collection-types";

export const collectionSchema = z
	.object({
		type: z.enum(collectionTypes),
		name: z.string().trim().max(200, "Names are limited to 200 characters"),
		description: z
			.string()
			.trim()
			.max(1000, "Descriptions are limited to 1000 characters"),
	})
	.superRefine((values, context) => {
		if (!values.name) {
			context.addIssue({
				code: "custom",
				path: ["name"],
				message: collectionTypeInfo[values.type].missingName,
			});
		}
	});

export type CollectionFormValues = z.infer<typeof collectionSchema>;

export function toCollectionInput(
	values: CollectionFormValues,
): CreateCollectionInput {
	return { ...values, description: values.description || null };
}

export function CollectionFields({
	control,
}: {
	control: Control<CollectionFormValues>;
}) {
	const { label } = collectionTypeInfo[useWatch({ control, name: "type" })];

	return (
		<FieldGroup>
			<Controller
				name="type"
				control={control}
				render={({ field }) => (
					<FieldSet>
						<FieldLegend variant="label">Type</FieldLegend>
						<RadioGroup
							aria-label="Type"
							name={field.name}
							value={field.value}
							onValueChange={field.onChange}
							className="grid-cols-2"
						>
							{collectionTypes.map((type) => (
								<FieldLabel key={type} htmlFor={`collection-type-${type}`}>
									<Field orientation="horizontal">
										<FieldContent>
											<FieldTitle id={`collection-type-${type}-label`}>
												{collectionTypeInfo[type].label}
											</FieldTitle>
											<FieldDescription id={`collection-type-${type}-summary`}>
												{collectionTypeInfo[type].summary}
											</FieldDescription>
										</FieldContent>
										<RadioGroupItem
											value={type}
											id={`collection-type-${type}`}
											aria-labelledby={`collection-type-${type}-label`}
											aria-describedby={`collection-type-${type}-summary`}
										/>
									</Field>
								</FieldLabel>
							))}
						</RadioGroup>
					</FieldSet>
				)}
			/>
			<Controller
				name="name"
				control={control}
				render={({ field, fieldState }) => (
					<Field data-invalid={fieldState.invalid}>
						<FieldLabel htmlFor="collection-name">{label} name</FieldLabel>
						<Input
							{...field}
							id="collection-name"
							maxLength={200}
							aria-invalid={fieldState.invalid}
							aria-describedby={
								fieldState.invalid ? "collection-name-error" : undefined
							}
						/>
						{fieldState.invalid && (
							<FieldError
								id="collection-name-error"
								errors={[fieldState.error]}
							/>
						)}
					</Field>
				)}
			/>
			<Controller
				name="description"
				control={control}
				render={({ field, fieldState }) => (
					<Field data-invalid={fieldState.invalid}>
						<FieldLabel htmlFor="collection-description">
							{label} description (optional)
						</FieldLabel>
						<Textarea
							{...field}
							id="collection-description"
							maxLength={1000}
							rows={3}
							aria-invalid={fieldState.invalid}
							aria-describedby={
								fieldState.invalid ? "collection-description-error" : undefined
							}
						/>
						{fieldState.invalid && (
							<FieldError
								id="collection-description-error"
								errors={[fieldState.error]}
							/>
						)}
					</Field>
				)}
			/>
		</FieldGroup>
	);
}

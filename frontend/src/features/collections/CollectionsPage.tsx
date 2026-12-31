import { useNavigate, useRouterState } from "@tanstack/react-router";
import { Plus } from "lucide-react";
import type { ReactNode } from "react";
import { useEffect, useState } from "react";
import { EmptyState } from "#/components/EmptyState";
import { ErrorState } from "#/components/ErrorState";
import { AppBar, AppBarButton } from "#/components/layout/AppBar";
import { AppMenuButton } from "#/components/layout/AppMenuButton";
import { PageContainer } from "#/components/layout/PageContainer";
import { Button } from "#/components/ui/button";
import { LibraryPanel } from "#/features/library/LibraryPanel";
import {
	CollectionCoverError,
	useCollections,
	useCreateCollection,
} from "#/hooks/queries";
import type { Collection, CreateCollectionInput } from "#/lib/api/collections";
import { CollectionRow } from "./CollectionRow";
import { CreateCollectionDialog } from "./CreateCollectionDialog";
import { collectionTypeInfo } from "./collection-types";
import { RefreshError } from "./RefreshError";
import { SuccessNotice } from "./SuccessNotice";

export function CollectionsPage({
	libraryTabs,
}: {
	libraryTabs?: ReactNode;
} = {}) {
	const [createOpen, setCreateOpen] = useState(false);
	// A Collection created by this dialog whose cover upload failed.
	const [unfinished, setUnfinished] = useState<Collection>();
	const navigate = useNavigate();
	const routeNotice = useRouterState({
		select: (state) => state.location.state.collectionsNotice,
	});
	const [successNotice, setSuccessNotice] = useState(routeNotice);

	// Consume the notice so reloading or going back does not repeat it.
	useEffect(() => {
		if (!routeNotice) return;
		setSuccessNotice(routeNotice);
		void navigate({
			to: "/library",
			search: { tab: "collections" },
			replace: true,
			state: {},
		});
	}, [routeNotice, navigate]);
	const collectionsQuery = useCollections();
	const createCollection = useCreateCollection();
	const collections = collectionsQuery.data;

	function openCreate() {
		createCollection.reset();
		setUnfinished(undefined);
		setSuccessNotice(undefined);
		setCreateOpen(true);
	}

	const failure = createCollection.error;
	const createError =
		failure instanceof CollectionCoverError
			? `${collectionTypeInfo[failure.collection.type].label} "${failure.collection.name}" was created, but its cover could not be uploaded: ${failure.message}`
			: failure?.message;

	function submit(values: CreateCollectionInput, cover?: File) {
		createCollection.mutate(
			{ values, cover, created: unfinished },
			{
				onError: (error) => {
					if (error instanceof CollectionCoverError)
						setUnfinished(error.collection);
				},
				onSuccess: (created) => {
					setCreateOpen(false);
					setSuccessNotice(
						`${collectionTypeInfo[created.type].label} "${created.name}" created.`,
					);
				},
			},
		);
	}

	return (
		<>
			<AppBar
				title="Collections"
				persistent
				left={<AppMenuButton />}
				right={
					<AppBarButton aria-label="Create collection" onClick={openCreate}>
						<Plus />
					</AppBarButton>
				}
			/>
			{libraryTabs}
			<LibraryPanel value="collections" enabled={!!libraryTabs}>
				<PageContainer className="space-y-5 pt-3 sm:pt-5 md:py-10">
					{successNotice && (
						<SuccessNotice
							message={successNotice}
							onDismiss={() => setSuccessNotice(undefined)}
						/>
					)}
					{collections && collectionsQuery.isError && (
						<RefreshError
							subject="collections"
							retrying={collectionsQuery.isFetching}
							onRetry={() => void collectionsQuery.refetch()}
						/>
					)}
					{collectionsQuery.isPending ? (
						<div>
							<output className="sr-only">Loading collections...</output>
							<ul aria-hidden="true" className="space-y-2">
								{["one", "two", "three", "four", "five", "six"].map((i) => (
									<CollectionRow.Skeleton key={i} />
								))}
							</ul>
						</div>
					) : !collections ? (
						<ErrorState
							error={collectionsQuery.error ?? "Could not load collections."}
							title="Could not load collections"
							message="Please try again."
							action={
								<Button
									variant="outline"
									onClick={() => void collectionsQuery.refetch()}
								>
									Try again
								</Button>
							}
						/>
					) : collections.length === 0 ? (
						<EmptyState
							title="No collections yet"
							description="Create an album or a show to group your tracks."
							action={<Button onClick={openCreate}>Add album or show</Button>}
						/>
					) : (
						<ul className="grid gap-2 sm:grid-cols-2">
							{collections.map((collection) => (
								<CollectionRow key={collection.id} collection={collection} />
							))}
						</ul>
					)}
				</PageContainer>
			</LibraryPanel>
			<CreateCollectionDialog
				open={createOpen}
				onOpenChange={setCreateOpen}
				onSubmit={submit}
				isSubmitting={createCollection.isPending}
				error={createError}
				isRetry={!!unfinished}
			/>
		</>
	);
}

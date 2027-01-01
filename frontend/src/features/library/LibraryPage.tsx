import { PageContainer } from "#/components/layout/PageContainer";
import { Tabs, TabsList, TabsTrigger } from "#/components/ui/tabs";
import { CollectionsPage } from "#/features/collections/CollectionsPage";
import { PlaylistsPage } from "#/features/home/PlaylistsPage";
import { TracksPage } from "#/features/tracks/TracksPage";
import { Route } from "#/routes/_app/_shell/_main/library";

export function LibraryPage() {
	const { tab } = Route.useSearch();
	const navigate = Route.useNavigate();

	const tabs = (
		<PageContainer className="w-full pt-2 pb-0">
			<TabsList aria-label="Library sections" variant="capsule">
				<TabsTrigger value="tracks">Tracks</TabsTrigger>
				<TabsTrigger value="playlists">Playlists</TabsTrigger>
				<TabsTrigger value="collections">Collections</TabsTrigger>
			</TabsList>
		</PageContainer>
	);

	return (
		<Tabs
			value={tab}
			onValueChange={(value) => {
				if (
					value === "tracks" ||
					value === "playlists" ||
					value === "collections"
				) {
					void navigate({ search: { tab: value } });
				}
			}}
		>
			{tab === "tracks" && <TracksPage libraryTabs={tabs} />}
			{tab === "playlists" && <PlaylistsPage libraryTabs={tabs} />}
			{tab === "collections" && <CollectionsPage libraryTabs={tabs} />}
		</Tabs>
	);
}

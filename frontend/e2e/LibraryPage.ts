import type { Page } from "@playwright/test";

export class LibraryPage {
	constructor(private readonly page: Page) {}

	async open(path: string) {
		await this.page.addInitScript(() => localStorage.setItem("plot.access_token", "test-token"));
		await this.page.goto(path);
	}

	async createPlaylist(name: string) {
		await this.page.getByRole("button", { name: "Create playlist" }).first().click();
		await this.page.getByLabel("Name", { exact: true }).fill(name);
		await this.page.getByRole("dialog").getByRole("button", { name: "Create playlist" }).click();
	}

	async createShow(name: string) {
		await this.page.getByRole("button", { name: "Add album or show" }).click();
		await this.page.getByRole("radio", { name: "Show" }).click();
		await this.page.getByLabel("Show name").fill(name);
		await this.page.getByRole("button", { name: "Create show" }).click();
	}

	async playTrack(name: string) {
		await this.page.getByRole("button", { name: `Play ${name}` }).click();
	}

	async addTrackToPlaylist(name: string) {
		await this.page.getByRole("button", { name: "Playlist options" }).first().click();
		await this.page.getByRole("menuitem", { name: "Add tracks" }).click();
		await this.page.getByRole("checkbox", { name: new RegExp(name) }).check();
		await this.page.getByRole("button", { name: "Add 1" }).click();
	}
 async createAlbum(name: string) {
  await this.page.getByRole("button", { name: "Add album or show" }).click();
  await this.page.getByLabel("Album name").fill(name);
  await this.page.getByRole("button", { name: "Create album" }).click();
 }

 async addCollectionTracks(names: string[]) {
  await this.page.getByRole("button", { name: "Add tracks" }).click();
  for (const name of names) await this.page.getByRole("checkbox", { name: new RegExp(name) }).check();
  await this.page.getByRole("dialog").getByRole("button", { name: `Add ${names.length} tracks` }).click();
 }

 async editPlaylist(name: string) {
  await this.page.getByRole("button", { name: "Playlist options" }).first().click();
  await this.page.getByRole("menuitem", { name: "Edit playlist" }).click();
  await this.page.getByRole("dialog").getByLabel("Name", { exact: true }).fill(name);
  await this.page.getByRole("button", { name: "Save changes" }).click();
 }

 async moveCollectionTrackUp(name: string) {
  await this.page.getByRole("button", { name: `Move ${name} up` }).click();
 }

 async removeCollectionTrack(name: string) {
  await this.page.getByRole("button", { name: `Remove ${name}` }).click();
  await this.page.getByRole("dialog").getByRole("button", { name: "Remove track", exact: true }).click();
 }

}

import type { Locator, Page } from "@playwright/test";

export class LibraryPage {
 readonly createPlaylistButton: Locator;
 readonly playlistName: Locator;
 readonly createPlaylistSubmit: Locator;
 readonly addCollectionButton: Locator;
 readonly showOption: Locator;
 readonly showName: Locator;
 readonly createShowButton: Locator;
 readonly albumName: Locator;
 readonly createAlbumButton: Locator;
 readonly playlistOptions: Locator;
 readonly addPlaylistTracks: Locator;
 readonly addOneTrack: Locator;
 readonly addCollectionTracksButton: Locator;
 readonly editPlaylistButton: Locator;
 readonly editPlaylistName: Locator;
 readonly saveChanges: Locator;
 readonly removeTrackConfirm: Locator;
 readonly playTrackButton: (name: string) => Locator;
 readonly trackCheckbox: (name: string) => Locator;
 readonly addSelectedTracks: (count: number) => Locator;
 readonly moveTrackUpButton: (name: string) => Locator;
 readonly removeTrackButton: (name: string) => Locator;

 constructor(private readonly page: Page) {
  const dialog = page.getByRole("dialog");
  this.createPlaylistButton = page.getByRole("button", { name: "Create playlist" }).first();
  this.playlistName = page.getByLabel("Name", { exact: true });
  this.createPlaylistSubmit = dialog.getByRole("button", { name: "Create playlist" });
  this.addCollectionButton = page.getByRole("button", { name: "Add album or show" });
  this.showOption = page.getByRole("radio", { name: "Show" });
  this.showName = page.getByLabel("Show name");
  this.createShowButton = page.getByRole("button", { name: "Create show" });
  this.albumName = page.getByLabel("Album name");
  this.createAlbumButton = page.getByRole("button", { name: "Create album" });
  this.playlistOptions = page.getByRole("button", { name: "Playlist options" }).first();
  this.addPlaylistTracks = page.getByRole("menuitem", { name: "Add tracks" });
  this.addOneTrack = page.getByRole("button", { name: "Add 1" });
  this.addCollectionTracksButton = page.getByRole("button", { name: "Add tracks" });
  this.editPlaylistButton = page.getByRole("menuitem", { name: "Edit playlist" });
  this.editPlaylistName = dialog.getByLabel("Name", { exact: true });
  this.saveChanges = page.getByRole("button", { name: "Save changes" });
  this.removeTrackConfirm = dialog.getByRole("button", { name: "Remove track", exact: true });
  this.playTrackButton = (name) => page.getByRole("button", { name: `Play ${name}` });
  this.trackCheckbox = (name) => page.getByRole("checkbox", { name: new RegExp(name) });
  this.addSelectedTracks = (count) => dialog.getByRole("button", { name: `Add ${count} tracks` });
  this.moveTrackUpButton = (name) => page.getByRole("button", { name: `Move ${name} up` });
  this.removeTrackButton = (name) => page.getByRole("button", { name: `Remove ${name}` });
 }

 async open(path: string) {
  await this.page.addInitScript(() => localStorage.setItem("plot.access_token", "test-token"));
  await this.page.goto(path);
 }
 async createPlaylist(name: string) {
  await this.createPlaylistButton.click();
  await this.playlistName.fill(name);
  await this.createPlaylistSubmit.click();
 }
 async createShow(name: string) {
  await this.addCollectionButton.click();
  await this.showOption.click();
  await this.showName.fill(name);
  await this.createShowButton.click();
 }
 async playTrack(name: string) {
  await this.playTrackButton(name).click();
 }
 async addTrackToPlaylist(name: string) {
  await this.playlistOptions.click();
  await this.addPlaylistTracks.click();
  await this.trackCheckbox(name).check();
  await this.addOneTrack.click();
 }
 async createAlbum(name: string) {
  await this.addCollectionButton.click();
  await this.albumName.fill(name);
  await this.createAlbumButton.click();
 }
 async addCollectionTracks(names: string[]) {
  await this.addCollectionTracksButton.click();
  for (const name of names) await this.trackCheckbox(name).check();
  await this.addSelectedTracks(names.length).click();
 }
 async editPlaylist(name: string) {
  await this.playlistOptions.click();
  await this.editPlaylistButton.click();
  await this.editPlaylistName.fill(name);
  await this.saveChanges.click();
 }
 async moveCollectionTrackUp(name: string) {
  await this.moveTrackUpButton(name).click();
 }
 async removeCollectionTrack(name: string) {
  await this.removeTrackButton(name).click();
  await this.removeTrackConfirm.click();
 }
}

import type { Locator, Page } from "@playwright/test";

export class CollectionsPage {
 readonly addCollection: Locator;
 readonly showOption: Locator;
 readonly showName: Locator;
 readonly createShowButton: Locator;
 readonly albumName: Locator;
 readonly createAlbumButton: Locator;
 readonly addTracks: Locator;
 readonly removeTrackConfirm: Locator;
 constructor(private readonly page: Page) {
  this.addCollection = page.getByRole("button", { name: "Add album or show" });
  this.showOption = page.getByRole("radio", { name: "Show" });
  this.showName = page.getByLabel("Show name");
  this.createShowButton = page.getByRole("button", { name: "Create show" });
  this.albumName = page.getByLabel("Album name");
  this.createAlbumButton = page.getByRole("button", { name: "Create album" });
  this.addTracks = page.getByRole("button", { name: "Add tracks" });
  this.removeTrackConfirm = page.getByRole("dialog").getByRole("button", { name: "Remove track", exact: true });
 }
 trackCheckbox(name: string) { return this.page.getByRole("checkbox", { name: new RegExp(name) }); }
 addSelectedTracks(count: number) { return this.page.getByRole("dialog").getByRole("button", { name: `Add ${count} tracks` }); }
 moveTrackUp(name: string) { return this.page.getByRole("button", { name: `Move ${name} up` }); }
 removeTrackButton(name: string) { return this.page.getByRole("button", { name: `Remove ${name}` }); }
 async createShow(name: string) {
  await this.addCollection.click();
  await this.showOption.click();
  await this.showName.fill(name);
  await this.createShowButton.click();
 }
 async createAlbum(name: string) {
  await this.addCollection.click();
  await this.albumName.fill(name);
  await this.createAlbumButton.click();
 }
 async addCollectionTracks(names: string[]) {
  await this.addTracks.click();
  for (const name of names) await this.trackCheckbox(name).check();
  await this.addSelectedTracks(names.length).click();
 }
 async moveCollectionTrackUp(name: string) { await this.moveTrackUp(name).click(); }
 async removeCollectionTrack(name: string) {
  await this.removeTrackButton(name).click();
  await this.removeTrackConfirm.click();
 }
}

import type { Locator, Page } from "@playwright/test";

export class PlaylistPage {
 readonly options: Locator;
 readonly addTracks: Locator;
 readonly addOne: Locator;
 readonly editButton: Locator;
 readonly name: Locator;
 readonly save: Locator;
 constructor(private readonly page: Page) {
  this.options = page.getByRole("button", { name: "Playlist options" }).first();
  this.addTracks = page.getByRole("menuitem", { name: "Add tracks" });
  this.addOne = page.getByRole("button", { name: "Add 1" });
  this.editButton = page.getByRole("menuitem", { name: "Edit playlist" });
  this.name = page.getByRole("dialog").getByLabel("Name", { exact: true });
  this.save = page.getByRole("button", { name: "Save changes" });
 }
 trackCheckbox(name: string) { return this.page.getByRole("checkbox", { name: new RegExp(name) }); }
 async addTrack(name: string) {
  await this.options.click();
  await this.addTracks.click();
  await this.trackCheckbox(name).check();
  await this.addOne.click();
 }
 async edit(name: string) {
  await this.options.click();
  await this.editButton.click();
  await this.name.fill(name);
  await this.save.click();
 }
}

import type { Locator, Page } from "@playwright/test";

export class HomePage {
 readonly createButton: Locator;
 readonly playlistName: Locator;
 readonly createSubmit: Locator;
 constructor(page: Page) {
  this.createButton = page.getByRole("button", { name: "Create playlist" }).first();
  this.playlistName = page.getByLabel("Name", { exact: true });
  this.createSubmit = page.getByRole("dialog").getByRole("button", { name: "Create playlist" });
 }
 async createPlaylist(name: string) {
  await this.createButton.click();
  await this.playlistName.fill(name);
  await this.createSubmit.click();
 }
}

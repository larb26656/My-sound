import type { Locator, Page } from "@playwright/test";

export class RadioPage {
 readonly addFirstStation: Locator;
 readonly name: Locator;
 readonly streamUrl: Locator;
 readonly addStation: Locator;
 readonly saveChanges: Locator;
 readonly deleteStation: Locator;

 constructor(private page: Page) {
  this.addFirstStation = page.getByRole("button", { name: "Add your first station" });
  this.name = page.getByLabel("Name", { exact: true });
  this.streamUrl = page.getByLabel("Stream URL");
  this.addStation = page.getByRole("button", { name: "Add station" });
  this.saveChanges = page.getByRole("button", { name: "Save changes" });
  this.deleteStation = page.getByRole("button", { name: "Delete station" });
 }

 editButton(stationName: string): Locator {
  return this.page.getByRole("button", { name: `Edit ${stationName}` });
 }

 deleteButton(stationName: string): Locator {
  return this.page.getByRole("button", { name: `Delete ${stationName}` });
 }

 async open() {
  await this.page.addInitScript(() => localStorage.setItem("plot.access_token", "test-token"));
  await this.page.goto("/radio");
 }
 async create(name: string, url: string) {
  await this.addFirstStation.click();
  await this.name.fill(name);
  await this.streamUrl.fill(url);
  await this.addStation.click();
 }
 async edit(name: string, newName: string) {
  await this.editButton(name).click();
  await this.name.fill(newName);
  await this.saveChanges.click();
 }
 async remove(name: string) {
  await this.deleteButton(name).click();
  await this.deleteStation.click();
 }
}

import type { Page } from "@playwright/test";

export class RadioPage {
 constructor(private page: Page) {}
 async open() {
  await this.page.addInitScript(() => localStorage.setItem("plot.access_token", "test-token"));
  await this.page.goto("/radio");
 }
 async create(name: string, url: string) {
  await this.page.getByRole("button", { name: "Add your first station" }).click();
  await this.page.getByLabel("Name", { exact: true }).fill(name);
  await this.page.getByLabel("Stream URL").fill(url);
  await this.page.getByRole("button", { name: "Add station" }).click();
 }
 async edit(name: string, newName: string) {
  await this.page.getByRole("button", { name: `Edit ${name}` }).click();
  await this.page.getByLabel("Name", { exact: true }).fill(newName);
  await this.page.getByRole("button", { name: "Save changes" }).click();
 }
 async remove(name: string) {
  await this.page.getByRole("button", { name: `Delete ${name}` }).click();
  await this.page.getByRole("button", { name: "Delete station" }).click();
 }
}


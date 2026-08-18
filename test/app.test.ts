import { describe, expect, test } from "bun:test"
import { createTestRenderer } from "@opentui/core/testing"
import { loadConfiguredActions } from "../src/actions"
import { PaletteApp } from "../src/app"
import type { HerdrRunner } from "../src/types"

const runner: HerdrRunner = { run: async () => "" }
const active = { workspaceId: "w1", tabId: "t1", paneId: "p1" }

describe("command palette", () => {
  test("keeps command labels primary and selected metadata secondary", async () => {
    const setup = await createTestRenderer({ width: 70, height: 16 })
    try {
      const app = new PaletteApp(setup.renderer, await loadConfiguredActions(""), runner, active, "")
      app.mount()
      await setup.flush()
      await setup.mockInput.typeText("rename")
      await setup.flush()

      const frame = setup.captureCharFrame()
      expect(frame).toContain("Commands  3")
      expect(frame).toContain("Rename workspace")
      expect(frame).toContain("workspace  ·  Rename the active workspace  ·  prefix+shift+w")
    } finally {
      setup.renderer.destroy()
    }
  })

  test("shows a quiet empty state beneath the search", async () => {
    const setup = await createTestRenderer({ width: 70, height: 16 })
    try {
      const app = new PaletteApp(setup.renderer, await loadConfiguredActions(""), runner, active, "")
      app.mount()
      await setup.flush()
      await setup.mockInput.typeText("nothing here")
      await setup.flush()

      const frame = setup.captureCharFrame()
      expect(frame).toContain("Commands  0")
      expect(frame).toContain("No commands match “nothing here”")
    } finally {
      setup.renderer.destroy()
    }
  })

  test("reduces confirmation to the action, prompt, and controls", async () => {
    const setup = await createTestRenderer({ width: 70, height: 16 })
    try {
      const app = new PaletteApp(setup.renderer, await loadConfiguredActions(""), runner, active, "")
      app.mount()
      await setup.flush()
      await setup.mockInput.typeText("close workspace")
      setup.mockInput.pressEnter()
      await setup.flush()

      const frame = setup.captureCharFrame()
      expect(frame).toContain("Close workspace")
      expect(frame).toContain("close the active workspace?")
      expect(frame).toContain("y / enter confirm   ·   n / esc cancel")
      expect(frame).not.toContain("Search commands or shortcuts…")
    } finally {
      setup.renderer.destroy()
    }
  })
})

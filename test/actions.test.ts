import { describe, expect, test } from "bun:test"
import { commandArgs, filterActions, loadConfiguredActions, loadPluginActions } from "../src/actions"
import type { ActiveContext, HerdrRunner } from "../src/types"

const active: ActiveContext = { workspaceId: "w1", tabId: "t2", paneId: "p3" }

describe("command discovery", () => {
  test("finds every rename action", async () => {
    const actions = await loadConfiguredActions("")
    expect(filterActions(actions, "rename").map((action) => action.title)).toEqual([
      "Rename workspace",
      "Rename tab",
      "Rename pane",
    ])
  })

  test("matches multiple tokens and configured bindings", async () => {
    const actions = await loadConfiguredActions("")
    expect(filterActions(actions, "pane right").map((action) => action.title)).toEqual(["Split pane right", "Focus pane right"])
    expect(filterActions(actions, "prefix+shift+t").map((action) => action.title)).toEqual(["Rename tab"])
  })

  test("reads binding overrides and custom commands", async () => {
    const directory = await Bun.$`mktemp -d`.text()
    const path = `${directory.trim()}/config.toml`
    await Bun.write(
      path,
      `[keys]
rename_workspace = "prefix+r"
rename_tab = ""

[[keys.command]]
key = "prefix+alt+g"
type = "popup"
command = "lazygit"
description = "Git UI"

[[keys.command]]
key = "prefix+space"
type = "plugin_action"
command = "herdr.locksmith.open"
description = "Open command palette"
`,
    )
    const actions = await loadConfiguredActions(path)
    expect(actions.find((action) => action.id === "rename-workspace")?.binding).toBe("prefix+r")
    expect(actions.find((action) => action.id === "rename-tab")?.binding).toBe("")
    expect(actions.find((action) => action.id === "custom-0")).toMatchObject({ title: "Git UI", command: "lazygit" })
    expect(actions.some((action) => action.command === "herdr.locksmith.open")).toBe(false)
  })

  test("loads and qualifies installed plugin actions", async () => {
    const runner: HerdrRunner = {
      async run() {
        return JSON.stringify({
          result: {
            actions: [
              { plugin_id: "example.tools", action_id: "deploy", title: "Deploy", description: "Deploy the app" },
              { plugin_id: "herdr.locksmith", action_id: "open", title: "Open" },
            ],
          },
        })
      },
    }
    const actions = await loadPluginActions(runner)
    expect(actions).toHaveLength(1)
    expect(actions[0]?.command).toBe("example.tools.deploy")
  })
})

describe("command execution", () => {
  test("builds CLI arguments from active Herdr context", () => {
    expect(commandArgs(action("rename-workspace"), active, "api work")).toEqual(["workspace", "rename", "w1", "api work"])
    expect(commandArgs(action("rename-tab"), active, "tests")).toEqual(["tab", "rename", "t2", "tests"])
    expect(commandArgs(action("rename-pane"), active, "server")).toEqual(["pane", "rename", "p3", "server"])
    expect(commandArgs(action("split-right"), active)).toEqual(["pane", "split", "p3", "--direction", "right", "--focus"])
  })
})

function action(operation: Parameters<typeof commandArgs>[0]["operation"]): Parameters<typeof commandArgs>[0] {
  return { id: operation, title: operation, category: "test", description: "", binding: "", operation, inputMode: "none" }
}

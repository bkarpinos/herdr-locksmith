import { afterEach, describe, expect, test } from "bun:test"
import { chmod, mkdtemp } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { activeContext } from "../src/herdr"

const contextKeys = [
  "LOCKSMITH_WORKSPACE_ID",
  "LOCKSMITH_TAB_ID",
  "LOCKSMITH_PANE_ID",
  "HERDR_ACTIVE_WORKSPACE_ID",
  "HERDR_ACTIVE_TAB_ID",
  "HERDR_ACTIVE_PANE_ID",
] as const
const originalEnvironment = Object.fromEntries(contextKeys.map((key) => [key, process.env[key]]))

afterEach(() => {
  for (const key of contextKeys) {
    const value = originalEnvironment[key]
    if (value === undefined) delete process.env[key]
    else process.env[key] = value
  }
})

describe("focused context", () => {
  test("prefers the focus captured by the invoking action", () => {
    process.env.HERDR_ACTIVE_WORKSPACE_ID = "stale-workspace"
    process.env.HERDR_ACTIVE_TAB_ID = "stale-tab"
    process.env.HERDR_ACTIVE_PANE_ID = "stale-pane"
    process.env.LOCKSMITH_WORKSPACE_ID = "focused-workspace"
    process.env.LOCKSMITH_TAB_ID = "focused-tab"
    process.env.LOCKSMITH_PANE_ID = "focused-pane"

    expect(activeContext()).toEqual({ workspaceId: "focused-workspace", tabId: "focused-tab", paneId: "focused-pane" })
  })

  test("open script forwards action context into the popup", async () => {
    const directory = await mkdtemp(join(tmpdir(), "locksmith-test-"))
    const fakeHerdr = join(directory, "herdr")
    await Bun.write(fakeHerdr, '#!/bin/sh\nprintf "%s\\n" "$@"\n')
    await chmod(fakeHerdr, 0o700)

    const child = Bun.spawn(["sh", "scripts/open.sh"], {
      cwd: join(import.meta.dir, ".."),
      env: {
        ...process.env,
        HERDR_BIN_PATH: fakeHerdr,
        HERDR_WORKSPACE_ID: "w1",
        HERDR_TAB_ID: "t2",
        HERDR_PANE_ID: "p3",
      },
      stdout: "pipe",
      stderr: "pipe",
    })
    const output = await new Response(child.stdout).text()
    expect(await child.exited).toBe(0)
    expect(output.trim().split("\n")).toEqual([
      "plugin",
      "pane",
      "open",
      "--plugin",
      "herdr.locksmith",
      "--entrypoint",
      "palette",
      "--env",
      "LOCKSMITH_WORKSPACE_ID=w1",
      "--env",
      "LOCKSMITH_TAB_ID=t2",
      "--env",
      "LOCKSMITH_PANE_ID=p3",
    ])
  })
})

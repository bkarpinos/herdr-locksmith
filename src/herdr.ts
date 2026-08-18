import type { HerdrRunner } from "./types"

export function createHerdrRunner(path = process.env.HERDR_BIN_PATH || "herdr"): HerdrRunner {
  return {
    async run(args: string[]): Promise<string> {
      const process = Bun.spawn([path, ...args], { stdout: "pipe", stderr: "pipe" })
      const [stdout, stderr, exitCode] = await Promise.all([
        new Response(process.stdout).text(),
        new Response(process.stderr).text(),
        process.exited,
      ])
      if (exitCode !== 0) throw new Error(stderr.trim() || stdout.trim() || `${path} exited with ${exitCode}`)
      return stdout
    },
  }
}

export function activeContext() {
  return {
    workspaceId: firstSet("LOCKSMITH_WORKSPACE_ID", "HERDR_ACTIVE_WORKSPACE_ID", "HERDR_WORKSPACE_ID"),
    tabId: firstSet("LOCKSMITH_TAB_ID", "HERDR_ACTIVE_TAB_ID", "HERDR_TAB_ID"),
    paneId: firstSet("LOCKSMITH_PANE_ID", "HERDR_ACTIVE_PANE_ID", "HERDR_PANE_ID"),
  }
}

function firstSet(...names: string[]): string {
  for (const name of names) {
    const value = process.env[name]
    if (value) return value
  }
  return ""
}

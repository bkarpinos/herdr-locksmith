import { homedir } from "node:os"
import { join } from "node:path"
import { loadConfiguredActions, loadPluginActions } from "./actions"
import { runPalette } from "./app"
import { activeContext, createHerdrRunner } from "./herdr"

const runner = createHerdrRunner()
const configPath = process.env.HERDR_CONFIG_PATH || join(homedir(), ".config", "herdr", "config.toml")

let warning = ""
let actions
try {
  actions = await loadConfiguredActions(configPath)
} catch (error) {
  const { builtinActions } = await import("./actions")
  actions = builtinActions()
  warning = `config unavailable: ${error instanceof Error ? error.message : String(error)}`
}
try {
  actions.push(...(await loadPluginActions(runner)))
} catch (error) {
  const message = `plugin actions unavailable: ${error instanceof Error ? error.message : String(error)}`
  warning = warning ? `${warning}; ${message}` : message
}

await runPalette(actions, runner, activeContext(), warning)

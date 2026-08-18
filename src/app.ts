import {
  BoxRenderable,
  InputRenderable,
  InputRenderableEvents,
  SelectRenderable,
  SelectRenderableEvents,
  TextRenderable,
  bold,
  createCliRenderer,
  dim,
  fg,
  t,
  type CliRenderer,
  type KeyEvent,
  type SelectOption,
  type StyledText,
} from "@opentui/core"
import { commandArgs, filterActions, missingContext } from "./actions"
import type { Action, ActiveContext, HerdrRunner } from "./types"

type Mode = "search" | "input" | "confirm"

const palette = {
  accent: "#5cc8c8",
  muted: "#777f82",
  primary: "#f2f4f4",
  selected: "#183536",
}

export async function runPalette(actions: Action[], runner: HerdrRunner, active: ActiveContext, initialWarning = ""): Promise<void> {
  const renderer = await createCliRenderer({ exitOnCtrlC: false, targetFps: 30 })
  const app = new PaletteApp(renderer, actions, runner, active, initialWarning)
  app.mount()
}

export class PaletteApp {
  private readonly panel: BoxRenderable
  private readonly header: TextRenderable
  private readonly input: InputRenderable
  private readonly empty: TextRenderable
  private readonly menu: SelectRenderable
  private readonly message: TextRenderable
  private readonly detail: TextRenderable
  private readonly spacer: BoxRenderable
  private readonly footer: TextRenderable
  private mode: Mode = "search"
  private queryBeforeAction = ""
  private pending?: Action
  private status: string
  private busy = false

  constructor(
    private readonly renderer: CliRenderer,
    private readonly actions: Action[],
    private readonly runner: HerdrRunner,
    private readonly active: ActiveContext,
    initialWarning: string,
  ) {
    this.status = initialWarning
    this.panel = new BoxRenderable(renderer, {
      id: "palette",
      width: "100%",
      height: "100%",
      padding: 1,
      flexDirection: "column",
      gap: 1,
    })
    this.header = new TextRenderable(renderer, {
      id: "header",
      content: this.headerText(actions.length),
      fg: palette.primary,
      height: 1,
    })
    this.input = new InputRenderable(renderer, {
      id: "search",
      width: "100%",
      placeholder: "Search commands or shortcuts…",
      maxLength: 256,
      textColor: palette.primary,
      cursorColor: palette.accent,
      focusedBackgroundColor: "#151a1b",
    })
    this.menu = new SelectRenderable(renderer, {
      id: "commands",
      width: "100%",
      flexGrow: 1,
      options: this.optionsFor(actions),
      showDescription: false,
      showScrollIndicator: true,
      wrapSelection: true,
      showSelectionIndicator: true,
      selectedBackgroundColor: palette.selected,
      selectedTextColor: palette.primary,
      selectedDescriptionColor: palette.muted,
      descriptionColor: palette.muted,
      textColor: palette.primary,
      focusedBackgroundColor: "transparent",
    })
    this.empty = new TextRenderable(renderer, {
      id: "empty",
      content: "",
      fg: palette.muted,
      flexGrow: 1,
      visible: false,
    })
    this.message = new TextRenderable(renderer, { id: "message", content: "", fg: palette.muted, height: 1, visible: false })
    this.detail = new TextRenderable(renderer, {
      id: "detail",
      content: this.detailText(actions[0]),
      fg: palette.muted,
      height: 1,
    })
    this.spacer = new BoxRenderable(renderer, { id: "spacer", flexGrow: 1, visible: false })
    this.footer = new TextRenderable(renderer, { id: "footer", content: this.footerText(), fg: palette.muted, height: 1 })
  }

  mount(): void {
    this.panel.add(this.header)
    this.panel.add(this.message)
    this.panel.add(this.input)
    this.panel.add(this.empty)
    this.panel.add(this.menu)
    this.panel.add(this.detail)
    this.panel.add(this.spacer)
    this.panel.add(this.footer)
    this.renderer.root.add(this.panel)
    this.input.on(InputRenderableEvents.INPUT, (value: string) => this.updateResults(value))
    this.input.on(InputRenderableEvents.ENTER, (value: string) => {
      if (this.mode === "search") void this.beginSelected()
      else if (this.mode === "input") void this.executePending(value)
    })
    this.menu.on(SelectRenderableEvents.ITEM_SELECTED, () => void this.beginSelected())
    this.menu.on(SelectRenderableEvents.SELECTION_CHANGED, () => {
      this.updateDetail()
      this.footer.content = this.footerText()
    })
    this.renderer.keyInput.on("keypress", (key: KeyEvent) => this.handleKey(key))
    this.input.focus()
  }

  private handleKey(key: KeyEvent): void {
    if (key.ctrl && key.name === "c") {
      this.renderer.destroy()
      return
    }
    if (this.busy) return

    if (this.mode === "confirm") {
      if (key.name === "escape" || key.name.toLowerCase() === "n") this.returnToSearch()
      else if (key.name === "return" || key.name.toLowerCase() === "y") void this.executePending("")
      return
    }
    if (key.name === "escape") {
      if (this.mode === "input") this.returnToSearch()
      else if (this.input.value) {
        this.input.value = ""
        this.status = ""
        this.updateResults("")
      } else this.renderer.destroy()
      return
    }
    if (this.mode !== "search") return
    if (key.name === "up" || (key.ctrl && key.name === "p")) {
      this.status = ""
      this.menu.moveUp()
    } else if (key.name === "down" || (key.ctrl && key.name === "n")) {
      this.status = ""
      this.menu.moveDown()
    }
  }

  private updateResults(query: string, preserveStatus = false): void {
    if (this.mode !== "search") return
    if (!preserveStatus) this.status = ""
    const filtered = filterActions(this.actions, query)
    this.menu.options = this.optionsFor(filtered)
    this.header.content = this.headerText(filtered.length)
    this.menu.visible = filtered.length > 0
    this.empty.visible = filtered.length === 0
    this.empty.content = query.trim() ? `No commands match “${query.trim()}”` : "No commands available"
    this.detail.visible = filtered.length > 0
    this.menu.setSelectedIndex(0)
    this.updateDetail()
    this.footer.content = this.footerText()
  }

  private async beginSelected(): Promise<void> {
    if (this.busy || this.mode !== "search") return
    const selected = this.menu.getSelectedOption()?.value as Action | undefined
    if (!selected) return
    const reason = missingContext(selected, this.active)
    if (reason) {
      this.status = `${selected.title}: ${reason}`
      this.footer.content = this.footerText()
      return
    }
    this.pending = selected
    if (selected.inputMode === "none") {
      await this.executePending("")
      return
    }
    this.queryBeforeAction = this.input.value
    this.status = ""
    this.header.content = t`${bold(selected.title)}`
    this.menu.visible = false
    this.message.visible = true
    this.detail.visible = false
    this.spacer.visible = true
    if (selected.inputMode === "text") {
      this.mode = "input"
      this.input.value = ""
      this.input.placeholder = selected.prompt || "value"
      this.message.content = selected.description
      this.input.focus()
    } else {
      this.mode = "confirm"
      this.input.visible = false
      this.input.blur()
      this.message.content = selected.prompt || "Run this command?"
    }
    this.footer.content = this.footerText()
  }

  private async executePending(input: string): Promise<void> {
    const action = this.pending
    if (!action || this.busy) return
    this.busy = true
    this.status = "running..."
    this.footer.content = this.status
    try {
      if (action.operation === "custom-command") await this.executeCustom(action)
      else await this.runner.run(commandArgs(action, this.active, input))
      this.renderer.destroy()
    } catch (error) {
      this.busy = false
      this.status = error instanceof Error ? error.message : String(error)
      if (this.mode === "input" && this.status.endsWith("cannot be empty")) {
        this.message.content = this.status
        this.footer.content = "enter run   esc back"
        this.input.focus()
        return
      }
      this.returnToSearch(true)
    }
  }

  private async executeCustom(action: Action): Promise<void> {
    if (action.commandType === "plugin_action") {
      await this.runner.run(["plugin", "action", "invoke", action.command || ""])
      return
    }
    if (!action.command) throw new Error("custom command is empty")
    const shell = process.env.SHELL || "/bin/sh"
    if (action.commandType === "shell") {
      Bun.spawn([shell, "-lc", action.command], { stdin: "ignore", stdout: "ignore", stderr: "ignore" }).unref()
      return
    }
    if (action.commandType !== "popup" && action.commandType !== "pane") {
      throw new Error(`unsupported custom command type: ${action.commandType || "missing"}`)
    }
    this.renderer.suspend()
    const child = Bun.spawn([shell, "-lc", action.command], { stdin: "inherit", stdout: "inherit", stderr: "inherit" })
    const exitCode = await child.exited
    this.renderer.resume()
    if (exitCode !== 0) throw new Error(`custom command exited with ${exitCode}`)
  }

  private returnToSearch(preserveStatus = false): void {
    this.mode = "search"
    this.pending = undefined
    this.header.content = this.headerText(this.actions.length)
    this.input.visible = true
    this.input.placeholder = "Search commands or shortcuts…"
    this.input.value = this.queryBeforeAction
    this.queryBeforeAction = ""
    this.menu.visible = true
    this.empty.visible = false
    this.message.visible = false
    this.detail.visible = true
    this.spacer.visible = false
    this.updateResults(this.input.value, preserveStatus)
    this.input.focus()
  }

  private optionsFor(actions: Action[]): SelectOption[] {
    return actions.map((action) => ({
      name: action.title,
      description: "",
      value: action,
    }))
  }

  private headerText(count: number): StyledText {
    return t`${bold("Commands")}  ${dim(count)}`
  }

  private updateDetail(): void {
    const action = this.menu.getSelectedOption()?.value as Action | undefined
    this.detail.content = this.detailText(action)
  }

  private detailText(action?: Action): StyledText | string {
    if (!action) return ""
    const description = action.description ? `  ·  ${action.description}` : ""
    const binding = action.binding ? `  ·  ${action.binding}` : "  ·  unbound"
    return t`${fg(palette.accent)(action.category)}${dim(description)}${dim(binding)}`
  }

  private footerText(): string {
    if (this.status) return this.status
    if (this.mode === "confirm") return "y / enter confirm   ·   n / esc cancel"
    if (this.mode === "input") return "enter run   ·   esc back"
    return "↑↓ move   ·   enter run   ·   esc close"
  }
}

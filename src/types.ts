export type Operation =
  | "reload-config"
  | "new-workspace"
  | "rename-workspace"
  | "close-workspace"
  | "new-tab"
  | "rename-tab"
  | "close-tab"
  | "rename-pane"
  | "split-right"
  | "split-down"
  | "focus-left"
  | "focus-down"
  | "focus-up"
  | "focus-right"
  | "zoom-pane"
  | "close-pane"
  | "plugin-action"
  | "custom-command"

export type InputMode = "none" | "text" | "confirm"

export interface ActiveContext {
  workspaceId: string
  tabId: string
  paneId: string
}

export interface Action {
  id: string
  title: string
  category: string
  description: string
  binding: string
  configKey?: string
  operation: Operation
  inputMode: InputMode
  prompt?: string
  commandType?: string
  command?: string
}

export interface HerdrRunner {
  run(args: string[]): Promise<string>
}

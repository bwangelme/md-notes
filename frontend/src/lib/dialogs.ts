import { reactive } from 'vue'

interface NameRequest {
  title: string
  value: string
  placeholder: string
  /** Does the work; a rejection is shown in the dialog, which stays open. */
  submit: (name: string) => Promise<void>
}

interface ConfirmRequest {
  title: string
  message: string
  action: string
  resolve: (ok: boolean) => void
}

/** The dialogs that can be asked for from anywhere; App.vue shows them. */
export const dialogs = reactive({
  name: null as NameRequest | null,
  confirm: null as ConfirmRequest | null,
  quickOpen: false,
  settings: false,
})

export function anyDialogOpen(): boolean {
  return !!dialogs.name || !!dialogs.confirm || dialogs.quickOpen || dialogs.settings
}

export function askName(request: NameRequest) {
  dialogs.name = request
}

export function askConfirm(title: string, message: string, action: string): Promise<boolean> {
  dialogs.confirm?.resolve(false)
  return new Promise((resolve) => (dialogs.confirm = { title, message, action, resolve }))
}

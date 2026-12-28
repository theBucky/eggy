import { theme } from '$client/launch'
import { ShellService } from '$client/mygo'
import type { Theme } from '$client/mygo'

export class Preferences {
  #checkOnLaunch = $state(localStorage.getItem('checkOnLaunch') === 'true')
  #theme = $state(theme)

  get checkOnLaunch(): boolean {
    return this.#checkOnLaunch
  }

  set checkOnLaunch(value: boolean) {
    this.#checkOnLaunch = value
    localStorage.setItem('checkOnLaunch', String(value))
  }

  get theme(): Theme {
    return this.#theme
  }

  set theme(value: Theme) {
    this.#theme = value
    void ShellService.setTheme(value)
  }
}

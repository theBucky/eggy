import type { App } from '$client/mygo'

export class QuitPrompt {
  apps = $state<Array<App>>([])
  #quit = $state.raw<PromiseWithResolvers<boolean>>()

  get open(): boolean {
    return this.#quit !== undefined
  }

  ask(app: App): Promise<boolean> {
    if (this.#quit === undefined) {
      this.#quit = Promise.withResolvers()
      this.apps = []
    }

    this.apps.push(app)

    return this.#quit.promise
  }

  answer(quit: boolean): void {
    this.#quit?.resolve(quit)
    this.#quit = undefined
  }
}

import { ShellService } from '$client/mygo'

export async function reveal(): Promise<void> {
  const { promise, resolve } = Promise.withResolvers<void>()

  // The first frame is on screen once the second begins.
  requestAnimationFrame(() => requestAnimationFrame(() => resolve()))
  // Covered and hidden windows draw no frames.
  setTimeout(resolve, 1000)

  await promise
  await ShellService.reveal()
}

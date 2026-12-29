let moving = Promise.resolve()

export function queueMove(move: () => Promise<void>): void {
  moving = moving.then(move)
}

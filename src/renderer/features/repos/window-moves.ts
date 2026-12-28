// The window has one plan at a time, also while one repository's page replaces another's.
let moving = Promise.resolve()

export function queueMove(move: () => Promise<void>): void {
  moving = moving.then(move)
}

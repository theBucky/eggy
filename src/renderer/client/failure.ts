import { isCallError } from 'mygo-runtime'

export type Failure = { status: 'failed'; message: string }

export function failure(cause: unknown): Failure {
  if (!isCallError(cause)) {
    throw cause
  }

  return { status: 'failed', message: cause.message }
}

import { checked, exec } from '$platform/exec'
import type { Options } from '$platform/exec'
import { loginEnv } from '$platform/login-env'

const env = loginEnv.then((env) => ({
  ...env,
  HOMEBREW_NO_AUTO_UPDATE: '1',
  HOMEBREW_NO_ENV_HINTS: '1',
  HOMEBREW_NO_EMOJI: '1'
}))

// brew prints its headlines to stderr as well, so a failure reads from the first error on.
function messageOf(stderr: string): string {
  const start = stderr.indexOf('Error: ')

  return (start === -1 ? stderr : stderr.slice(start + 'Error: '.length)).trim()
}

export async function brew(
  args: Array<string>,
  { env: extra, report }: Pick<Options, 'env' | 'report'> = {}
): Promise<string> {
  const ran = await exec('brew', args, { env: { ...(await env), ...extra }, report })
  const message = messageOf(ran.stderr)

  if (ran.exit !== 0 && message !== '') {
    throw new Error(message)
  }

  return checked(ran)
}

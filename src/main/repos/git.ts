import { exec } from '$platform/exec'
import { loginEnv } from '$platform/login-env'

export type Output = { ok: boolean; stdout: string; stderr: string }

const env = loginEnv.then((env) => ({ ...env, GIT_TERMINAL_PROMPT: '0' }))

export async function git(cwd: string, args: Array<string>): Promise<Output> {
  const { exit, stdout, stderr } = await exec('git', args, { cwd, env: await env })

  return { ok: exit === 0, stdout, stderr: exit instanceof Error ? exit.message : stderr }
}

export function messageOf({ stdout, stderr }: Output): string {
  return (stdout + stderr).trim()
}

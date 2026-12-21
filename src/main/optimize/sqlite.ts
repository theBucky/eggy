import { checked, exec } from '$platform/exec'

// An empty init file keeps the user's ~/.sqliterc from changing the output format.
export async function sqlite(
  database: string,
  statements: Array<string>,
  timeout: number
): Promise<string | undefined> {
  const ran = await exec(
    '/usr/bin/sqlite3',
    ['-init', '/dev/null', database, '.timeout 5000', ...statements],
    { timeout }
  )

  if (/database is (locked|busy)/.test(ran.stderr)) {
    return undefined
  }

  return checked(ran).trim()
}

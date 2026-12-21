import { execFileSync } from 'node:child_process'
import { mkdirSync, readFileSync, renameSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { expect, test } from 'vitest'
import { makeMac, openEggy } from './eggy'

function git(cwd: string, ...args: Array<string>): void {
  execFileSync('git', ['-c', 'user.name=Ada', '-c', 'user.email=ada@example.com', ...args], {
    cwd,
    stdio: 'pipe'
  })
}

function publish(repo: string, content: string): void {
  writeFileSync(join(repo, 'notes.txt'), content)
  git(repo, 'add', '--all')
  git(repo, 'commit', '--message', `Write ${content}`)
  git(repo, 'push', 'origin', 'HEAD:main')
}

test('checking finds new upstream commits, and pulling brings them into the working tree', async () => {
  const mac = makeMac()
  const theirs = join(mac.home, 'theirs')
  const mine = join(mac.home, 'repo/work/mine')

  git(mac.home, 'init', '--bare', '--initial-branch', 'main', 'origin.git')
  git(mac.home, 'clone', 'origin.git', 'theirs')
  publish(theirs, 'first')
  mkdirSync(join(mac.home, 'repo/work'), { recursive: true })
  git(mac.home, 'clone', 'origin.git', mine)
  publish(theirs, 'second')

  const page = await openEggy(mac)
  const main = page.getByRole('main')

  await main.getByRole('button', { name: 'Check', exact: true }).click()
  await main.getByText('1 behind', { exact: true }).waitFor()
  expect(readFileSync(join(mine, 'notes.txt'), 'utf8')).toBe('first')

  await main.getByRole('button', { name: 'mine' }).click()
  await main.getByRole('button', { name: 'Pull', exact: true }).click()
  await main.getByText('Up to date', { exact: true }).waitFor()
  expect(readFileSync(join(mine, 'notes.txt'), 'utf8')).toBe('second')

  await main.getByRole('button', { name: 'Write second' }).click()
  await main.getByRole('button', { name: 'notes.txt' }).click()
  await main.getByText('second', { exact: true }).waitFor()

  renameSync(mine, `${mine}-moved`)
  await main.getByRole('button', { name: 'Write first' }).click()
  await main.getByRole('alert').getByText("Couldn't read the commit").waitFor()
})

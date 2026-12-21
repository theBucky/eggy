import { expect, test } from 'vitest'
import { pagesOf } from './remote'

test.for([
  ['https://github.com/a/b.git', 'https://github.com/a/b', 'https://github.com/a/b/commit/'],
  ['git@github.com:a/b.git', 'https://github.com/a/b', 'https://github.com/a/b/commit/'],
  ['ssh://git@host.dev:2222/a/b', 'https://host.dev/a/b', 'https://host.dev/a/b/commit/'],
  ['http://host.dev:8080/a/b/', 'http://host.dev:8080/a/b', 'http://host.dev:8080/a/b/commit/'],
  ['git@bitbucket.org:a/b', 'https://bitbucket.org/a/b', 'https://bitbucket.org/a/b/commits/'],
  [
    'https://go.googlesource.com/go',
    'https://go.googlesource.com/go',
    'https://go.googlesource.com/go/+/'
  ]
] as const)('pagesOf links %s to its web page', ([remote, repo, commits]) => {
  expect(pagesOf(remote)).toEqual({ repo, commits })
})

test.for(['/srv/git/a.git', '../a', 'file:///srv/git/a.git', ''])(
  'pagesOf finds no web page for "%s"',
  (remote) => {
    expect(pagesOf(remote)).toBeUndefined()
  }
)

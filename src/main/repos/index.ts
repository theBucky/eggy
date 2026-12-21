import { dialog } from 'electron'
import type { BrowserWindow } from 'electron'
import type { Handlers } from '$platform/ipc'
import type { Requests } from '$shared/repos'
import { showCommit } from './commit'
import { scanRepos } from './scan'
import { fetchRepo, pullRepo } from './sync'

export function handlers(window: BrowserWindow): Handlers<Requests> {
  return {
    chooseRoot: async (_, current) => {
      const { canceled, filePaths } = await dialog.showOpenDialog(window, {
        defaultPath: current,
        properties: ['openDirectory']
      })

      return canceled ? undefined : filePaths[0]
    },
    scanRepos: (_, root) => scanRepos(root),
    fetchRepo: (_, path) => fetchRepo(path),
    pullRepo: (_, path, command) => pullRepo(path, command),
    showCommit: (_, path, hash) => showCommit(path, hash)
  }
}

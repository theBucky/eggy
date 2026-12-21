import { parse } from 'yaml'
import { z } from 'zod'
import { parseReply } from './parse'

const File = z.object({
  url: z.string(),
  sha512: z.string(),
  size: z.number().optional()
})

type File = z.infer<typeof File>

const UpdateInfo = z.object({
  version: z.string(),
  files: z.array(File),
  releaseDate: z.string().optional()
})

export type UpdateInfo = z.infer<typeof UpdateInfo>

export function parseUpdateInfo(yaml: string): UpdateInfo {
  return parseReply(UpdateInfo, parse(yaml))
}

export function pickArchive(files: Array<File>, arch: string): File {
  const isArm = (file: File): boolean => file.url.includes('arm64')
  const native = arch === 'arm64' && files.some(isArm)
  const zips = files.filter((file) => isArm(file) === native && file.url.endsWith('.zip'))
  const zip = zips.find((file) => file.url.includes(arch)) ?? zips.at(0)

  if (zip === undefined) {
    throw new Error('The update offers no zip archive for this Mac.')
  }

  return zip
}

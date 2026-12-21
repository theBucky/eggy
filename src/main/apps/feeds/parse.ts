import type { ZodType } from 'zod'

export function parseReply<Reply>(schema: ZodType<Reply>, reply: unknown): Reply {
  const parsed = schema.safeParse(reply)

  if (!parsed.success) {
    throw new Error('The update feed is malformed.')
  }

  return parsed.data
}

export function parseDate(text: string | null | undefined): number | undefined {
  const date = Date.parse(text ?? '')

  return Number.isNaN(date) ? undefined : date
}

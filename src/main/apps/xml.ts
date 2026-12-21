import { DOMParser, onErrorStopParsing } from '@xmldom/xmldom'
import type { Document } from '@xmldom/xmldom'

export function parseXml(text: string): Document {
  return new DOMParser({ onError: onErrorStopParsing }).parseFromString(text, 'text/xml')
}

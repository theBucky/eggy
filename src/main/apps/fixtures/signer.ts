import { generateKeyPairSync, sign } from 'node:crypto'

type Signer = { key: string; sign: (content: string | Buffer) => string }

export function makeSigner(): Signer {
  const { publicKey, privateKey } = generateKeyPairSync('ed25519')

  return {
    key: publicKey.export({ format: 'der', type: 'spki' }).subarray(-32).toString('base64'),
    sign: (content) => sign(null, Buffer.from(content), privateKey).toString('base64')
  }
}

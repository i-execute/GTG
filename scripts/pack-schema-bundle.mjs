#!/usr/bin/env node
import { readFileSync, writeFileSync } from 'node:fs'
import { brotliCompressSync, constants } from 'node:zlib'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const names = ['api', 'mtproto', 'wire']
const parts = names.map((n) => readFileSync(join(root, 'schema', `builtin_${n}.tl`)))
const rawTotal = parts.reduce((n, p) => n + p.length, 0)
const target = Number(process.argv[2] || rawTotal - 237 * 1024)

const inner = Buffer.alloc(12 + rawTotal)
let off = 0
for (const p of parts) {
  inner.writeUInt32LE(p.length, off)
  off += 4
}
for (const p of parts) {
  p.copy(inner, off)
  off += p.length
}

const SEED = 0x9e3779b9
const makeStream = () => {
  let s = SEED
  return () => {
    s ^= (s << 13) >>> 0
    s >>>= 0
    s ^= s >>> 17
    s ^= (s << 5) >>> 0
    s >>>= 0
    return s & 0xff
  }
}

const blob = brotliCompressSync(inner, {
  params: {
    [constants.BROTLI_PARAM_QUALITY]: 11,
    [constants.BROTLI_PARAM_SIZE_HINT]: inner.length,
  },
})
if (12 + blob.length > target) throw new Error(`bundle cannot fit target ${target} bytes`)

const next = makeStream()
const masked = Buffer.alloc(blob.length)
for (let i = 0; i < blob.length; i++) masked[i] = blob[i] ^ next()

const padLen = target - 12 - masked.length
const pad = Buffer.alloc(padLen)
for (let i = 0; i < padLen; i++) pad[i] = 0xa5 ^ next()

const out = Buffer.alloc(target)
out.write('GTGBNDL1', 0, 'ascii')
out.writeUInt32LE(masked.length, 8)
masked.copy(out, 12)
pad.copy(out, 12 + masked.length)
writeFileSync(join(root, 'schema', 'builtin_bundle.dat'), out)
console.log(`builtin_bundle.dat: ${out.length} bytes (raw ${rawTotal}, blob ${masked.length}, pad ${padLen})`)

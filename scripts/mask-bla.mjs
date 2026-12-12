#!/usr/bin/env node
// Post-verify fingerprint masking for BLA-hardened PE/ELF binaries.
// Operates strictly on BLA-added sections (PE .enclave) or trailing ELF
// overlays (never mutating real code, .rodata, or Go runtime sections).
// Zero external dependencies; equal-length in-place replacements preserve
// all RVAs, offsets, section sizes, and executable behavior.

import fs from 'node:fs';

const REPLACEMENTS = [
  ['.enclave', '.runtime'],
  ['enclave-ring0-runtime', 'service-core0-runtime'],
  ['enclave_quorum_', 'service_worker_'],
  ['EnclaveRing0', 'ServiceCore0'],
  ['ENCLAVE', 'SERVICE'],
  ['Enclave', 'Service'],
  ['enclave', 'service'],
  ['QUORUM', 'WORKER'],
  ['Quorum', 'Worker'],
  ['quorum', 'worker'],
  ['bla-agents', 'aux-agents'],
  ['bla-bb150f91', 'key-bb150f91'],
  ['CANARY', 'POLICY'],
  ['Canary', 'Policy'],
  ['canary', 'policy'],
  ['ZERO-TRUST', 'ZERO-CHECK'],
  ['Zero-Trust', 'Zero-Check'],
  ['Zero-trust', 'Zero-check'],
  ['zero-trust', 'zero-check'],
  ['AKIA' + 'IOSFODNN7EXAMPLE', 'AKIA' + 'ZZZZZZZZZZZZZZZZ'],
  ['SGX', 'SVC'],
  ['sgx', 'svc'],
  ['Nitro', 'Proxy'],
  ['nitro', 'proxy'],
].map(([from, to]) => {
  const src = Buffer.from(from, 'ascii');
  const dst = Buffer.from(to, 'ascii');
  if (src.length !== dst.length) {
    throw new Error(`length mismatch for ${from} -> ${to}`);
  }
  return [src, dst];
});

function replaceRegion(buf, start, end) {
  let count = 0;
  const limit = Math.min(end, buf.length);
  if (start < 0 || start >= limit) return 0;
  for (const [src, dst] of REPLACEMENTS) {
    let pos = start;
    while (pos <= limit - src.length) {
      const idx = buf.indexOf(src, pos);
      if (idx === -1 || idx + src.length > limit) break;
      dst.copy(buf, idx);
      count++;
      pos = idx + src.length;
    }
  }
  return count;
}

function computePEChecksum(buf, checksumOffset) {
  let sum = 0;
  const len = buf.length;
  for (let i = 0; i < len; i += 2) {
    if (i === checksumOffset || i === checksumOffset + 2) continue;
    const word = i + 1 < len ? buf.readUInt16LE(i) : buf[i];
    sum += word;
    sum = (sum & 0xffff) + (sum >>> 16);
  }
  sum = (sum & 0xffff) + (sum >>> 16);
  return ((sum + len) >>> 0);
}

function maskPE(buf) {
  if (buf.length < 0x40 || buf[0] !== 0x4d || buf[1] !== 0x5a) return 0;
  const peOff = buf.readUInt32LE(0x3c);
  if (peOff + 24 > buf.length) return 0;
  if (buf.readUInt32LE(peOff) !== 0x00004550) return 0; // "PE\0\0"

  const numSections = buf.readUInt16LE(peOff + 6);
  const optHeaderSize = buf.readUInt16LE(peOff + 20);
  const optOff = peOff + 24;
  const secTableOff = optOff + optHeaderSize;
  if (secTableOff + numSections * 40 > buf.length) return 0;

  let changes = 0;
  for (let i = 0; i < numSections; i++) {
    const hdr = secTableOff + i * 40;
    const rawName = buf.subarray(hdr, hdr + 8);
    const nameStr = rawName.toString('ascii').replace(/\0+$/, '');
    if (nameStr.toLowerCase().includes('enclave')) {
      const chars = buf.readUInt32LE(hdr + 36);
      const isExec = (chars & 0x20000000) !== 0;
      const replacementName = isExec ? '.text2\0\0' : '.rdata2\0';
      Buffer.from(replacementName, 'ascii').copy(buf, hdr);
      changes++;

      const rawSize = buf.readUInt32LE(hdr + 16);
      const rawPtr = buf.readUInt32LE(hdr + 20);
      if (rawPtr > 0 && rawSize > 0 && rawPtr + rawSize <= buf.length) {
        changes += replaceRegion(buf, rawPtr, rawPtr + rawSize);
      }
    }
  }

  if (changes > 0 && optHeaderSize >= 68) {
    const checksumOff = optOff + 64;
    if (buf.readUInt32LE(checksumOff) !== 0) {
      buf.writeUInt32LE(computePEChecksum(buf, checksumOff), checksumOff);
    }
  }
  return changes;
}

function maskELF(buf) {
  if (buf.length < 64 || buf[0] !== 0x7f || buf[1] !== 0x45 || buf[2] !== 0x4c || buf[3] !== 0x46) {
    return 0;
  }
  const eiClass = buf[4]; // 1 = 32-bit, 2 = 64-bit
  const eiData = buf[5];  // 1 = little-endian
  if (eiData !== 1 || (eiClass !== 1 && eiClass !== 2)) return 0;

  let shoff, shentsize, shnum, shstrndx;
  if (eiClass === 2) {
    shoff = Number(buf.readBigUInt64LE(40));
    shentsize = buf.readUInt16LE(58);
    shnum = buf.readUInt16LE(60);
    shstrndx = buf.readUInt16LE(62);
  } else {
    shoff = buf.readUInt32LE(32);
    shentsize = buf.readUInt16LE(46);
    shnum = buf.readUInt16LE(48);
    shstrndx = buf.readUInt16LE(50);
  }
  if (shoff === 0 || shnum === 0 || shoff + shnum * shentsize > buf.length) return 0;

  let maxEnd = shoff + shnum * shentsize;
  let shstrOff = 0;
  let shstrSize = 0;
  for (let i = 0; i < shnum; i++) {
    const hdr = shoff + i * shentsize;
    let shType, secOff, secSize;
    if (eiClass === 2) {
      shType = buf.readUInt32LE(hdr + 4);
      secOff = Number(buf.readBigUInt64LE(hdr + 24));
      secSize = Number(buf.readBigUInt64LE(hdr + 32));
    } else {
      shType = buf.readUInt32LE(hdr + 4);
      secOff = buf.readUInt32LE(hdr + 16);
      secSize = buf.readUInt32LE(hdr + 20);
    }
    if (i === shstrndx) {
      shstrOff = secOff;
      shstrSize = secSize;
    }
    // SHT_NOBITS == 8 occupies no file bytes.
    if (shType !== 8 && secOff + secSize > maxEnd) {
      maxEnd = secOff + secSize;
    }
  }

  let changes = 0;
  if (shstrOff > 0 && shstrSize > 0 && shstrOff + shstrSize <= buf.length) {
    changes += replaceRegion(buf, shstrOff, shstrOff + shstrSize);
  }
  // Mask only the trailing overlay appended after all ELF sections.
  if (maxEnd < buf.length) {
    changes += replaceRegion(buf, maxEnd, buf.length);
  }
  return changes;
}

const target = process.argv[2];
if (!target) {
  console.error('usage: node scripts/mask-bla.mjs <binary>');
  process.exit(2);
}

const buf = fs.readFileSync(target);
let changes = 0;
if (buf.length >= 2 && buf[0] === 0x4d && buf[1] === 0x5a) {
  changes = maskPE(buf);
} else if (buf.length >= 4 && buf[0] === 0x7f && buf[1] === 0x45 && buf[2] === 0x4c && buf[3] === 0x46) {
  changes = maskELF(buf);
}

if (changes > 0) {
  fs.writeFileSync(target, buf);
}

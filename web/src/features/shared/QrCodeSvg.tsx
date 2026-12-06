// Zero-dependency ISO/IEC 18004 QR Code encoder (Byte mode UTF-8, Level L, Versions 1..10).
// Renders a crisp, theme-safe <svg> without any external runtime dependency or network call.

type VersionSpec = {
  totalData: number;
  ecPerBlock: number;
  blocks: number[];
  align: number[];
};

const VERSION_SPECS: Record<number, VersionSpec> = {
  1: { totalData: 19, ecPerBlock: 7, blocks: [19], align: [] },
  2: { totalData: 34, ecPerBlock: 10, blocks: [34], align: [6, 18] },
  3: { totalData: 55, ecPerBlock: 15, blocks: [55], align: [6, 22] },
  4: { totalData: 80, ecPerBlock: 20, blocks: [80], align: [6, 26] },
  5: { totalData: 108, ecPerBlock: 26, blocks: [108], align: [6, 30] },
  6: { totalData: 136, ecPerBlock: 18, blocks: [68, 68], align: [6, 34] },
  7: { totalData: 156, ecPerBlock: 20, blocks: [78, 78], align: [6, 22, 38] },
  8: { totalData: 194, ecPerBlock: 24, blocks: [97, 97], align: [6, 24, 42] },
  9: {
    totalData: 232,
    ecPerBlock: 30,
    blocks: [116, 116],
    align: [6, 26, 46],
  },
  10: {
    totalData: 274,
    ecPerBlock: 18,
    blocks: [68, 68, 69, 69],
    align: [6, 28, 50],
  },
};

const GF_EXP = new Uint8Array(512);
const GF_LOG = new Uint8Array(256);
(() => {
  let x = 1;
  for (let i = 0; i < 255; i++) {
    GF_EXP[i] = x;
    GF_LOG[x] = i;
    x <<= 1;
    if (x & 0x100) x ^= 0x11d;
  }
  for (let i = 255; i < 512; i++) {
    GF_EXP[i] = GF_EXP[i - 255];
  }
})();

function gfMul(a: number, b: number): number {
  if (a === 0 || b === 0) return 0;
  return GF_EXP[GF_LOG[a] + GF_LOG[b]];
}

function rsGeneratorPoly(degree: number): Uint8Array {
  let poly = new Uint8Array([1]);
  for (let i = 0; i < degree; i++) {
    const next = new Uint8Array(poly.length + 1);
    const root = GF_EXP[i];
    for (let j = 0; j < poly.length; j++) {
      next[j] ^= poly[j];
      next[j + 1] ^= gfMul(poly[j], root);
    }
    poly = next;
  }
  return poly;
}

function rsRemainder(data: Uint8Array, degree: number): Uint8Array {
  const gen = rsGeneratorPoly(degree);
  const result = new Uint8Array(degree);
  for (const byte of data) {
    const factor = byte ^ result[0];
    result.copyWithin(0, 1);
    result[degree - 1] = 0;
    for (let i = 0; i < degree; i++) {
      result[i] ^= gfMul(gen[i + 1], factor);
    }
  }
  return result;
}

function pickVersion(byteLength: number): number {
  for (let v = 1; v <= 10; v++) {
    const countBits = v <= 9 ? 8 : 16;
    const capacityBits = VERSION_SPECS[v].totalData * 8;
    if (4 + countBits + byteLength * 8 <= capacityBits) {
      return v;
    }
  }
  return 0;
}

function buildCodewords(bytes: Uint8Array, version: number): Uint8Array {
  const spec = VERSION_SPECS[version];
  const bits: number[] = [];
  const pushBits = (val: number, len: number) => {
    for (let i = len - 1; i >= 0; i--) {
      bits.push((val >>> i) & 1);
    }
  };

  // Byte mode indicator (0100)
  pushBits(0b0100, 4);
  pushBits(bytes.length, version <= 9 ? 8 : 16);
  for (const b of bytes) {
    pushBits(b, 8);
  }

  const capacityBits = spec.totalData * 8;
  const terminator = Math.min(4, capacityBits - bits.length);
  pushBits(0, terminator);
  while (bits.length % 8 !== 0) {
    bits.push(0);
  }

  const dataBytes = new Uint8Array(spec.totalData);
  for (let i = 0; i < bits.length / 8; i++) {
    let val = 0;
    for (let b = 0; b < 8; b++) {
      val = (val << 1) | bits[i * 8 + b];
    }
    dataBytes[i] = val;
  }
  let padToggle = true;
  for (let i = bits.length / 8; i < spec.totalData; i++) {
    dataBytes[i] = padToggle ? 0xec : 0x11;
    padToggle = !padToggle;
  }

  const dataBlocks: Uint8Array[] = [];
  const ecBlocks: Uint8Array[] = [];
  let offset = 0;
  for (const blockLen of spec.blocks) {
    const block = dataBytes.slice(offset, offset + blockLen);
    offset += blockLen;
    dataBlocks.push(block);
    ecBlocks.push(rsRemainder(block, spec.ecPerBlock));
  }

  const out: number[] = [];
  const maxDataLen = Math.max(...spec.blocks);
  for (let i = 0; i < maxDataLen; i++) {
    for (const block of dataBlocks) {
      if (i < block.length) out.push(block[i]);
    }
  }
  for (let i = 0; i < spec.ecPerBlock; i++) {
    for (const block of ecBlocks) {
      out.push(block[i]);
    }
  }
  return new Uint8Array(out);
}

function formatInfoBits(mask: number): number {
  // EC Level L = 01
  const data = (0b01 << 3) | mask;
  let rem = data << 10;
  for (let i = 14; i >= 10; i--) {
    if ((rem >>> i) & 1) {
      rem ^= 0x537 << (i - 10);
    }
  }
  return ((data << 10) | rem) ^ 0x5412;
}

function versionInfoBits(version: number): number {
  let rem = version << 12;
  for (let i = 17; i >= 12; i--) {
    if ((rem >>> i) & 1) {
      rem ^= 0x1f25 << (i - 12);
    }
  }
  return (version << 12) | rem;
}

function maskBit(mask: number, row: number, col: number): boolean {
  switch (mask) {
    case 0:
      return (row + col) % 2 === 0;
    case 1:
      return row % 2 === 0;
    case 2:
      return col % 3 === 0;
    case 3:
      return (row + col) % 3 === 0;
    case 4:
      return (Math.floor(row / 2) + Math.floor(col / 3)) % 2 === 0;
    case 5:
      return ((row * col) % 2) + ((row * col) % 3) === 0;
    case 6:
      return (((row * col) % 2) + ((row * col) % 3)) % 2 === 0;
    default:
      return (((row + col) % 2) + ((row * col) % 3)) % 2 === 0;
  }
}

function penaltyScore(modules: boolean[][]): number {
  const n = modules.length;
  let score = 0;

  // N1: runs of >=5 same-colored modules
  for (let r = 0; r < n; r++) {
    let run = 1;
    for (let c = 1; c < n; c++) {
      if (modules[r][c] === modules[r][c - 1]) {
        run++;
      } else {
        if (run >= 5) score += 3 + (run - 5);
        run = 1;
      }
    }
    if (run >= 5) score += 3 + (run - 5);
  }
  for (let c = 0; c < n; c++) {
    let run = 1;
    for (let r = 1; r < n; r++) {
      if (modules[r][c] === modules[r - 1][c]) {
        run++;
      } else {
        if (run >= 5) score += 3 + (run - 5);
        run = 1;
      }
    }
    if (run >= 5) score += 3 + (run - 5);
  }

  // N2: 2x2 solid blocks
  for (let r = 0; r < n - 1; r++) {
    for (let c = 0; c < n - 1; c++) {
      const v = modules[r][c];
      if (
        modules[r][c + 1] === v &&
        modules[r + 1][c] === v &&
        modules[r + 1][c + 1] === v
      ) {
        score += 3;
      }
    }
  }

  // N4: dark ratio balance
  let dark = 0;
  for (let r = 0; r < n; r++) {
    for (let c = 0; c < n; c++) {
      if (modules[r][c]) dark++;
    }
  }
  const total = n * n;
  const k = Math.abs(dark * 20 - total * 10);
  score += Math.floor(k / total) * 10;
  return score;
}

export function encodeQrMatrix(value: string): boolean[][] | null {
  const trimmed = value.trim();
  if (!trimmed) return null;
  const utf8 = new TextEncoder().encode(trimmed);
  const version = pickVersion(utf8.length);
  if (version === 0) return null;

  const size = 17 + version * 4;
  const modules: boolean[][] = Array.from({ length: size }, () =>
    Array<boolean>(size).fill(false),
  );
  const isFunction: boolean[][] = Array.from({ length: size }, () =>
    Array<boolean>(size).fill(false),
  );

  const setFunction = (r: number, c: number, dark: boolean) => {
    if (r < 0 || r >= size || c < 0 || c >= size) return;
    modules[r][c] = dark;
    isFunction[r][c] = true;
  };

  const placeFinder = (top: number, left: number) => {
    for (let dr = -1; dr <= 7; dr++) {
      for (let dc = -1; dc <= 7; dc++) {
        const dist = Math.max(Math.abs(dr - 3), Math.abs(dc - 3));
        const dark = dr >= 0 && dr <= 6 && dc >= 0 && dc <= 6 && dist !== 2;
        setFunction(top + dr, left + dc, dark);
      }
    }
  };

  placeFinder(0, 0);
  placeFinder(0, size - 7);
  placeFinder(size - 7, 0);

  // Timing patterns
  for (let i = 8; i < size - 8; i++) {
    setFunction(6, i, i % 2 === 0);
    setFunction(i, 6, i % 2 === 0);
  }

  // Alignment patterns
  const centers = VERSION_SPECS[version].align;
  for (const r of centers) {
    for (const c of centers) {
      if (
        (r === 6 && c === 6) ||
        (r === 6 && c === size - 7) ||
        (r === size - 7 && c === 6)
      ) {
        continue;
      }
      for (let dr = -2; dr <= 2; dr++) {
        for (let dc = -2; dc <= 2; dc++) {
          const dist = Math.max(Math.abs(dr), Math.abs(dc));
          setFunction(r + dr, c + dc, dist !== 1);
        }
      }
    }
  }

  // Dark module & reserved format regions
  setFunction(4 * version + 9, 8, true);
  for (let i = 0; i <= 8; i++) {
    if (!isFunction[8][i]) setFunction(8, i, false);
    if (!isFunction[i][8]) setFunction(i, 8, false);
  }
  for (let i = 0; i < 8; i++) {
    if (!isFunction[8][size - 1 - i]) setFunction(8, size - 1 - i, false);
    if (!isFunction[size - 1 - i][8]) setFunction(size - 1 - i, 8, false);
  }

  // Version info for v >= 7
  if (version >= 7) {
    const vBits = versionInfoBits(version);
    for (let i = 0; i < 18; i++) {
      const bit = ((vBits >>> i) & 1) === 1;
      const a = size - 11 + (i % 3);
      const b = Math.floor(i / 3);
      setFunction(b, a, bit);
      setFunction(a, b, bit);
    }
  }

  // Data zig-zag placement
  const codewords = buildCodewords(utf8, version);
  let bitIndex = 0;
  let upward = true;
  for (let right = size - 1; right >= 1; right -= 2) {
    if (right === 6) right = 5;
    for (let vert = 0; vert < size; vert++) {
      const r = upward ? size - 1 - vert : vert;
      for (let j = 0; j < 2; j++) {
        const c = right - j;
        if (isFunction[r][c]) continue;
        let dark = false;
        if (bitIndex < codewords.length * 8) {
          const byte = codewords[bitIndex >>> 3];
          dark = ((byte >>> (7 - (bitIndex & 7))) & 1) === 1;
          bitIndex++;
        }
        modules[r][c] = dark;
      }
    }
    upward = !upward;
  }

  const writeFormatBits = (grid: boolean[][], mask: number) => {
    const bits = formatInfoBits(mask);
    for (let i = 0; i <= 5; i++) grid[8][i] = ((bits >>> i) & 1) === 1;
    grid[8][7] = ((bits >>> 6) & 1) === 1;
    grid[8][8] = ((bits >>> 7) & 1) === 1;
    grid[7][8] = ((bits >>> 8) & 1) === 1;
    for (let i = 9; i < 15; i++) grid[14 - i][8] = ((bits >>> i) & 1) === 1;

    for (let i = 0; i < 8; i++) {
      grid[8][size - 1 - i] = ((bits >>> i) & 1) === 1;
    }
    for (let i = 8; i < 15; i++) {
      grid[size - 15 + i][8] = ((bits >>> i) & 1) === 1;
    }
    grid[size - 8][8] = true;
  };

  let bestGrid: boolean[][] | null = null;
  let bestScore = Number.POSITIVE_INFINITY;
  for (let mask = 0; mask < 8; mask++) {
    const candidate = modules.map((row, r) =>
      row.map((cell, c) =>
        isFunction[r][c] ? cell : cell !== maskBit(mask, r, c),
      ),
    );
    writeFormatBits(candidate, mask);
    const score = penaltyScore(candidate);
    if (score < bestScore) {
      bestScore = score;
      bestGrid = candidate;
    }
  }
  return bestGrid;
}

export function QrCodeSvg({
  value,
  size = 148,
  label,
}: {
  value: string;
  size?: number;
  label: string;
}) {
  const matrix = encodeQrMatrix(value);
  if (!matrix) return null;
  const quiet = 4;
  const viewSize = matrix.length + quiet * 2;
  const segments: string[] = [];
  for (let r = 0; r < matrix.length; r++) {
    for (let c = 0; c < matrix.length; c++) {
      if (matrix[r][c]) {
        segments.push(`M${c + quiet},${r + quiet}h1v1h-1z`);
      }
    }
  }
  return (
    <svg
      aria-label={label}
      className="qr-code-svg"
      height={size}
      role="img"
      shapeRendering="crispEdges"
      viewBox={`0 0 ${viewSize} ${viewSize}`}
      width={size}
    >
      <rect fill="#ffffff" height={viewSize} rx={1.5} width={viewSize} />
      <path d={segments.join("")} fill="#171614" />
    </svg>
  );
}

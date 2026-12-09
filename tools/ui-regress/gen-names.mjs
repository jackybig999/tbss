// 用法：node gen-names.mjs > names.json
// 生成 ui.mjs 检查的“全局符号表”：cmd/server/public/js 下各脚本顶层的 function / const / let / var 名字。
import { readFileSync, readdirSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
const dir = join(dirname(fileURLToPath(import.meta.url)), '../../cmd/server/public/js');
const names = new Set();
for (const f of readdirSync(dir).filter(f => f.endsWith('.js'))) {
  for (const line of readFileSync(join(dir, f), 'utf8').split('\n')) {
    const m = line.match(/^(?:async\s+)?function\s+([A-Za-z_$][\w$]*)|^(?:const|let|var)\s+([A-Za-z_$][\w$]*)/);
    if (m) names.add(m[1] || m[2]);
  }
}
console.log(JSON.stringify([...names].sort(), null, 0));

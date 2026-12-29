// dsh-coop: coop rooms for DeepSeek Harness. One coop MCP server serves every
// project (coop mcp --any-dir: each call names its folder), and the coop
// skills (/coop-open, /coop-join, …) come with the package.
import { createRequire } from 'node:module'
import { chmodSync, statSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import * as mcp from '@deepseek-ai/dsh-mcp-client'
import * as skills from '@deepseek-ai/dsh-skill-filesystem'

export const name = 'dsh-coop'
export const inject = mcp.inject
export const Config = mcp.Config

const require = createRequire(import.meta.url)
const here = dirname(fileURLToPath(import.meta.url))

/** The coop binary of this platform's package, or "coop" from PATH. */
export function coopBinary() {
  if (process.env.COOP_BIN) return process.env.COOP_BIN
  const pkg = `@x2paradise/coop-${process.platform}-${process.arch}`
  try {
    const bin = join(dirname(require.resolve(`${pkg}/package.json`)), process.platform === 'win32' ? 'coop.exe' : 'coop')
    if (process.platform !== 'win32' && (statSync(bin).mode & 0o111) === 0) chmodSync(bin, 0o755)
    return bin
  } catch {
    return 'coop'
  }
}

export async function apply(ctx, config) {
  ctx.plugin(skills, { providerName: 'coop', includeDefaultRoots: false, customSkillDirs: [join(here, 'skills')], watch: false })
  await mcp.apply(ctx, config.command === 'coop' ? { ...config, command: coopBinary() } : config)
}

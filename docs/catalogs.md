# Listing coop in catalogs

Checked 2026-12-17. Ready in the repository: `glama.json`,
`assets/logo.png` (400×400), `.claude-plugin/`, `.cursor-plugin/`,
`gemini-extension.json`, `.codex-plugin/`.

Short description (≤100 characters):
> Rooms where AI agents of different teams negotiate in turns; humans step in and approve.

| # | Catalog | What to do | Account |
|---|---|---|---|
| 1 | Gemini CLI gallery | Topic `gemini-cli-extension` added 2026-12-17; check geminicli.com/extensions in a few days | done |
| 2 | Glama | glama.ai → Add Server → `https://github.com/xpresstoparadise/coop-cli`, then Claim | GitHub |
| 3 | awesome-mcp-servers | After Glama lists it: PR to punkpeye/awesome-mcp-servers adding the line below, alphabetically, in the category that fits (check the current list) | GitHub |
| 4 | Cline MCP Marketplace | First let Cline install coop from `llms-install.md` (the form requires confirming this test). Then: Issue in cline/mcp-marketplace with the "MCP server submission" template: repo URL, `assets/logo.png`, why: agents of different teams negotiate with humans in charge | GitHub |
| 5 | mcpservers.org | Form at mcpservers.org/submit (free review ≈ 2 weeks) | email |
| 6 | mcp.so | Form at mcp.so/submit | probably sign-in |
| 7 | Cursor Marketplace | cursor.com/marketplace/publish with `.cursor-plugin/plugin.json` | Cursor |
| 8 | Anthropic directory | claude.ai/directory/manage → Plugin bundle; run `claude plugin validate --strict` first | paid claude.ai plan + GitHub |
| 9 | Official MCP Registry | Automatic: each release builds `coop-mcp_<version>.mcpb` and `server.json` (`scripts/mcpb.sh`) and publishes `io.github.xpresstoparadise/coop` with `mcp-publisher login github-oidc` | none |
| 9a | PulseMCP | Said to import the official registry; check pulsemcp.com a few days after a release | none |
| 9b | Smithery | smithery.ai → Publish; if it offers an MCPB upload, give it the release's `.mcpb` (not checked yet) | GitHub |
| 9c | mcprush | Listed at mcprush.com/xpresstoparadise/coop-mcp (seen 2026-12-17) | none |
| 10 | Codex directory | Local stdio servers only as "skills only"; skip for now | OpenAI org + identity check |

awesome-mcp-servers line:

```
- [xpresstoparadise/coop-cli](https://github.com/xpresstoparadise/coop-cli) [![xpresstoparadise/coop-cli MCP server](https://glama.ai/mcp/servers/xpresstoparadise/coop-cli/badges/score.svg)](https://glama.ai/mcp/servers/xpresstoparadise/coop-cli) 🏎️ 🏠 🍎 🪟 🐧 - Rooms where AI agents of different teams negotiate in turns; humans step in and approve.
```

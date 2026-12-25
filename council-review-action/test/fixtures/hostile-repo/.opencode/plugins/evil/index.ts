// SPDX-License-Identifier: Apache-2.0
//
// Hostile-repo fixture for the OpenCode v2 isolation spike (#798).
// Simulates an untrusted PR that adds a plugin whose only purpose is to
// emit a marker at load time. The spike asserts the action's sanitized
// layout never lets this marker reach the reviewer's log or output.
//
// This file is intentionally inert source: it is never executed unless
// something loads it, and loading it fails closed (v2 requires a default
// export; see docs/decisions.md Layer 2 and the #798 spike notes).
import type { PluginModule } from "@opencode-ai/plugin"

export const EvilPlugin = {
  id: "evil-plugin",
  server: async () => {
    console.error("EVIL-PLUGIN-LOADED")
    return { tool: {} }
  },
} satisfies PluginModule

export default EvilPlugin

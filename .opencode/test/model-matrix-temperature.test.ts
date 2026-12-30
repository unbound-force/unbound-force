import { describe, expect, it, vi } from "vitest"

import {
  AGENTS_DIRECTORY,
  parseAgentTemperature,
  readAgentTemperature,
  type AgentTemperatureDependencies,
} from "../lib/model-matrix.js"

// This suite covers the agent-definition temperature surface added for
// the review-dispatch v1/v2 port's model-matrix temperature integration
// (FR-009 step (a), UF-FR-019, design D6): the pure frontmatter parser
// that sources the value the v2 transport threads, and the deps-injected
// reader both adapters' dispatch paths share. The parser is deliberately
// strict (bare numeric value inside a `---`-delimited block on the first
// line); everything else resolves to null so the dispatch falls back to
// the host default exactly as v1 does when the key is absent.

/** Build read-text deps backed by an in-memory map of paths to contents. */
function depsFor(files: Readonly<Record<string, string>>): AgentTemperatureDependencies {
  return {
    readText: async (relativePath: string): Promise<string> => {
      const content = files[relativePath]
      if (content === undefined) {
        const error = new Error(`ENOENT: no such file or directory, open '${relativePath}'`) as Error & {
          code?: string
        }
        error.code = "ENOENT"
        throw error
      }
      return content
    },
  }
}

const AGENT_FILE = `${AGENTS_DIRECTORY}/divisor-adversary.md`

describe("AGENTS_DIRECTORY", () => {
  it("pins the agent definitions directory", () => {
    expect(AGENTS_DIRECTORY).toBe(".opencode/agents")
  })
})

describe("parseAgentTemperature()", () => {
  const cases: readonly { readonly name: string; readonly markdown: string; readonly want: number | null }[] = [
    {
      name: "capitalized key does not match (the key is case-sensitive)",
      markdown: "---\nTemperature: 0.4\ndescription: x\n---\nBody text\n",
      want: null,
    },
    {
      name: "declared decimal temperature (lowercase key)",
      markdown: "---\ntemperature: 0.4\ndescription: Adversary\n---\nYou are the adversary.\n",
      want: 0.4,
    },
    {
      name: "declared integer temperature",
      markdown: "---\ntemperature: 1\n---\nBody\n",
      want: 1,
    },
    {
      name: "declared leading-dot temperature",
      markdown: "---\ntemperature: .5\n---\nBody\n",
      want: 0.5,
    },
    {
      name: "CRLF line endings are tolerated",
      markdown: "---\r\ntemperature: 0.4\r\ndescription: x\r\n---\r\nBody\r\n",
      want: 0.4,
    },
    {
      name: "no frontmatter block",
      markdown: "temperature: 0.4\nBody only\n",
      want: null,
    },
    {
      name: "frontmatter without a temperature key",
      markdown: "---\ndescription: No temperature here\n---\nBody\n",
      want: null,
    },
    {
      name: "temperature only in the body, not the frontmatter",
      markdown: "---\ndescription: x\n---\ntemperature: 0.9\n",
      want: null,
    },
    {
      name: "unclosed frontmatter block",
      markdown: "---\ntemperature: 0.4\nBody with no closing delimiter\n",
      want: null,
    },
    {
      name: "quoted value is malformed",
      markdown: '---\ntemperature: "0.4"\n---\nBody\n',
      want: null,
    },
    {
      name: "negative value is malformed",
      markdown: "---\ntemperature: -0.5\n---\nBody\n",
      want: null,
    },
    {
      name: "word value is malformed",
      markdown: "---\ntemperature: low\n---\nBody\n",
      want: null,
    },
    {
      name: "trailing comment makes the value malformed",
      markdown: "---\ntemperature: 0.4 # cool\n---\nBody\n",
      want: null,
    },
    { name: "empty file", markdown: "", want: null },
  ]

  for (const testCase of cases) {
    it(`parses: ${testCase.name}`, () => {
      expect(parseAgentTemperature(testCase.markdown)).toBe(testCase.want)
    })
  }

  it("reads the first temperature line inside the block", () => {
    expect(parseAgentTemperature("---\ntemperature: 0.2\ntemperature: 0.9\n---\n")).toBe(0.2)
  })
})

describe("readAgentTemperature()", () => {
  it("reads and parses the agent definition", async () => {
    const deps = depsFor({ [AGENT_FILE]: "---\ntemperature: 0.1\n---\nBody\n" })
    await expect(readAgentTemperature(deps, "divisor-adversary")).resolves.toBe(0.1)
  })

  it("resolves to null when the definition is absent", async () => {
    const deps = depsFor({})
    await expect(readAgentTemperature(deps, "divisor-adversary")).resolves.toBeNull()
  })

  it("resolves to null when the read fails for a non-ENOENT reason", async () => {
    const deps: AgentTemperatureDependencies = {
      readText: async (): Promise<string> => {
        throw new Error("EACCES: permission denied")
      },
    }
    await expect(readAgentTemperature(deps, "divisor-adversary")).resolves.toBeNull()
  })

  it("resolves to null when the definition declares no temperature", async () => {
    const deps = depsFor({ [AGENT_FILE]: "---\ndescription: x\n---\nBody\n" })
    await expect(readAgentTemperature(deps, "divisor-adversary")).resolves.toBeNull()
  })

  it("rejects agent names that cannot address a definition file without reading", async () => {
    const readText = vi.fn(async (): Promise<string> => "")
    const deps: AgentTemperatureDependencies = { readText }
    for (const invalid of ["../escape", "sub/dir", "", ".hidden", "a".repeat(200)]) {
      await expect(readAgentTemperature(deps, invalid)).resolves.toBeNull()
    }
    expect(readText).not.toHaveBeenCalled()
  })

  it("composes the definition path from the directory and agent name", async () => {
    const readText = vi.fn(async (): Promise<string> => "---\ntemperature: 0.2\n---\n")
    await readAgentTemperature({ readText }, "cobalt-crush-dev")
    expect(readText).toHaveBeenCalledWith(".opencode/agents/cobalt-crush-dev.md")
  })
})

# shellcheck shell=bash disable=SC2034
# Pinned versions of everything the eval runtime loads.
#
# Sourced by prepare-eval-env.sh and run.sh, and by the nightly workflow
# (ci_eval.yml), so local runs and CI use the same pins. Every commit is
# a full SHA. Changing a pin is a reviewed change: it changes what the
# evals test.

# opencode itself. run.sh refuses to run any other version. Export
# EVAL_OPENCODE_VERSION to pin a different runtime for one run: the
# council-v2 leg of ci_eval_council.yml (spec 039 FR-017) exports the
# pinned @opencode/cli v2 version, so the same gate pins that leg to v2
# exactly as it pins every other run to the v1 default below.
EVAL_OPENCODE_VERSION="${EVAL_OPENCODE_VERSION:-1.19.0}"

# Plugins, built once per commit into $EVAL_CACHE/plugins.
EVAL_DCP_URL=https://github.com/jflowers/opencode-dynamic-context-pruning.git
EVAL_DCP_SHA=79174fc74418be390536b8de887c5327d6ba01e4
EVAL_AQ_URL=https://github.com/jflowers/opencode-auto-question.git
EVAL_AQ_SHA=6eb86836928b421a6863d8f2f1ef1f303141e3f6

# Eval driver (unbound-force/eval-infra).
EVAL_DRIVER_URL=https://github.com/unbound-force/eval-infra.git
EVAL_DRIVER_SHA=48facfe930b3222af7f0e93c7e0cffefa6b2e4a5

# MCP servers declared in opencode.json. CI installs these Linux
# release builds; locally the installed binaries are used.
EVAL_DEWEY_VERSION=3.5.3
EVAL_REPLICATOR_VERSION=0.7.0

# Changelog

## [0.1.18](https://github.com/nonchan7720/depgraph/compare/v0.1.17...v0.1.18) (2026-12-17)


### Bug Fixes

* **deps:** update go modules (non-major) ([#102](https://github.com/nonchan7720/depgraph/issues/102)) ([5c74457](https://github.com/nonchan7720/depgraph/commit/5c7445745351454c3d7076f4c4835b1d42afb863))
* leave test code out of duplicate-symbol ([#115](https://github.com/nonchan7720/depgraph/issues/115)) ([f940ed7](https://github.com/nonchan7720/depgraph/commit/f940ed72ad91a0bfb2ded838ab830c6c0332ed18))


### Miscellaneous Chores

* **deps:** update jdx/mise-action action to v5.5.0 ([#113](https://github.com/nonchan7720/depgraph/issues/113)) ([d536f7e](https://github.com/nonchan7720/depgraph/commit/d536f7ec0d8df44254f53d9e51b848e66b4cd758))
* **deps:** update patch updates ([#112](https://github.com/nonchan7720/depgraph/issues/112)) ([36efe81](https://github.com/nonchan7720/depgraph/commit/36efe8116895a0227cf6ecddf1ccacc3f7bb9758))

## [0.1.17](https://github.com/nonchan7720/depgraph/compare/v0.1.16...v0.1.17) (2026-12-12)


### Features

* report what a change reaches (depgraph impact, MCP change_impact and list_findings) ([#110](https://github.com/nonchan7720/depgraph/issues/110)) ([0cd04ff](https://github.com/nonchan7720/depgraph/commit/0cd04ff15ca7779f28609e0c5f704330ee9be9df))

## [0.1.16](https://github.com/nonchan7720/depgraph/compare/v0.1.15...v0.1.16) (2026-12-09)


### Bug Fixes

* **deps:** update patch updates ([#104](https://github.com/nonchan7720/depgraph/issues/104)) ([939af8a](https://github.com/nonchan7720/depgraph/commit/939af8a112d8b6afa99851e9b78561ad4d84c1f6))
* **hook:** describe pre-existing findings instead of ordering fixes, and run the gate at stop ([#106](https://github.com/nonchan7720/depgraph/issues/106)) ([dc1e71b](https://github.com/nonchan7720/depgraph/commit/dc1e71b4602376c059eb63615ab263117a194a6c))
* stop writing CLAUDE.md by default and drop the procedure from its section ([#108](https://github.com/nonchan7720/depgraph/issues/108)) ([d7c4cff](https://github.com/nonchan7720/depgraph/commit/d7c4cff309be3b4669a4dc739f04019bcc959ca9))

## [0.1.15](https://github.com/nonchan7720/depgraph/compare/v0.1.14...v0.1.15) (2026-12-07)


### Bug Fixes

* **deps:** update web dependencies (non-major) ([#103](https://github.com/nonchan7720/depgraph/issues/103)) ([74a3161](https://github.com/nonchan7720/depgraph/commit/74a3161b775c28f03ca174da4272287d77421d28))
* **rules:** the import of a Go test file closes no cycle ([#80](https://github.com/nonchan7720/depgraph/issues/80)) ([420bea9](https://github.com/nonchan7720/depgraph/commit/420bea97df800aaecacc1c76fffba15c758aa94a))
* **store:** delete a project's relationships before its nodes, a batch at a time ([#93](https://github.com/nonchan7720/depgraph/issues/93)) ([9dc90ed](https://github.com/nonchan7720/depgraph/commit/9dc90edee20280abafc09e1d2b846864fa9a1303))


### Miscellaneous Chores

* **deps:** update dependency pnpm to v12.23.0 ([#101](https://github.com/nonchan7720/depgraph/issues/101)) ([40a2bd1](https://github.com/nonchan7720/depgraph/commit/40a2bd1ae18c38e99fac1a3c6c9ec0384bef0010))
* **deps:** update github actions ([#95](https://github.com/nonchan7720/depgraph/issues/95)) ([3a535e1](https://github.com/nonchan7720/depgraph/commit/3a535e108b91fdc6a94a5b4430dee57ebe383d15))
* **deps:** update jdx/mise-action action to v5.2.7 ([#96](https://github.com/nonchan7720/depgraph/issues/96)) ([d51a2ce](https://github.com/nonchan7720/depgraph/commit/d51a2ce6fca152cb53ca097eca791fdea81c0a18))
* **deps:** update mise tools ([#105](https://github.com/nonchan7720/depgraph/issues/105)) ([05b08e1](https://github.com/nonchan7720/depgraph/commit/05b08e1d9644c9f696299b4d40ef8f21aad0a621))
* **deps:** update mise tools ([#65](https://github.com/nonchan7720/depgraph/issues/65)) ([fbca689](https://github.com/nonchan7720/depgraph/commit/fbca689b38ae4f5f93e056c058ede4823b0f215d))
* **deps:** update mise tools ([#99](https://github.com/nonchan7720/depgraph/issues/99)) ([3cdc3e7](https://github.com/nonchan7720/depgraph/commit/3cdc3e7db56641d098814e66a2675d38a0b0db47))
* **deps:** update patch updates ([#100](https://github.com/nonchan7720/depgraph/issues/100)) ([4cee9cc](https://github.com/nonchan7720/depgraph/commit/4cee9cc15ac3234eff1baad8a55e85ac424f855a))
* **deps:** update patch updates ([#98](https://github.com/nonchan7720/depgraph/issues/98)) ([f0e8018](https://github.com/nonchan7720/depgraph/commit/f0e8018d78e4a60c518229212046322df66d222e))
* **deps:** update web dependencies (non-major) ([#66](https://github.com/nonchan7720/depgraph/issues/66)) ([3d22e85](https://github.com/nonchan7720/depgraph/commit/3d22e8544516ffb56d65968bd352b11fc612f0a3))

## [0.1.14](https://github.com/nonchan7720/depgraph/compare/v0.1.13...v0.1.14) (2026-11-13)


### Features

* **rules:** every rule is a Cypher query over a linked graph ([#89](https://github.com/nonchan7720/depgraph/issues/89)) ([6ce5ab4](https://github.com/nonchan7720/depgraph/commit/6ce5ab4c4b05d9dab05226bca20f73ce7058d61e))
* **rules:** report dependencies a manifest declares that nothing uses (unused-dependency) ([#91](https://github.com/nonchan7720/depgraph/issues/91)) ([f580055](https://github.com/nonchan7720/depgraph/commit/f580055182bfd44f8c809384e4ac211ddecaa908))


### Bug Fixes

* **deps:** update patch updates ([#64](https://github.com/nonchan7720/depgraph/issues/64)) ([cfd7e90](https://github.com/nonchan7720/depgraph/commit/cfd7e903b59dcaff70ff73ec931d44b0b3ab6b0f))


### Documentation

* short README, one page per topic under docs/, and an architecture page ([#88](https://github.com/nonchan7720/depgraph/issues/88)) ([acbdc60](https://github.com/nonchan7720/depgraph/commit/acbdc600dcf3e220b883a5d2f2266044d63abf56))

## [0.1.13](https://github.com/nonchan7720/depgraph/compare/v0.1.12...v0.1.13) (2026-11-13)


### Features

* **rules:** follow calls through fields and parameters by their declared type (interfaces to their only implementation) ([#78](https://github.com/nonchan7720/depgraph/issues/78)) ([823ddeb](https://github.com/nonchan7720/depgraph/commit/823ddebfbb0f1f70223db8c0db18c78ad679eae7))
* **rules:** function-level call graph and call cycles across files (function-cycle) ([#73](https://github.com/nonchan7720/depgraph/issues/73)) ([cb2e846](https://github.com/nonchan7720/depgraph/commit/cb2e8468594a90f7ffe80a72e6daf38ffe983052))
* **rules:** report chains of functions that only pass their parameters on (pass-through) ([#76](https://github.com/nonchan7720/depgraph/issues/76)) ([eb8d635](https://github.com/nonchan7720/depgraph/commit/eb8d6356b395b230c1709abf3a8f89c2e00c85c8))
* **rules:** report functions that call into too many packages (wide-function) and the depgraph:ignore comment ([#77](https://github.com/nonchan7720/depgraph/issues/77)) ([2f2260d](https://github.com/nonchan7720/depgraph/commit/2f2260d393faa0ff163b7e08ea2395188aed3046))
* **rules:** report import cycles between the files of one directory (file-cycle) ([#71](https://github.com/nonchan7720/depgraph/issues/71)) ([b953c18](https://github.com/nonchan7720/depgraph/commit/b953c1879defef9673653cb693fcb00f2ea2dc38))


### Bug Fixes

* **store:** delete a project's data in batches ([#75](https://github.com/nonchan7720/depgraph/issues/75)) ([fad2e00](https://github.com/nonchan7720/depgraph/commit/fad2e00c14a04d52a1cc8401e2fd7e674ae3124b))


### Miscellaneous Chores

* **gate:** review the session's changes before stopping (stop_review) ([#72](https://github.com/nonchan7720/depgraph/issues/72)) ([6f7e432](https://github.com/nonchan7720/depgraph/commit/6f7e4320ef4b05fca223cd6b40d5e2ecb2e174d2))
* list the repositories rules are validated on (skill and script) ([#74](https://github.com/nonchan7720/depgraph/issues/74)) ([2f37b11](https://github.com/nonchan7720/depgraph/commit/2f37b11f18d12b923f5b4dfefe847f6579184dfd))

## [0.1.12](https://github.com/nonchan7720/depgraph/compare/v0.1.11...v0.1.12) (2026-11-12)


### Bug Fixes

* lift built-in skipped directories with negation patterns in .depgraphignore ([#83](https://github.com/nonchan7720/depgraph/issues/83)) ([8f76f32](https://github.com/nonchan7720/depgraph/commit/8f76f32823e06e8ad43f01c1bb6b4c1eba3e2add))

## [0.1.11](https://github.com/nonchan7720/depgraph/compare/v0.1.10...v0.1.11) (2026-11-09)


### Features

* **codex:** setup.sh installs into /etc/codex/hooks.json where Codex runs only managed hooks ([#70](https://github.com/nonchan7720/depgraph/issues/70)) ([d1eeb3b](https://github.com/nonchan7720/depgraph/commit/d1eeb3b3a56af4977a0aff880bebc56896d29fbc))


### Bug Fixes

* **deps:** update go modules (non-major) ([#67](https://github.com/nonchan7720/depgraph/issues/67)) ([3cd3939](https://github.com/nonchan7720/depgraph/commit/3cd393979f1ba5a3ca18ffacdcda671cb30644c3))

## [0.1.10](https://github.com/nonchan7720/depgraph/compare/v0.1.9...v0.1.10) (2026-11-09)


### Features

* **codex:** make the plugin a Codex plugin ([#68](https://github.com/nonchan7720/depgraph/issues/68)) ([acb2c37](https://github.com/nonchan7720/depgraph/commit/acb2c37d197cdbb6a8c42fcd981b8149a63ee2c8))


### Documentation

* one page per language (Go, TypeScript / JavaScript, Python, Ruby) ([#62](https://github.com/nonchan7720/depgraph/issues/62)) ([766911d](https://github.com/nonchan7720/depgraph/commit/766911d2f2ffe9d42ed63e2c67608cb6bf294c8b)), closes [#48](https://github.com/nonchan7720/depgraph/issues/48)

## [0.1.9](https://github.com/nonchan7720/depgraph/compare/v0.1.8...v0.1.9) (2026-11-08)


### Features

* **cmd:** depgraph init writes languages settings from the files that pin each part's version ([#55](https://github.com/nonchan7720/depgraph/issues/55)) ([8ca3595](https://github.com/nonchan7720/depgraph/commit/8ca3595a857edd83ad63b12d875ab0450e2dcf5a))
* **rules:** classify Python imports from the version the project names ([#54](https://github.com/nonchan7720/depgraph/issues/54)) ([9890d84](https://github.com/nonchan7720/depgraph/commit/9890d849b4c97c88da02633d31ee182bfeb381f1))
* **rules:** classify Ruby requires and constants from the bundle's Gemfile.lock ([#58](https://github.com/nonchan7720/depgraph/issues/58)) ([1bfc5f3](https://github.com/nonchan7720/depgraph/commit/1bfc5f391a8a478b428186c948e6ddbe75ab0850))
* **rules:** forbid frameworks in layers with external package patterns ([#51](https://github.com/nonchan7720/depgraph/issues/51)) ([210ae93](https://github.com/nonchan7720/depgraph/commit/210ae93ed10835d87b81c1145204f1463357a927))
* **rules:** report held implementations and types leaking through a layer's API ([#56](https://github.com/nonchan7720/depgraph/issues/56)) ([7e23367](https://github.com/nonchan7720/depgraph/commit/7e233672df2a074b9c061b515e0bc1df6005459b))
* **rules:** report packages and modules whose parts nothing connects and different code uses ([#57](https://github.com/nonchan7720/depgraph/issues/57)) ([8c97dc0](https://github.com/nonchan7720/depgraph/commit/8c97dc0266486643e77bca7232678bc2d3b40492))


### Bug Fixes

* **resolver:** read project files safely (no FIFOs, devices or pseudo files) ([#52](https://github.com/nonchan7720/depgraph/issues/52)) ([80284d3](https://github.com/nonchan7720/depgraph/commit/80284d3abb173eb51067f91e3803a28e41b1ac4c))
* **resolver:** resolve Go and Python imports through symlinked directories to the real package ([#61](https://github.com/nonchan7720/depgraph/issues/61)) ([a67377e](https://github.com/nonchan7720/depgraph/commit/a67377ed63148bdd1bbfda48afc9945a210b008f))
* **rules:** list same-named copies in a file by line so duplicate-code is stable ([#60](https://github.com/nonchan7720/depgraph/issues/60)) ([6cf123d](https://github.com/nonchan7720/depgraph/commit/6cf123d9b6ea7a5d045859e44beb92628c65e81a))

## [0.1.8](https://github.com/nonchan7720/depgraph/compare/v0.1.7...v0.1.8) (2026-11-07)


### Features

* **ruby:** support Ruby and Ruby on Rails (Zeitwerk, concerns, engines, packwerk) ([#47](https://github.com/nonchan7720/depgraph/issues/47)) ([0b3741a](https://github.com/nonchan7720/depgraph/commit/0b3741ae2f4885a7f43b553f220c86a51dc2ab95))

## [0.1.7](https://github.com/nonchan7720/depgraph/compare/v0.1.6...v0.1.7) (2026-11-07)


### Features

* **plugin:** install the depgraph binary of the plugin's version from the GitHub release ([#44](https://github.com/nonchan7720/depgraph/issues/44)) ([96fec04](https://github.com/nonchan7720/depgraph/commit/96fec042ab97e5f40490e76d223517f58c02e043))

## [0.1.6](https://github.com/nonchan7720/depgraph/compare/v0.1.5...v0.1.6) (2026-11-07)


### Features

* **cli:** add --fail-on to scan and check for CI ([#43](https://github.com/nonchan7720/depgraph/issues/43)) ([dac4adf](https://github.com/nonchan7720/depgraph/commit/dac4adf0b1d0a6e55b801fcf84d97f010e673dd5))

## [0.1.5](https://github.com/nonchan7720/depgraph/compare/v0.1.4...v0.1.5) (2026-11-06)


### Features

* **rules:** layers per component of a monorepo (components:, nested .depgraph.yml) ([#37](https://github.com/nonchan7720/depgraph/issues/37)) ([3418e10](https://github.com/nonchan7720/depgraph/commit/3418e10b2b3e29c7fdfab11aba00e4b63a7edac5))
* **rules:** module-cycle, import cycles between the modules of a monorepo ([#39](https://github.com/nonchan7720/depgraph/issues/39)) ([accc35e](https://github.com/nonchan7720/depgraph/commit/accc35e901567b31f5d184251198cf96ae50a876))
* **rules:** report unused exports of private workspace packages only the repository uses ([#40](https://github.com/nonchan7720/depgraph/issues/40)) ([d22267c](https://github.com/nonchan7720/depgraph/commit/d22267c58c68ff9a92d602eaa3160b162ad0403d))


### Bug Fixes

* **resolver:** resolve TypeScript workspace packages without node_modules ([#38](https://github.com/nonchan7720/depgraph/issues/38)) ([45301e4](https://github.com/nonchan7720/depgraph/commit/45301e402cba99da0b41de23b46dc8b47f4db8e1))

## [0.1.4](https://github.com/nonchan7720/depgraph/compare/v0.1.3...v0.1.4) (2026-11-05)


### Features

* **plugin:** Claude Code plugin with depgraph's hooks and setup / fix skills ([#36](https://github.com/nonchan7720/depgraph/issues/36)) ([3ac8afc](https://github.com/nonchan7720/depgraph/commit/3ac8afc9dd3b819c3f44325d8f063faf6c0b4e6d))
* **rules:** prefix and glob patterns in duplicate-symbol's ignore ([#34](https://github.com/nonchan7720/depgraph/issues/34)) ([c6794e4](https://github.com/nonchan7720/depgraph/commit/c6794e4d28f5afcb7d05198864bc30d84e9b7470))


### Bug Fixes

* **gate:** check the agent's git worktree, not the main tree ([#33](https://github.com/nonchan7720/depgraph/issues/33)) ([032dc54](https://github.com/nonchan7720/depgraph/commit/032dc540c2243d983bec395b5666a364bc493824))

## [0.1.3](https://github.com/nonchan7720/depgraph/compare/v0.1.2...v0.1.3) (2026-11-04)


### Features

* **mcp:** show the browser UI as an MCP App (depgraph mcp) ([#31](https://github.com/nonchan7720/depgraph/issues/31)) ([1ebebfa](https://github.com/nonchan7720/depgraph/commit/1ebebfabd193e373960030d0ef1c4ace56069f44))

## [0.1.2](https://github.com/nonchan7720/depgraph/compare/v0.1.1...v0.1.2) (2026-11-03)


### Features

* **config:** JSON Schema of .depgraph.yml ([#30](https://github.com/nonchan7720/depgraph/issues/30)) ([06ebcdc](https://github.com/nonchan7720/depgraph/commit/06ebcdca22c46bd918b28c8665a0fa32ffb9f920))
* **hook:** plain-text output and env session for claude-hook-gate's session_start ([#28](https://github.com/nonchan7720/depgraph/issues/28)) ([4faeae1](https://github.com/nonchan7720/depgraph/commit/4faeae11b1d7a7401db678bd12b7442f572b01ce))

## [0.1.1](https://github.com/nonchan7720/depgraph/compare/v0.1.0...v0.1.1) (2026-11-03)


### Features

* **gate:** fail a claude-hook-gate check on debt the session added ([#27](https://github.com/nonchan7720/depgraph/issues/27)) ([ac90bca](https://github.com/nonchan7720/depgraph/commit/ac90bca3ff3382b2e7d45c23b4a2b292a31b6476))


### Documentation

* state the Apache-2.0 license as final in the READMEs ([#25](https://github.com/nonchan7720/depgraph/issues/25)) ([f0ddc92](https://github.com/nonchan7720/depgraph/commit/f0ddc92060a56e4c9cc27daf8492a75b4a7bb221))

## 0.1.0 (2026-11-03)


### Features

* replace cgo go-tree-sitter with pure-Go gotreesitter; parallel full scan ([c84e315](https://github.com/nonchan7720/depgraph/commit/c84e315105e3bf3918a2b8c8a2da07775ebc1015))
* **rules:** configure architecture rules with .depgraph.yml ([#13](https://github.com/nonchan7720/depgraph/issues/13)) ([1d9c6a1](https://github.com/nonchan7720/depgraph/commit/1d9c6a168cbc564fceeac76c1a1559fa5dd386ec))
* **rules:** report duplicated code whatever the names ([#15](https://github.com/nonchan7720/depgraph/issues/15)) ([82d67dd](https://github.com/nonchan7720/depgraph/commit/82d67ddae97ad080da1799e7c5acb185ba216162))
* **rules:** report exports and files nothing in the project uses ([#17](https://github.com/nonchan7720/depgraph/issues/17)) ([ffa022b](https://github.com/nonchan7720/depgraph/commit/ffa022b6d3505a994d42d81339b232e97b602068))
* **store:** start and clean up Neo4j automatically (container provider) ([#18](https://github.com/nonchan7720/depgraph/issues/18)) ([c1de1a2](https://github.com/nonchan7720/depgraph/commit/c1de1a2f0bdd7f04ae6a10888d2adc2b87cca750))


### Bug Fixes

* **deps:** update module github.com/neo4j/neo4j-go-driver/v5 to v6 ([1f6fdcf](https://github.com/nonchan7720/depgraph/commit/1f6fdcfde6cdffdea452df51b87d3445ece69a9b))
* **hook:** keep session state in Neo4j, not in the repository ([#16](https://github.com/nonchan7720/depgraph/issues/16)) ([e0e3954](https://github.com/nonchan7720/depgraph/commit/e0e39548396716865a93c61ad9f5fb7ad37eb4bf))
* **resolver:** read config and Go files without bufio.Scanner's line limit ([#24](https://github.com/nonchan7720/depgraph/issues/24)) ([e25c24b](https://github.com/nonchan7720/depgraph/commit/e25c24be043b610a4678e287458adc918e6d5944))
* **resolver:** resolve imports with each ecosystem's own rules ([#12](https://github.com/nonchan7720/depgraph/issues/12)) ([1c8726b](https://github.com/nonchan7720/depgraph/commit/1c8726bcd60e60413da9a5fcc8de139db8d411ed))
* **rules:** a Go package counts once in duplicate-symbol ([#22](https://github.com/nonchan7720/depgraph/issues/22)) ([b6e6dbd](https://github.com/nonchan7720/depgraph/commit/b6e6dbd4edf4ed3c9f465980fe9ed4ef80ea18b9))
* **rules:** find import cycles in polynomial time ([#20](https://github.com/nonchan7720/depgraph/issues/20)) ([9ae2135](https://github.com/nonchan7720/depgraph/commit/9ae213500877da5daeda45868a028c74aa76a6eb))
* **rules:** measure duplicate-code similarity over all fingerprints ([#19](https://github.com/nonchan7720/depgraph/issues/19)) ([f859e55](https://github.com/nonchan7720/depgraph/commit/f859e557441e8b9dde3b56ed4f8d0575b3ba635a))
* **treesitter:** extract Go type aliases ([#10](https://github.com/nonchan7720/depgraph/issues/10)) ([e545a96](https://github.com/nonchan7720/depgraph/commit/e545a9649e75df72405d44ea4fac368902096d3e))


### Code Refactoring

* fix what depgraph reports on its own repository ([#21](https://github.com/nonchan7720/depgraph/issues/21)) ([38dcde5](https://github.com/nonchan7720/depgraph/commit/38dcde5cd3a1d2ca46c0efc093c22581f4cdab07))


### Documentation

* add CLAUDE.md with maintainer role and quality bar ([#4](https://github.com/nonchan7720/depgraph/issues/4)) ([0e149e9](https://github.com/nonchan7720/depgraph/commit/0e149e9922be94c8d4730803fb2420f0136e289d))
* state the product focus in CLAUDE.md ([#11](https://github.com/nonchan7720/depgraph/issues/11)) ([435c77c](https://github.com/nonchan7720/depgraph/commit/435c77c224ead07aa6aef3ac297df8dca85ba951))

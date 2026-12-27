---
name: migrate-toplevel-block
description: Port an Anubis top-level configuration block from the YAML parser in lib/config to the HCL and JSON parser in lib/config/v2. Use for parser implementation changes, not converting individual configuration files.
---

# Migrate a top-level block

## Confirm presence before editing

On every invocation, ask the user "Should the top-level `<block>` block be optional or required in v2?" Substitute the actual block name. If the request already specifies a choice, include it in the question for confirmation. For multiple blocks, confirm each choice in one message.

Wait for an explicit answer before editing. Read-only inspection can continue while waiting. Never infer the answer from YAML defaults, pointer types, or required attributes inside the block.

## Trace the YAML behavior

Read `AGENTS.md`, `docs/docs/developer/CONTRIBUTING.md`, and both versions of `config.go`. Follow the top-level field in `lib/config` through loading, validation, default getters, tests, and fixtures. Distinguish similarly named rule settings. For example, top-level `geoip` configures databases while rule-level `geoip` matches countries.

Identify how omission, empty blocks, explicit zero values, nested blocks, and cross-field constraints behave. Preserve those semantics subject to the confirmed v2 presence requirement.

## Implement in lib/config/v2

- Use `geoip_databases.go` as the optional block example and `statuscodes.go` as a required block example. Keep types, defaults, schemas, decoding, and validation together in the block's file with a matching `_test.go`.
- Define independent v2 types and constants. Leave the YAML parser unchanged. Avoid imports or aliases of `lib/config`. Use `json` and invopop `jsonschema` tags without YAML tags. Describe fields, valid values, defaults, examples, and bounds where applicable.
- In `config.go`, add the field to `Toplevel`, register the block in `toplevelSchema`, and dispatch it from `decodeToplevel`. Register singletons in `singletonBlocks`. Check nested duplicates within their parent.
- For an optional block, use a pointer with `omitempty`, leave it nil when absent, and omit it from `requiredBlocks`. For a required block, add it to `requiredBlocks` and mark the JSON schema field required without `omitempty`. Keep required arguments inside the block independent of this choice.
- Use `Body.Content` and `gohcl.DecodeExpression` with the supplied evaluation context. Append native diagnostics. Validate successfully decoded fields even when siblings fail. Skip secondary value errors for missing or undecodable arguments.
- Return separate HCL diagnostics with actionable details. Point field errors at the attribute range and block errors at the block definition. Retain duplicate definition locations. Avoid collapsing multiple errors into one message.

## Verify

Exercise HCL and JSON through the loader. Test omission according to the confirmed choice, defaults, overrides, duplicates, and invalid inputs from the YAML tests. Combine expression and semantic failures and check diagnostic counts, filenames, and source locations. Check the generated `Toplevel.Schema()` for required fields and metadata.

Update affected fixtures when a new required block changes otherwise valid configurations. Preserve each negative test's intended failure.

Run `npm run assets` before Go tests. Format changed Go files with `go tool goimports -w`, then run `go test -count=1 ./lib/config/...` and `go vet ./lib/config/...`. Report the confirmed choice, any semantic differences, and the checks that ran.

# Files Structure
```
.
└── src
    └── cli
        ├── config.go
        ├── core.go
        ├── management_test.go
        ├── management.go
        ├── render.go
        └── version_check.go
```

## `src/cli/config.go` (Go, 413L, 32 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`cli`|mod|priv|1-19|||
|`parameter`|struct|priv|16-19|||
|`section`|struct|priv|21-24|||
|`checkSection`|const|priv|26|||
|`disableCheck`|const|priv|27|||
|`schema`|const|priv|30||DES-010, REQ-042|
|`compact`|fn|priv|42-49|Encode one JSON value without HTML escaping.|REQ-016|
|`buf`|const|priv|43|||
|`jsonType`|fn|priv|53-68|Name the JSON type in a validation error.|REQ-023|
|`sectionNames`|fn|priv|72-78|List valid configuration sections in schema order.|DES-010|
|`names`|const|priv|73|||
|`names`|method|priv|82-88|List valid parameter names for a section.|DES-010|
|`names`|const|priv|83|||
|`unknown`|fn|priv|92-104|List unexpected JSON keys in lexical order.|REQ-053|
|`extra`|const|priv|93|||
|`validate`|fn|priv|108-134|Reject unknown members and invalid selection values.|REQ-053|
|`prune`|fn|priv|138-151|Remove default-valued parameters and empty sections.|REQ-049, REQ-050, REQ-051, DES-101|
|`effective`|method|priv|155-166|Resolve stored overrides against schema defaults.|REQ-016, REQ-053|
|`resolve`|fn|priv|170-196|Resolve a colon-separated section or parameter path.|REQ-022, DES-058|
|`validSurrogates`|fn|priv|202-222|Check paired UTF-16 escapes in syntactically valid JSON.|REQ-023|
|`load`|fn|priv|226-242|Decode a UTF-8 configuration document with an object root.|REQ-023|
|`payload`|const|priv|230|||
|`checkDisabled`|fn|priv|246-257|Read the check switch without initializing storage.|REQ-043, REQ-044|
|`persist`|fn|priv|261-291|Sync a temporary file before replacing the configuration.|DES-014, REQ-017, REQ-018|
|`bootstrap`|fn|priv|295-303|Create absent configuration storage as an empty object.|REQ-052|
|`usage`|fn|priv|307-321|Generate command examples from the configuration schema.|REQ-023|
|`update`|fn|priv|325-351|Apply a set or reset operation and validate the sparse result.|DES-101|
|`replacement`|const|priv|334|||
|`configure`|fn|priv|355-413|Validate command arity and execute one configuration handler.|REQ-016, REQ-017, REQ-018, REQ-019, REQ-020, REQ-021, REQ-023|
|`s`|const|priv|385|||
|`p`|const|priv|386|||
|`fields`|const|priv|401|||

## `src/cli/core.go` (Go, 105L, 6 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`cli`|mod|priv|2-36|||
|`cli.Version`|const|pub|21|Identify the installed release.|DES-072, REQ-002, REQ-012|
|`application`|struct|priv|30-36|||
|`Run`|fn|pub|46-59|Process a single CLI invocation.|PRJ-003, PRJ-004, PRJ-005, PRJ-006, DES-003, DES-004, CTN-006, REQ-048|
|`dispatch`|method|priv|63-98|Apply version gating and command precedence.|REQ-001, REQ-002, REQ-007, REQ-034, REQ-038, REQ-043, REQ-045|
|`fail`|method|priv|102-105|Write a diagnostic and return failure.|REQ-023|

## `src/cli/management.go` (Go, 133L, 9 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`cli`|mod|priv|1-46|||
|`cli.help`|const|priv|15||REQ-001, REQ-039|
|`cli.manual`|method|priv|40-46|Print non-Linux installation or removal instructions.|REQ-004, REQ-006, REQ-033|
|`proxy`|const|priv|48|||
|`upgrade`|method|priv|53-90|Install both executable names from one revision.|REQ-003, REQ-004, REQ-032, REQ-033, REQ-035, REQ-036, REQ-037, CTN-009, DES-005|
|`exit`|const|priv|83|||
|`uninstall`|method|priv|96-133|Verify both binary identities before removing installed commands.|REQ-005, REQ-006, CTN-009, DES-005|
|`env`|const|priv|104|||
|`paths`|const|priv|115|||

## `src/cli/management_test.go` (Go, 126L, 5 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`cli`|mod|priv|1-94|||
|`cli.TestManagementCommands`|fn|pub|17-94||TST-003, TST-004, TST-014, REQ-003, REQ-004, REQ-006, REQ-032, REQ-033, REQ-034, REQ-035, REQ-036, REQ-037|
|`cli.out`|const|priv|30|||
|`TestDisplayWidthAndVersionTuples`|fn|pub|97-107||TST-009, TST-024, TST-028, REQ-047, DES-013|
|`TestAtomicFailure`|fn|pub|110-126||DES-014, REQ-017, REQ-018|

## `src/cli/render.go` (Go, 151L, 11 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`cli`|mod|priv|1-42|||
|`cli.table`|fn|priv|12-42|Measure terminal cells and draw a rectangular table.|DES-013, DES-053, DES-054, DES-055, DES-056, DES-102|
|`node`|struct|priv|44-48|||
|`write`|method|priv|52-64|Emit node details and descendants with the owning prefix.|DES-012|
|`printNode`|method|priv|68-82|Mark the selected value and default state.|REQ-019|
|`rows`|const|priv|73|||
|`infoNode`|method|priv|86-105|Describe choices and shell examples for one parameter.|REQ-020|
|`rows`|const|priv|93|||
|`render`|fn|priv|109-151|Build the requested configuration subtree.|DES-012, REQ-019, REQ-020|
|`child`|const|priv|127|||
|`b`|const|priv|143|||

## `src/cli/version_check.go` (Go, 190L, 18 symbols)
> Imports: `(`

| Symbol | Kind | Vis | Lines | Brief | Satisfies |
|---|---|---|---|---|---|
|`cli`|mod|priv|1-29|||
|`cli.colorJSON`|const|priv|20|||
|`cli.colors`|const|priv|23||REQ-026, REQ-040, REQ-041|
|`cli.c`|const|priv|24|||
|`notify`|method|priv|33-36|Write one colored notification followed by a reset.|DES-008, REQ-026|
|`proxyURL`|fn|priv|41-51|Escape the module path for the Go proxy protocol.|REQ-009|
|`path`|const|priv|42|||
|`source`|struct|priv|53|||
|`fetch`|method|priv|62-90|Query one version source and extract its JSON field.|CTN-006, REQ-009, REQ-028, REQ-029|
|`payload`|const|priv|81|||
|`networkError`|fn|priv|94-100|Distinguish timeouts from other transport errors.|REQ-014|
|`e`|const|priv|95|||
|`trimVersion`|fn|priv|104-109|Remove one optional tag prefix.|REQ-029|
|`versionTuple`|fn|priv|113-125|Parse leading digits of each version component.|REQ-047|
|`idle`|fn|priv|129-137|Skip checks before the cached deadline.|REQ-008|
|`cache`|const|priv|131|||
|`saveCache`|method|priv|141-152|Store the UTC check time and next eligible check.|REQ-010, REQ-011, REQ-013, REQ-015, REQ-031, REQ-046, CTN-007|
|`checkVersions`|method|priv|156-190|Check the module proxy and optionally report both sources.|REQ-002, REQ-007, REQ-012, REQ-014, REQ-027, REQ-030, REQ-045, DES-006, DES-007, CTN-008|

---

## Requirement Traceability Index

| Requirement | Implementing Symbols |
|---|---|
| `CTN-006` | `src/cli/core.go#Run (L46-59)`, `src/cli/version_check.go#fetch (L62-90)` |
| `CTN-007` | `src/cli/version_check.go#saveCache (L141-152)` |
| `CTN-008` | `src/cli/version_check.go#checkVersions (L156-190)` |
| `CTN-009` | `src/cli/management.go#upgrade (L53-90)`, `src/cli/management.go#uninstall (L96-133)` |
| `DES-003` | `src/cli/core.go#Run (L46-59)` |
| `DES-004` | `src/cli/core.go#Run (L46-59)` |
| `DES-005` | `src/cli/management.go#upgrade (L53-90)`, `src/cli/management.go#uninstall (L96-133)` |
| `DES-006` | `src/cli/version_check.go#checkVersions (L156-190)` |
| `DES-007` | `src/cli/version_check.go#checkVersions (L156-190)` |
| `DES-008` | `src/cli/version_check.go#notify (L33-36)` |
| `DES-010` | `src/cli/config.go#schema (L30)`, `src/cli/config.go#sectionNames (L72-78)`, `src/cli/config.go#names (L82-88)` |
| `DES-012` | `src/cli/render.go#write (L52-64)`, `src/cli/render.go#render (L109-151)` |
| `DES-013` | `src/cli/management_test.go#TestDisplayWidthAndVersionTuples (L97-107)`, `src/cli/render.go#cli.table (L12-42)` |
| `DES-014` | `src/cli/config.go#persist (L261-291)`, `src/cli/management_test.go#TestAtomicFailure (L110-126)` |
| `DES-053` | `src/cli/render.go#cli.table (L12-42)` |
| `DES-054` | `src/cli/render.go#cli.table (L12-42)` |
| `DES-055` | `src/cli/render.go#cli.table (L12-42)` |
| `DES-056` | `src/cli/render.go#cli.table (L12-42)` |
| `DES-058` | `src/cli/config.go#resolve (L170-196)` |
| `DES-072` | `src/cli/core.go#cli.Version (L21)` |
| `DES-101` | `src/cli/config.go#prune (L138-151)`, `src/cli/config.go#update (L325-351)` |
| `DES-102` | `src/cli/render.go#cli.table (L12-42)` |
| `PRJ-003` | `src/cli/core.go#Run (L46-59)` |
| `PRJ-004` | `src/cli/core.go#Run (L46-59)` |
| `PRJ-005` | `src/cli/core.go#Run (L46-59)` |
| `PRJ-006` | `src/cli/core.go#Run (L46-59)` |
| `REQ-001` | `src/cli/core.go#dispatch (L63-98)`, `src/cli/management.go#cli.help (L15)` |
| `REQ-002` | `src/cli/core.go#cli.Version (L21)`, `src/cli/core.go#dispatch (L63-98)`, `src/cli/version_check.go#checkVersions (L156-190)` |
| `REQ-003` | `src/cli/management.go#upgrade (L53-90)`, `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `REQ-004` | `src/cli/management.go#cli.manual (L40-46)`, `src/cli/management.go#upgrade (L53-90)`, `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `REQ-005` | `src/cli/management.go#uninstall (L96-133)` |
| `REQ-006` | `src/cli/management.go#cli.manual (L40-46)`, `src/cli/management.go#uninstall (L96-133)`, `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `REQ-007` | `src/cli/core.go#dispatch (L63-98)`, `src/cli/version_check.go#checkVersions (L156-190)` |
| `REQ-008` | `src/cli/version_check.go#idle (L129-137)` |
| `REQ-009` | `src/cli/version_check.go#proxyURL (L41-51)`, `src/cli/version_check.go#fetch (L62-90)` |
| `REQ-010` | `src/cli/version_check.go#saveCache (L141-152)` |
| `REQ-011` | `src/cli/version_check.go#saveCache (L141-152)` |
| `REQ-012` | `src/cli/core.go#cli.Version (L21)`, `src/cli/version_check.go#checkVersions (L156-190)` |
| `REQ-013` | `src/cli/version_check.go#saveCache (L141-152)` |
| `REQ-014` | `src/cli/version_check.go#networkError (L94-100)`, `src/cli/version_check.go#checkVersions (L156-190)` |
| `REQ-015` | `src/cli/version_check.go#saveCache (L141-152)` |
| `REQ-016` | `src/cli/config.go#compact (L42-49)`, `src/cli/config.go#effective (L155-166)`, `src/cli/config.go#configure (L355-413)` |
| `REQ-017` | `src/cli/config.go#persist (L261-291)`, `src/cli/config.go#configure (L355-413)`, `src/cli/management_test.go#TestAtomicFailure (L110-126)` |
| `REQ-018` | `src/cli/config.go#persist (L261-291)`, `src/cli/config.go#configure (L355-413)`, `src/cli/management_test.go#TestAtomicFailure (L110-126)` |
| `REQ-019` | `src/cli/config.go#configure (L355-413)`, `src/cli/render.go#printNode (L68-82)`, `src/cli/render.go#render (L109-151)` |
| `REQ-020` | `src/cli/config.go#configure (L355-413)`, `src/cli/render.go#infoNode (L86-105)`, `src/cli/render.go#render (L109-151)` |
| `REQ-021` | `src/cli/config.go#configure (L355-413)` |
| `REQ-022` | `src/cli/config.go#resolve (L170-196)` |
| `REQ-023` | `src/cli/config.go#jsonType (L53-68)`, `src/cli/config.go#validSurrogates (L202-222)`, `src/cli/config.go#load (L226-242)`, `src/cli/config.go#usage (L307-321)`, `src/cli/config.go#configure (L355-413)`, `src/cli/core.go#fail (L102-105)` |
| `REQ-026` | `src/cli/version_check.go#cli.colors (L23)`, `src/cli/version_check.go#notify (L33-36)` |
| `REQ-027` | `src/cli/version_check.go#checkVersions (L156-190)` |
| `REQ-028` | `src/cli/version_check.go#fetch (L62-90)` |
| `REQ-029` | `src/cli/version_check.go#fetch (L62-90)`, `src/cli/version_check.go#trimVersion (L104-109)` |
| `REQ-030` | `src/cli/version_check.go#checkVersions (L156-190)` |
| `REQ-031` | `src/cli/version_check.go#saveCache (L141-152)` |
| `REQ-032` | `src/cli/management.go#upgrade (L53-90)`, `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `REQ-033` | `src/cli/management.go#cli.manual (L40-46)`, `src/cli/management.go#upgrade (L53-90)`, `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `REQ-034` | `src/cli/core.go#dispatch (L63-98)`, `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `REQ-035` | `src/cli/management.go#upgrade (L53-90)`, `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `REQ-036` | `src/cli/management.go#upgrade (L53-90)`, `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `REQ-037` | `src/cli/management.go#upgrade (L53-90)`, `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `REQ-038` | `src/cli/core.go#dispatch (L63-98)` |
| `REQ-039` | `src/cli/management.go#cli.help (L15)` |
| `REQ-040` | `src/cli/version_check.go#cli.colors (L23)` |
| `REQ-041` | `src/cli/version_check.go#cli.colors (L23)` |
| `REQ-042` | `src/cli/config.go#schema (L30)` |
| `REQ-043` | `src/cli/config.go#checkDisabled (L246-257)`, `src/cli/core.go#dispatch (L63-98)` |
| `REQ-044` | `src/cli/config.go#checkDisabled (L246-257)` |
| `REQ-045` | `src/cli/core.go#dispatch (L63-98)`, `src/cli/version_check.go#checkVersions (L156-190)` |
| `REQ-046` | `src/cli/version_check.go#saveCache (L141-152)` |
| `REQ-047` | `src/cli/management_test.go#TestDisplayWidthAndVersionTuples (L97-107)`, `src/cli/version_check.go#versionTuple (L113-125)` |
| `REQ-048` | `src/cli/core.go#Run (L46-59)` |
| `REQ-049` | `src/cli/config.go#prune (L138-151)` |
| `REQ-050` | `src/cli/config.go#prune (L138-151)` |
| `REQ-051` | `src/cli/config.go#prune (L138-151)` |
| `REQ-052` | `src/cli/config.go#bootstrap (L295-303)` |
| `REQ-053` | `src/cli/config.go#unknown (L92-104)`, `src/cli/config.go#validate (L108-134)`, `src/cli/config.go#effective (L155-166)` |
| `TST-003` | `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `TST-004` | `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `TST-009` | `src/cli/management_test.go#TestDisplayWidthAndVersionTuples (L97-107)` |
| `TST-014` | `src/cli/management_test.go#cli.TestManagementCommands (L17-94)` |
| `TST-024` | `src/cli/management_test.go#TestDisplayWidthAndVersionTuples (L97-107)` |
| `TST-028` | `src/cli/management_test.go#TestDisplayWidthAndVersionTuples (L97-107)` |

### Uncovered SRS Requirements (126)
`CTN-001`, `CTN-002`, `CTN-003`, `CTN-004`, `CTN-005`, `CTN-010`, `CTN-011`, `CTN-012`, `CTN-013`, `DES-001`, `DES-002`, `DES-009`, `DES-011`, `DES-015`, `DES-016`, `DES-017`, `DES-018`, `DES-019`, `DES-020`, `DES-021`, `DES-022`, `DES-023`, `DES-024`, `DES-025`, `DES-026`, `DES-027`, `DES-028`, `DES-029`, `DES-030`, `DES-031`, `DES-032`, `DES-033`, `DES-034`, `DES-035`, `DES-036`, `DES-037`, `DES-038`, `DES-039`, `DES-040`, `DES-041`, `DES-042`, `DES-043`, `DES-044`, `DES-045`, `DES-046`, `DES-047`, `DES-048`, `DES-049`, `DES-050`, `DES-051`, `DES-052`, `DES-057`, `DES-059`, `DES-060`, `DES-070`, `DES-071`, `DES-073`, `DES-074`, `DES-075`, `DES-076`, `DES-077`, `DES-078`, `DES-079`, `DES-080`, `DES-081`, `DES-082`, `DES-083`, `DES-084`, `DES-085`, `DES-086`, `DES-087`, `DES-088`, `DES-089`, `DES-090`, `DES-091`, `DES-092`, `DES-093`, `DES-094`, `DES-095`, `DES-096`, `DES-097`, `DES-098`, `DES-099`, `DES-100`, `DES-103`, `DES-104`, `PRJ-001`, `PRJ-002`, `PRJ-007`, `PRJ-008`, `PRJ-009`, `TST-001`, `TST-002`, `TST-005`, `TST-006`, `TST-007`, `TST-008`, `TST-010`, `TST-011`, `TST-012`, `TST-013`, `TST-015`, `TST-016`, `TST-017`, `TST-018`, `TST-019`, `TST-020`, `TST-021`, `TST-022`, `TST-023`, `TST-025`, `TST-026`, `TST-027`, `TST-029`, `TST-030`, `TST-031`, `TST-032`, `TST-035`, `TST-036`, `TST-037`, `TST-038`, `TST-039`, `TST-040`, `TST-041`, `TST-042`, `TST-043`

### Orphan `@satisfies` IDs (0)
None.

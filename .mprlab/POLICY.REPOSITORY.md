# Repository Policy Sections

## Selected Manifest Contract

Apply this section when the task changes or validates a selected application manifest.

- Keep the selected application manifest versionless.
- Keep `owner`, `release`, and `lifecycle` as the required baseline fields.
- Use the fixed `artifacts`, `publications`, and `targets` catalogs.
- Use the typed `resources` catalog for independently managed provider objects.
- Keep resource references in the parameters of their consuming targets.
- Use explicit identity lists and ordered command lists.
- Declare CI and execution policy in the selected manifest's `lifecycle` field.
- Keep accepted field names, types, requirements, and functions after the approved source cutover.
- Add new fields to existing shapes only as optional fields with one canonical default.
- Normalize defaults before manifest identity calculation.
- Extend this same versionless schema for new capabilities.
- Reject unknown fields, obsolete collection shapes, and `schema_version`.
- Apply the current iOS baseline below.

### Current iOS Baseline

The operator selected a fresh iOS contract on September 10, 2026.
Previous iOS adapter acceptance does not constrain this contract.

- Require `build_system: local` and a repository-relative `.mjs` path in `build.ios`.
- Build and sign iOS artifacts locally through the shared native builder.
- Publish the sealed IPA through the shared App Store Connect adapter.
- Reject iOS `.sh` adapters, Xcode Cloud requests, and cloud publication receipts.
- Do not add compatibility dispatch, obsolete aliases, or migration requirements for the removed iOS contract.
- Preserve the declared TestFlight or App Store destination and its export restriction.

This baseline does not authorize removal of stored releases, credentials, or deployment state.

## Static Website Hosting

Apply this section to deployment or publication work for a browser frontend.

- Use GitHub Pages as the production host for each deployable browser frontend.
- Declare browser publication in `publications.github_pages.sites[]` and serving in `targets.github_pages.sites[]`.
- Use `gh-pages` as the publication branch.
- The GitHub Pages repository can differ from the application repository.
- Keep API and service routes on hostnames that differ from the website hostname.
- Reserve the GitHub Pages domain and its `www` hostname for GitHub Pages.
- Treat a container as an artifact source only when its static output goes to GitHub Pages.
- Verify publication through the public website and `/.mprlab-release.json`.
- Run the Governor check after each selected manifest change and before each release, publish, or deploy operation.

## Gateway Lifecycle Execution

Apply this section when the repository uses the selected-manifest lifecycle or owns Gateway infrastructure operations.

- Use the installed `fwd` runtime for application and infrastructure operations.
- Use `make deploy` as the full application operator command.
- Delegate it to `fwd deploy --app-root` for CI, preparation, publication, and deployment.
- When optional `release` or `publish` targets exist, delegate each target to the Gateway command with the same name.
- Keep `app-release`, `app-publish`, and `app-deploy` as internal manifest policy identifiers.
- Pass the selected application Git root through `--app-root`.
- Use `FWD_EXECUTABLE` for an explicit installed command.
- Preserve application source validation, release policy, resource ownership, private inputs, and sealed receipts.
- Keep each operation and its child calls on one captured runtime package and dependency environment.
- Keep Gateway inventory and private config under `FWD_OPERATOR_ROOT`.
- Use `$HOME/.config/fwd` as the default operator root.
- Select an explicit version with `fwd install --version <version> --repo-root <path>` to change the active runtime.
- Use Gateway source for repository CI, release preparation, and Gateway publication.
- Keep installation, application operations, and operator-controlled production activation as separate gates.

## Repository CI Requirements

Full CI, such as `make ci`, runs only inside a delivery command that the user authorizes, normally `make deploy`, or when the user names it in the current request. Use focused checks for all other work.
For read-only audits, use source inspection. For documentation-only changes, run the applicable document and repository checks. For changes confined to `.mprlab/`, run the Governor consistency check and `git diff --check`, and review changed prose.

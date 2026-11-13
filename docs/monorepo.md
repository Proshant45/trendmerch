# Monorepo decision — 2026-11-13

## Decision

Keep one Go module in `apps/api`, one npm application in `apps/web`, and a root Makefile
that coordinates their native commands. Keep HTTP as their interface and continue
shipping two independent deployables.

This fits the current code: only one JavaScript package exists, there are no shared
JavaScript packages to build, and Go already owns its dependency graph. npm workspaces,
Turborepo, Nx, and `go.work` would introduce coordination without an existing multi-package
need. Add them when there are real shared packages or multiple Go modules, not just
because the repository contains two applications. Do not import Go persistence models
into frontend types; coordinated commits and the real commerce check cover the existing
HTTP integration. Full OpenAPI generation would be a separate contract project.

## History and local migration

The existing API repository is the monorepo Git root. Its Go files were moved without
changing the Go module import path. The complete web mainline history was fetched from
the local web repository and joined with a two-parent merge, with the web tree at
`apps/web`. No history was rewritten or squashed. Both original commit tips are ancestors:

- API: `65d63b0`
- Web: `7d674aa`

The original sibling web checkout was left intact. It is now a migration source/reference;
future work should use `apps/web`. Historical frontend commits retain their old root paths;
use `git log 7d674aa -- path/in/web` to inspect that pre-import history.

The local directory is still named `trendmerch-api` to preserve this workspace and its
workspace. The canonical private repository is now
[Proshant45/trendmerch](https://github.com/Proshant45/trendmerch), with the monorepo on
`main`. `origin` points there; `legacy-api` retains the old API remote. The original API
main branch is preserved locally as `legacy/api-main`, and `codex/monorepo` retains the
completed migration commit. Hosting integrations have not been changed.

## Build and deployment paths

- Root `heroku.yml` points at `apps/api/Dockerfile`. Heroku uses the Dockerfile's directory
  as its build context, so its existing COPY paths still work. See
  [Heroku's manifest documentation](https://devcenter.heroku.com/articles/build-docker-images-heroku-yml).
- Vercel must connect to the chosen monorepo repository and set Root Directory to
  `apps/web`. Keep Node 22 and the app's `vercel.json` commands. See
  [Vercel monorepo documentation](https://vercel.com/docs/monorepos).
- Local/container API builds: `docker build -t trendmerch-api apps/api`.
- Local/container web builds: `docker build -t trendmerch-web --build-arg
  NEXT_PUBLIC_API_BASE_URL=... --build-arg NEXT_PUBLIC_SITE_URL=... apps/web`.
- Existing app-local Compose files remain usable from their app directories. The Compose files pin the original `trendmerch-api` and `trendmerch-web` project
  names to preserve existing volume identities;
  do not infer a new database volume from the changed directory name.
- GitHub Actions lives exclusively in root `.github/workflows`. Every commit checks
  both apps, and a separate job checks real commerce using the same revision. This
  deliberately avoids path filters silently skipping cross-application contract checks.
- API release packaging runs GoReleaser from `apps/api`. The placeholder linker target
  was removed and the binary stays named `trendmerch-api` regardless of repository name.

## Hosting cutover (not performed locally)

1. Review and publish the migration branch to the chosen shared repository.
2. Require API, web, and commerce CI checks before merging to the deployment branch.
3. Reconnect the existing Vercel project to that repository and select `apps/web`.
   Preserve domain and environment settings. Validate a preview before production cutover.
4. Keep Heroku on the chosen repository, using the root manifest and waiting for CI.
   If the repository name/owner changes, update that integration explicitly.
5. Merge the approved change, verify API health, admin login, storefront, checkout, and
   direct media upload. Stop new development in the old frontend repository afterward.

The initial filesystem migration was local. At the subsequent publishing step, the
private `Proshant45/trendmerch` repository was created for the monorepo. The original
repositories were not renamed or deleted. Provider settings and production deployments
remain unchanged until the hosting cutover is done.

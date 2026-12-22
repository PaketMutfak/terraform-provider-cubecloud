# terraform-provider-cubecloud

A Terraform provider for the [Cube Cloud](https://cube.dev/product/cube-cloud) Platform API
(`/api/v1`). It is not made by Cube. If Cube publishes an official provider, resources here
use Cube's own IDs (deployment id, user id, role id) as their Terraform IDs, so moving to it
is a `terraform import`, not a recreate.

Status: scaffold only. The provider configures a client but has no resources yet.
Planned resources, in order, are tracked in
[PaketMutfak/infra#377](https://github.com/PaketMutfak/infra/issues/377): deployment
settings, the Admin flag on a user, resource policies, custom roles and role assignments,
and scheduled notifications.

## Usage

```terraform
provider "cubecloud" {
  host    = "https://example.cubecloud.dev" # or CUBECLOUD_HOST
  api_key = var.cubecloud_api_key           # or CUBECLOUD_API_KEY
}
```

An API key acts as the Cube Cloud user who owns it. Admin-only endpoints (roles,
notifications, the Admin flag) need an Admin's key, and a key limited with
`allowedEndpoints` must cover all deployments to reach them.

## Development

Tools are pinned in `mise.toml`; nothing installs system-wide.

    mise install
    mise exec -- make            # fmt, lint, test, generate
    mise exec -- make testacc    # acceptance tests against a real tenant:
                                 # needs CUBECLOUD_HOST and CUBECLOUD_API_KEY

`make generate` rebuilds `docs/` from the provider schema and `examples/`. CI fails when it
changes anything, so commit its output.

### Checks

`main` is protected by a ruleset managed in
[PaketMutfak/infra](https://github.com/PaketMutfak/infra/blob/main/terraform/github/repository.tf).
It requires one review and a check named exactly `ci`: the `ci` job in
`.github/workflows/ci.yml`. Renaming that job, or adding path filters to it, blocks every
pull request.

### Following Cube's API

`api/cube-platform-api.yaml` is a copy of Cube's published OpenAPI 3.1 spec
(`https://docs.cube.dev/api-reference/api.yaml`). The daily `Cube API changes` workflow
opens an issue labelled `cube-api` for each new entry in the
[API changelog](https://docs.cube.dev/api-reference/changelog) RSS feed, and one when the
published spec differs from the copy. Once the provider follows a spec change, refresh the
copy with `mise exec -- make spec` in the PR that closes the issue.

### Schemas are written by hand

[`tfplugingen-openapi`](https://github.com/hashicorp/terraform-plugin-codegen-openapi) was
tried on the spec. It produced a schema for deployment settings (33 attributes, most of them
read-only), but skipped the user resource entirely: `embedTheme` is a `oneOf` without a
`type`, which the generator cannot map. It also generates schemas only, not the
create/read/update/delete code, and the first resources are singletons whose "delete" has
nothing to delete. So schemas are written by hand, using the spec as the reference.

## License

[MPL-2.0](LICENSE)

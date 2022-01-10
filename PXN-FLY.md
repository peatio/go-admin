# Admin Fly in PXN

We want admin features quickly and stably based on public GoAdmin repo versions.

## Notes

* patch some unavailable features

## Todo

* fully test support and make way to official PR 

## How to develop and tag?

main branch: `fly` (DO-NOT merge into master on purpose, other team used that)

### init 

* checkout branch `v1.2.23-fly-xxx` from `v1.2.23`
* develop and test
* merge into fly main branch
* tag with `v1.2.23-fly.1`
* used in other repo, replace official to above patched version

### patch develop

* checkout branch `feat/xxx` from fly main branch
* develop and test
* merge into fly main branch
* tag with `v1.2.23-fly.2`

### upstream version upgrade

* checkout branch `upgrade/v1.2.24-xxx` from fly main branch
* run test
* merge into fly main branch
* tag with `v1.2.24-fly.1`

## Fly Changelogs

### v1.2.23-fly.1 [Compare with v1.2.23](https://github.com/GoAdminGroup/go-admin/compare/v1.2.23...peatio:v1.2.23-fly.1)
* upgrade to golang1.16 and disable go-module-vendor way
* make field label as CamelCase like `CustomerID` other than `Customer_id` by default after generated
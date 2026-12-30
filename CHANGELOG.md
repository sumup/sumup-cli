# Changelog

## [0.12.0](https://github.com/sumup/sumup-cli/compare/v0.11.0...v0.12.0) (2026-12-30)


### Features

* **samples:** prefer flags for simple request bodies ([#239](https://github.com/sumup/sumup-cli/issues/239)) ([8437e8f](https://github.com/sumup/sumup-cli/commit/8437e8f87b2ca114fc1d039759dcaa9459f32e86))

## [0.11.0](https://github.com/sumup/sumup-cli/compare/v0.10.0...v0.11.0) (2026-12-30)


### ⚠ BREAKING CHANGES

* **cli:** API commands accept OpenAPI parameters and JSON bodies and write API responses directly to stdout.

### Features

* **cli:** add a quiet mode ([#224](https://github.com/sumup/sumup-cli/issues/224)) ([ab3a1f2](https://github.com/sumup/sumup-cli/commit/ab3a1f220ca47373016a77c01c3b6c42e9a3d7eb))
* **cli:** add authentication profiles and status ([#214](https://github.com/sumup/sumup-cli/issues/214)) ([797e16e](https://github.com/sumup/sumup-cli/commit/797e16e9df47425c6db4cc94190329246d9f61a5))
* **cli:** add offline command discovery ([#212](https://github.com/sumup/sumup-cli/issues/212)) ([dee9f32](https://github.com/sumup/sumup-cli/commit/dee9f32b10487c5fcdfada11898efa9c25481494))
* **cli:** discover and listen to webhook events ([#217](https://github.com/sumup/sumup-cli/issues/217)) ([fe10543](https://github.com/sumup/sumup-cli/commit/fe10543a75a377d1aaad6f594faedff7a0267380))
* **cli:** generate API commands from OpenAPI ([#216](https://github.com/sumup/sumup-cli/issues/216)) ([c0c3d10](https://github.com/sumup/sumup-cli/commit/c0c3d10af07c0fbea4f32ec559cea0c92c7561e7))
* **cli:** generate command input metadata from OpenAPI ([#213](https://github.com/sumup/sumup-cli/issues/213)) ([5193a2b](https://github.com/sumup/sumup-cli/commit/5193a2b5bc93d98d25e364a55a6334d2cfc431a0))
* **cli:** highlight JSON output in terminals ([#221](https://github.com/sumup/sumup-cli/issues/221)) ([0a6bc5b](https://github.com/sumup/sumup-cli/commit/0a6bc5be9211b1097d61ae7ae7673e04a3f7b31d))
* **cli:** search the public developer documentation index ([#218](https://github.com/sumup/sumup-cli/issues/218)) ([46242f4](https://github.com/sumup/sumup-cli/commit/46242f4b42ecc0d006af64bbbbc9e99f0c650da0))
* **cli:** suggest commands for typos ([#223](https://github.com/sumup/sumup-cli/issues/223)) ([02a068c](https://github.com/sumup/sumup-cli/commit/02a068caa2e6241a11f05feb48f33e6a2f8248f8))
* **cli:** use the developer docs search API ([#225](https://github.com/sumup/sumup-cli/issues/225)) ([488f463](https://github.com/sumup/sumup-cli/commit/488f463da5a3684e6f6aaca81d4b263810a9992a))
* **events:** trigger example events and sign local deliveries ([#238](https://github.com/sumup/sumup-cli/issues/238)) ([c801ba9](https://github.com/sumup/sumup-cli/commit/c801ba9a9cebf2c864b39dcbc7873c593880fef5))
* improve styling, structure, cleanup ([#229](https://github.com/sumup/sumup-cli/issues/229)) ([27a1cd0](https://github.com/sumup/sumup-cli/commit/27a1cd02c87bb741bb176d512634c2398e2083e7))
* shell completions ([#230](https://github.com/sumup/sumup-cli/issues/230)) ([316fc0c](https://github.com/sumup/sumup-cli/commit/316fc0c444c0c44ee24accd6778accd1bc399397))


### Bug Fixes

* **cli:** use jq-style terminal colors for JSON ([#222](https://github.com/sumup/sumup-cli/issues/222)) ([229c264](https://github.com/sumup/sumup-cli/commit/229c2647fd08ef6981bf55535f277bb81375b06f))

## [0.10.0](https://github.com/sumup/sumup-cli/compare/v0.9.0...v0.10.0) (2026-12-05)


### Features

* **context:** make merchant selection scriptable ([#202](https://github.com/sumup/sumup-cli/issues/202)) ([bbe3cfd](https://github.com/sumup/sumup-cli/commit/bbe3cfd2448f0a4a689ccff66117318a6bd80f6c))


### Bug Fixes

* **cli:** keep JSON stdout machine-readable ([#204](https://github.com/sumup/sumup-cli/issues/204)) ([f301706](https://github.com/sumup/sumup-cli/commit/f3017063b2ff7bc3bdf1522ae58098b4700fc617))
* **context:** isolate interactive merchant selection ([#209](https://github.com/sumup/sumup-cli/issues/209)) ([387f5e0](https://github.com/sumup/sumup-cli/commit/387f5e0fdc729731bd0c66995576573407f32e18))

## [0.9.0](https://github.com/sumup/sumup-cli/compare/v0.8.0...v0.9.0) (2026-11-03)


### Features

* add missing sales commands ([#184](https://github.com/sumup/sumup-cli/issues/184)) ([6cce556](https://github.com/sumup/sumup-cli/commit/6cce5567a1ce68d36226183684050c59bdb45cc7))

## [0.8.0](https://github.com/sumup/sumup-cli/compare/v0.7.0...v0.8.0) (2026-11-03)


### Features

* improve codesamples, update README.md ([#180](https://github.com/sumup/sumup-cli/issues/180)) ([bcae320](https://github.com/sumup/sumup-cli/commit/bcae3205e14be2a35f351084d4903d52ed4c487b))

## [0.7.0](https://github.com/sumup/sumup-cli/compare/v0.6.0...v0.7.0) (2026-10-26)


### Features

* synced file(s) with sumup/apis ([#165](https://github.com/sumup/sumup-cli/issues/165)) ([7c3d02e](https://github.com/sumup/sumup-cli/commit/7c3d02e23d598e73f8523f41eb07fd9b4550bca3))

## [0.6.0](https://github.com/sumup/sumup-cli/compare/v0.5.2...v0.6.0) (2026-09-20)


### Features

* **cd:** notarize macOS release binaries ([#123](https://github.com/sumup/sumup-cli/issues/123)) ([38fea52](https://github.com/sumup/sumup-cli/commit/38fea5200264efbd19a8c05c5c068ec5d742b67c))

## [0.5.2](https://github.com/sumup/sumup-cli/compare/v0.5.1...v0.5.2) (2026-09-11)


### Bug Fixes

* include all operations in code samples ([#151](https://github.com/sumup/sumup-cli/issues/151)) ([d8e8fdf](https://github.com/sumup/sumup-cli/commit/d8e8fdf9998eb2a12a6fab55d728b8913e5146b3))

## [0.5.1](https://github.com/sumup/sumup-cli/compare/v0.5.0...v0.5.1) (2026-09-11)


### Miscellaneous Chores

* release 0.5.1 ([6843dbc](https://github.com/sumup/sumup-cli/commit/6843dbc5e3f18a86187e78def6289a63ce7c1f28))

## [0.5.0](https://github.com/sumup/sumup-cli/compare/v0.4.1...v0.5.0) (2026-08-20)


### Features

* **codegen:** improve generated codesamples ([#139](https://github.com/sumup/sumup-cli/issues/139)) ([65392cb](https://github.com/sumup/sumup-cli/commit/65392cb8c210b1617d054dda6982ce5c00bc137e))


### Bug Fixes

* add missing go card reader checkout ([#137](https://github.com/sumup/sumup-cli/issues/137)) ([f2108af](https://github.com/sumup/sumup-cli/commit/f2108af6a11f986d93471d61b30e4e7a46b6fdb7))

## [0.4.1](https://github.com/sumup/sumup-cli/compare/v0.4.0...v0.4.1) (2026-08-18)


### Bug Fixes

* **cd:** declare cask manpage and completions ([#130](https://github.com/sumup/sumup-cli/issues/130)) ([1c048eb](https://github.com/sumup/sumup-cli/commit/1c048eb615eed02d8bbc020aabac5bafad93e974))
* **cd:** reuse existing CLI code samples PR ([#128](https://github.com/sumup/sumup-cli/issues/128)) ([b4f34e1](https://github.com/sumup/sumup-cli/commit/b4f34e107b531c5b6f3d0ad84f7d2aa2c0f45d70))

## [0.4.0](https://github.com/sumup/sumup-cli/compare/v0.3.1...v0.4.0) (2026-08-18)


### Features

* autocomplete, man pages ([#120](https://github.com/sumup/sumup-cli/issues/120)) ([a03c6b6](https://github.com/sumup/sumup-cli/commit/a03c6b637a334c63ec7c6a7aaf542bc5d56c8b67))
* **build:** more release targets ([#17](https://github.com/sumup/sumup-cli/issues/17)) ([84a8c4d](https://github.com/sumup/sumup-cli/commit/84a8c4df29f7dd37bda3affd3e0957a6397f95f0))
* **cd:** publish homebrew cask ([#121](https://github.com/sumup/sumup-cli/issues/121)) ([cc43546](https://github.com/sumup/sumup-cli/commit/cc435469dfe364c1b446c2a813eaa0a2ec0b2225))
* **cli:** expand sdk command coverage ([#38](https://github.com/sumup/sumup-cli/issues/38)) ([5f2aa0b](https://github.com/sumup/sumup-cli/commit/5f2aa0b02879c887e4f9a404898b73c4a7b01dc8))
* **cmd:** list roles ([#70](https://github.com/sumup/sumup-cli/issues/70)) ([1637521](https://github.com/sumup/sumup-cli/commit/1637521677902eafdb041c90336558279e24349b))
* **commands:** standardize mutation acknowledgements ([#56](https://github.com/sumup/sumup-cli/issues/56)) ([6c94384](https://github.com/sumup/sumup-cli/commit/6c9438480865283fbff54bc33208d02ea16c1b5d))
* **deps:** bump all to latest ([#25](https://github.com/sumup/sumup-cli/issues/25)) ([b61b2cb](https://github.com/sumup/sumup-cli/commit/b61b2cba4468c706762f7136226940f0082dc4dc))
* **display:** add configurable table options ([#53](https://github.com/sumup/sumup-cli/issues/53)) ([b43876b](https://github.com/sumup/sumup-cli/commit/b43876bbf2e59056f46e5b253e6708ecdbc565f5))
* **display:** add sectioned detail rendering ([#51](https://github.com/sumup/sumup-cli/issues/51)) ([0721c98](https://github.com/sumup/sumup-cli/commit/0721c98965981dc20618543efdb9621dd61fbfa7))
* **display:** add shared mutation renderer ([#67](https://github.com/sumup/sumup-cli/issues/67)) ([b8276de](https://github.com/sumup/sumup-cli/commit/b8276de14d9f59ebe37335219a3f30a1d6e35d44))
* init ([d34c88b](https://github.com/sumup/sumup-cli/commit/d34c88b858752fa19bc62ab0dd56918a1d0d4a61))
* **members:** get, update support ([#27](https://github.com/sumup/sumup-cli/issues/27)) ([5ec0eab](https://github.com/sumup/sumup-cli/commit/5ec0eab5a7db26d95fd4dcb033ec1d76696b18c5))
* openapi endpoints parity ([#117](https://github.com/sumup/sumup-cli/issues/117)) ([4c866f7](https://github.com/sumup/sumup-cli/commit/4c866f7d787293ec63bbcc619a57e9af8cea6091))
* release please setup ([#19](https://github.com/sumup/sumup-cli/issues/19)) ([18c8a35](https://github.com/sumup/sumup-cli/commit/18c8a353e6f293a6001edf96e90dc1b0bf3e5ebd))
* release setup with goreleaser ([#16](https://github.com/sumup/sumup-cli/issues/16)) ([c202f62](https://github.com/sumup/sumup-cli/commit/c202f622933468e0f2a1306a39cbb73b79b437a7))
* support customers ([#26](https://github.com/sumup/sumup-cli/issues/26)) ([05c7a77](https://github.com/sumup/sumup-cli/commit/05c7a77a7f2545f00d3684b6d6e3dc685fceebf4))
* **tooling:** make install target ([#55](https://github.com/sumup/sumup-cli/issues/55)) ([b3d9fbc](https://github.com/sumup/sumup-cli/commit/b3d9fbc32eb189a6c677a483c739e7e69ae72c50))
* update checkout cmd ([#110](https://github.com/sumup/sumup-cli/issues/110)) ([de954b3](https://github.com/sumup/sumup-cli/commit/de954b3823594cf5e9d2cdc5aaf795c52eecffa3))
* update SumUp Go SDK ([#14](https://github.com/sumup/sumup-cli/issues/14)) ([f135135](https://github.com/sumup/sumup-cli/commit/f1351355d6b16d31acf9c6c7649a44bb87dcebc8))
* update testing setup ([#41](https://github.com/sumup/sumup-cli/issues/41)) ([ba39555](https://github.com/sumup/sumup-cli/commit/ba395558342281a3c2710f890b8853a4de7279b5))
* use exactly one command per operation ([#118](https://github.com/sumup/sumup-cli/issues/118)) ([495d37f](https://github.com/sumup/sumup-cli/commit/495d37fceaded241b8406a0a2d9e626a79649202))
* **version:** honor shared output settings ([#49](https://github.com/sumup/sumup-cli/issues/49)) ([0c6fc93](https://github.com/sumup/sumup-cli/commit/0c6fc9304971753238f97f55ae266b33a4db4622))


### Bug Fixes

* **cd:** publish releases via draft for immutable GitHub releases ([#124](https://github.com/sumup/sumup-cli/issues/124)) ([8d2684e](https://github.com/sumup/sumup-cli/commit/8d2684ed06f3582ecc90a9589303f7fd6530732b))
* **cd:** simplify release flow without immutable drafts ([#126](https://github.com/sumup/sumup-cli/issues/126)) ([46394ba](https://github.com/sumup/sumup-cli/commit/46394ba57ec125a8afc025632cc9e669917483e0))
* **cli:** honor merchant context fallback ([#40](https://github.com/sumup/sumup-cli/issues/40)) ([b4bfee8](https://github.com/sumup/sumup-cli/commit/b4bfee844c3858185e4e771b672b6332016a7b7c))
* **commands:** handle nil list responses safely ([#59](https://github.com/sumup/sumup-cli/issues/59)) ([902f838](https://github.com/sumup/sumup-cli/commit/902f838ea9e523611cd2ffe32bb246a4da044311))
* **commands:** honor exact timestamp formatting consistently ([#62](https://github.com/sumup/sumup-cli/issues/62)) ([15b78bd](https://github.com/sumup/sumup-cli/commit/15b78bdd255e8e595fa1438a73a5df753e52ae53))
* **context:** ignore stale membership search results ([#48](https://github.com/sumup/sumup-cli/issues/48)) ([8c1d316](https://github.com/sumup/sumup-cli/commit/8c1d316bf60e958b600567b669ce9cf934b02f1b))
* **message:** respect no-color terminal settings ([#64](https://github.com/sumup/sumup-cli/issues/64)) ([e6e3187](https://github.com/sumup/sumup-cli/commit/e6e3187b17c39124e673d3433949a7ace3d74eb2))
* parse monetary CLI amounts as decimals ([#45](https://github.com/sumup/sumup-cli/issues/45)) ([ef0e886](https://github.com/sumup/sumup-cli/commit/ef0e886a948517c2a45d515598928e14183d9d6f))
* **readers:** avoid panic on sparse problem responses ([#60](https://github.com/sumup/sumup-cli/issues/60)) ([df6f67d](https://github.com/sumup/sumup-cli/commit/df6f67d431e2ab51c80446a0749b78fed44b14eb))

## [0.3.0](https://github.com/sumup/sumup-cli/compare/v0.2.0...v0.3.0) (2026-08-18)


### Features

* autocomplete, man pages ([#120](https://github.com/sumup/sumup-cli/issues/120)) ([a03c6b6](https://github.com/sumup/sumup-cli/commit/a03c6b637a334c63ec7c6a7aaf542bc5d56c8b67))
* **cd:** publish homebrew cask ([#121](https://github.com/sumup/sumup-cli/issues/121)) ([cc43546](https://github.com/sumup/sumup-cli/commit/cc435469dfe364c1b446c2a813eaa0a2ec0b2225))

## [0.2.0](https://github.com/sumup/sumup-cli/compare/v0.1.0...v0.2.0) (2026-08-15)


### Features

* **build:** more release targets ([#17](https://github.com/sumup/sumup-cli/issues/17)) ([84a8c4d](https://github.com/sumup/sumup-cli/commit/84a8c4df29f7dd37bda3affd3e0957a6397f95f0))
* **cli:** expand sdk command coverage ([#38](https://github.com/sumup/sumup-cli/issues/38)) ([5f2aa0b](https://github.com/sumup/sumup-cli/commit/5f2aa0b02879c887e4f9a404898b73c4a7b01dc8))
* **cmd:** list roles ([#70](https://github.com/sumup/sumup-cli/issues/70)) ([1637521](https://github.com/sumup/sumup-cli/commit/1637521677902eafdb041c90336558279e24349b))
* **commands:** standardize mutation acknowledgements ([#56](https://github.com/sumup/sumup-cli/issues/56)) ([6c94384](https://github.com/sumup/sumup-cli/commit/6c9438480865283fbff54bc33208d02ea16c1b5d))
* **deps:** bump all to latest ([#25](https://github.com/sumup/sumup-cli/issues/25)) ([b61b2cb](https://github.com/sumup/sumup-cli/commit/b61b2cba4468c706762f7136226940f0082dc4dc))
* **display:** add configurable table options ([#53](https://github.com/sumup/sumup-cli/issues/53)) ([b43876b](https://github.com/sumup/sumup-cli/commit/b43876bbf2e59056f46e5b253e6708ecdbc565f5))
* **display:** add sectioned detail rendering ([#51](https://github.com/sumup/sumup-cli/issues/51)) ([0721c98](https://github.com/sumup/sumup-cli/commit/0721c98965981dc20618543efdb9621dd61fbfa7))
* **display:** add shared mutation renderer ([#67](https://github.com/sumup/sumup-cli/issues/67)) ([b8276de](https://github.com/sumup/sumup-cli/commit/b8276de14d9f59ebe37335219a3f30a1d6e35d44))
* init ([d34c88b](https://github.com/sumup/sumup-cli/commit/d34c88b858752fa19bc62ab0dd56918a1d0d4a61))
* **members:** get, update support ([#27](https://github.com/sumup/sumup-cli/issues/27)) ([5ec0eab](https://github.com/sumup/sumup-cli/commit/5ec0eab5a7db26d95fd4dcb033ec1d76696b18c5))
* openapi endpoints parity ([#117](https://github.com/sumup/sumup-cli/issues/117)) ([4c866f7](https://github.com/sumup/sumup-cli/commit/4c866f7d787293ec63bbcc619a57e9af8cea6091))
* release please setup ([#19](https://github.com/sumup/sumup-cli/issues/19)) ([18c8a35](https://github.com/sumup/sumup-cli/commit/18c8a353e6f293a6001edf96e90dc1b0bf3e5ebd))
* release setup with goreleaser ([#16](https://github.com/sumup/sumup-cli/issues/16)) ([c202f62](https://github.com/sumup/sumup-cli/commit/c202f622933468e0f2a1306a39cbb73b79b437a7))
* support customers ([#26](https://github.com/sumup/sumup-cli/issues/26)) ([05c7a77](https://github.com/sumup/sumup-cli/commit/05c7a77a7f2545f00d3684b6d6e3dc685fceebf4))
* **tooling:** make install target ([#55](https://github.com/sumup/sumup-cli/issues/55)) ([b3d9fbc](https://github.com/sumup/sumup-cli/commit/b3d9fbc32eb189a6c677a483c739e7e69ae72c50))
* update checkout cmd ([#110](https://github.com/sumup/sumup-cli/issues/110)) ([de954b3](https://github.com/sumup/sumup-cli/commit/de954b3823594cf5e9d2cdc5aaf795c52eecffa3))
* update SumUp Go SDK ([#14](https://github.com/sumup/sumup-cli/issues/14)) ([f135135](https://github.com/sumup/sumup-cli/commit/f1351355d6b16d31acf9c6c7649a44bb87dcebc8))
* update testing setup ([#41](https://github.com/sumup/sumup-cli/issues/41)) ([ba39555](https://github.com/sumup/sumup-cli/commit/ba395558342281a3c2710f890b8853a4de7279b5))
* use exactly one command per operation ([#118](https://github.com/sumup/sumup-cli/issues/118)) ([495d37f](https://github.com/sumup/sumup-cli/commit/495d37fceaded241b8406a0a2d9e626a79649202))
* **version:** honor shared output settings ([#49](https://github.com/sumup/sumup-cli/issues/49)) ([0c6fc93](https://github.com/sumup/sumup-cli/commit/0c6fc9304971753238f97f55ae266b33a4db4622))


### Bug Fixes

* **cli:** honor merchant context fallback ([#40](https://github.com/sumup/sumup-cli/issues/40)) ([b4bfee8](https://github.com/sumup/sumup-cli/commit/b4bfee844c3858185e4e771b672b6332016a7b7c))
* **commands:** handle nil list responses safely ([#59](https://github.com/sumup/sumup-cli/issues/59)) ([902f838](https://github.com/sumup/sumup-cli/commit/902f838ea9e523611cd2ffe32bb246a4da044311))
* **commands:** honor exact timestamp formatting consistently ([#62](https://github.com/sumup/sumup-cli/issues/62)) ([15b78bd](https://github.com/sumup/sumup-cli/commit/15b78bdd255e8e595fa1438a73a5df753e52ae53))
* **context:** ignore stale membership search results ([#48](https://github.com/sumup/sumup-cli/issues/48)) ([8c1d316](https://github.com/sumup/sumup-cli/commit/8c1d316bf60e958b600567b669ce9cf934b02f1b))
* **message:** respect no-color terminal settings ([#64](https://github.com/sumup/sumup-cli/issues/64)) ([e6e3187](https://github.com/sumup/sumup-cli/commit/e6e3187b17c39124e673d3433949a7ace3d74eb2))
* parse monetary CLI amounts as decimals ([#45](https://github.com/sumup/sumup-cli/issues/45)) ([ef0e886](https://github.com/sumup/sumup-cli/commit/ef0e886a948517c2a45d515598928e14183d9d6f))
* **readers:** avoid panic on sparse problem responses ([#60](https://github.com/sumup/sumup-cli/issues/60)) ([df6f67d](https://github.com/sumup/sumup-cli/commit/df6f67d431e2ab51c80446a0749b78fed44b14eb))

# Changelog

## [1.10.5](https://github.com/googleapis/go-gorm-spanner/compare/v1.10.4...v1.10.5) (2026-12-19)


### Bug Fixes

* Update module github.com/googleapis/go-gorm-spanner to v1.10.4 ([#289](https://github.com/googleapis/go-gorm-spanner/issues/289)) ([6cf0e95](https://github.com/googleapis/go-gorm-spanner/commit/6cf0e95e519673f128c92050c438f51bcd786644))

## [1.10.4](https://github.com/googleapis/go-gorm-spanner/compare/v1.10.3...v1.10.4) (2026-12-16)


### Bug Fixes

* Implement GoogleSQL-compliant identifier quoting ([#271](https://github.com/googleapis/go-gorm-spanner/issues/271)) ([ab251f2](https://github.com/googleapis/go-gorm-spanner/commit/ab251f21c00932eaa8a3eb832a511549a6f40b04))
* **postgresql:** Qualify schema when dropping table dependencies ([#281](https://github.com/googleapis/go-gorm-spanner/issues/281)) ([e78a33a](https://github.com/googleapis/go-gorm-spanner/commit/e78a33a9db4e059e25b9711589d80073489ff45f))
* **postgresql:** Quote identifiers when auto-ordering queries ([#276](https://github.com/googleapis/go-gorm-spanner/issues/276)) ([39588d8](https://github.com/googleapis/go-gorm-spanner/commit/39588d82f63706f452d5a56a4c303d2fed419d65))
* Preserve caller Omit columns in update callback ([#280](https://github.com/googleapis/go-gorm-spanner/issues/280)) ([377f6f6](https://github.com/googleapis/go-gorm-spanner/commit/377f6f64daf61ae6cfa0ce685f5640be3b42a157))
* Quote sequence identifiers during table migration ([#273](https://github.com/googleapis/go-gorm-spanner/issues/273)) ([32417fd](https://github.com/googleapis/go-gorm-spanner/commit/32417fdd6ccbe1d4a7096afd487aa2dcfe0d99a4))
* Safely quote table names in ColumnTypes queries ([#283](https://github.com/googleapis/go-gorm-spanner/issues/283)) ([74a8bf7](https://github.com/googleapis/go-gorm-spanner/commit/74a8bf762948961c5791f92f41d057ac9c9c2b6f))
* Update all dependencies ([#261](https://github.com/googleapis/go-gorm-spanner/issues/261)) ([0fdf6b6](https://github.com/googleapis/go-gorm-spanner/commit/0fdf6b6ff44204f4906c7bf89fd95bb2e6279332))
* Update all dependencies ([#277](https://github.com/googleapis/go-gorm-spanner/issues/277)) ([2ce0fdd](https://github.com/googleapis/go-gorm-spanner/commit/2ce0fdd7b541ce7f07a8aa2b0620baef1ab2c32e))
* Update all dependencies ([#288](https://github.com/googleapis/go-gorm-spanner/issues/288)) ([19e4fa4](https://github.com/googleapis/go-gorm-spanner/commit/19e4fa4036e70acf6da78725ff5ee65d1a84da83))
* Update module cloud.google.com/go/spanner to v1.96.2 ([#278](https://github.com/googleapis/go-gorm-spanner/issues/278)) ([4c5a14c](https://github.com/googleapis/go-gorm-spanner/commit/4c5a14c59799ccc9153b9d037f329bcd3a46c38b))
* Update module github.com/googleapis/gax-go/v2 to v2.27.1 ([#285](https://github.com/googleapis/go-gorm-spanner/issues/285)) ([eb3a3f8](https://github.com/googleapis/go-gorm-spanner/commit/eb3a3f8f55a886b253f09f32258983767c862f09))
* Update module google.golang.org/api to v0.317.0 ([#282](https://github.com/googleapis/go-gorm-spanner/issues/282)) ([d47456c](https://github.com/googleapis/go-gorm-spanner/commit/d47456c5c329c857724294c8abd1efef44ebf376))
* Use GoogleSQL escaping and placeholder scanning in Explain ([#272](https://github.com/googleapis/go-gorm-spanner/issues/272)) ([8ddb74f](https://github.com/googleapis/go-gorm-spanner/commit/8ddb74f3c560ecd59e69b74781f87af79a4061cd))

## [1.10.3](https://github.com/googleapis/go-gorm-spanner/compare/v1.10.2...v1.10.3) (2026-11-13)


### Bug Fixes

* Update all dependencies ([#238](https://github.com/googleapis/go-gorm-spanner/issues/238)) ([d81b39e](https://github.com/googleapis/go-gorm-spanner/commit/d81b39e7400dbef694f9cd1581322577921068dc))
* Update all dependencies ([#245](https://github.com/googleapis/go-gorm-spanner/issues/245)) ([82fc770](https://github.com/googleapis/go-gorm-spanner/commit/82fc7704e56b58afbf5d4c3a294e821a8aa3ef3d))
* Update all dependencies ([#249](https://github.com/googleapis/go-gorm-spanner/issues/249)) ([073ccab](https://github.com/googleapis/go-gorm-spanner/commit/073ccab2d1d453a7205561280159e03fbcf1dcd1))
* Update all dependencies ([#250](https://github.com/googleapis/go-gorm-spanner/issues/250)) ([bb04a43](https://github.com/googleapis/go-gorm-spanner/commit/bb04a433d21dd36a4c54781b1ace9bfe0c65bbf2))
* Update all dependencies ([#257](https://github.com/googleapis/go-gorm-spanner/issues/257)) ([443d523](https://github.com/googleapis/go-gorm-spanner/commit/443d523ab45d7ddcedec66dd6ae50bca32c0b866))
* Update all dependencies ([#259](https://github.com/googleapis/go-gorm-spanner/issues/259)) ([e616fc8](https://github.com/googleapis/go-gorm-spanner/commit/e616fc8c5975d6eed7b9a48920632d5e84c4afe2))
* Update google.golang.org/genproto digest to 0afa2a6 ([#252](https://github.com/googleapis/go-gorm-spanner/issues/252)) ([dfdcf4e](https://github.com/googleapis/go-gorm-spanner/commit/dfdcf4e886ebee7aa99d14badca55d5570707302))
* Update google.golang.org/genproto digest to 3fe39f3 ([#254](https://github.com/googleapis/go-gorm-spanner/issues/254)) ([0d5933a](https://github.com/googleapis/go-gorm-spanner/commit/0d5933a8662eb8be4dab1b2306a20c9099a64721))
* Update google.golang.org/genproto digest to b2f2020 ([#255](https://github.com/googleapis/go-gorm-spanner/issues/255)) ([d692477](https://github.com/googleapis/go-gorm-spanner/commit/d692477e878bc2bd7e20806f69d0cc28132bde55))
* Update google.golang.org/genproto digest to f5fc221 ([#248](https://github.com/googleapis/go-gorm-spanner/issues/248)) ([f57444b](https://github.com/googleapis/go-gorm-spanner/commit/f57444b7555c6c7af46bd375fbfbcddc2c1971d2))
* Update module cloud.google.com/go/longrunning to v1.1.0 ([#241](https://github.com/googleapis/go-gorm-spanner/issues/241)) ([245eff1](https://github.com/googleapis/go-gorm-spanner/commit/245eff175aca71a0202fe1718a3b4156f9f5b865))
* Update module cloud.google.com/go/longrunning to v1.2.0 ([#246](https://github.com/googleapis/go-gorm-spanner/issues/246)) ([fad56ba](https://github.com/googleapis/go-gorm-spanner/commit/fad56baddd9e5b392bf10e7d1a9118b1d15d33cf))
* Update module github.com/docker/go-connections to v0.8.0 ([#256](https://github.com/googleapis/go-gorm-spanner/issues/256)) ([85a7dc1](https://github.com/googleapis/go-gorm-spanner/commit/85a7dc18bd1481ca1ce4108ff355200190166a22))
* Update module github.com/googleapis/go-sql-spanner to v1.26.0 ([#242](https://github.com/googleapis/go-gorm-spanner/issues/242)) ([fa4711e](https://github.com/googleapis/go-gorm-spanner/commit/fa4711ee50bd5608447fafd17e1520d32f7ed0ea))
* Update module google.golang.org/api to v0.288.0 ([#247](https://github.com/googleapis/go-gorm-spanner/issues/247)) ([fddb87a](https://github.com/googleapis/go-gorm-spanner/commit/fddb87a071de7e1ddd21e1429cdea406856b40af))
* Update module google.golang.org/api to v0.290.0 ([#253](https://github.com/googleapis/go-gorm-spanner/issues/253)) ([2e7992f](https://github.com/googleapis/go-gorm-spanner/commit/2e7992f689481845c2835b5093f825a9cd72c962))
* Update module google.golang.org/api to v0.291.0 ([#258](https://github.com/googleapis/go-gorm-spanner/issues/258)) ([4ea30d9](https://github.com/googleapis/go-gorm-spanner/commit/4ea30d9000a4724fbb4365a18d95f5347da7a40f))
* Update module google.golang.org/grpc to v1.83.0 ([#260](https://github.com/googleapis/go-gorm-spanner/issues/260)) ([0346911](https://github.com/googleapis/go-gorm-spanner/commit/03469116c57821c2078bda6f2b245f21f09c5e35))
* Update module google.golang.org/grpc to v1.83.1 [security] ([#263](https://github.com/googleapis/go-gorm-spanner/issues/263)) ([bdbf1de](https://github.com/googleapis/go-gorm-spanner/commit/bdbf1de27b47c6adb02039f5d51e7dda4fd52997))
* Update module google.golang.org/grpc to v1.83.2 [security] ([#264](https://github.com/googleapis/go-gorm-spanner/issues/264)) ([8b62e61](https://github.com/googleapis/go-gorm-spanner/commit/8b62e6137aad188ea202ba8e19b26e4a9f8c0b62))
* Update module gorm.io/gorm to v1.31.2 ([#240](https://github.com/googleapis/go-gorm-spanner/issues/240)) ([c44d244](https://github.com/googleapis/go-gorm-spanner/commit/c44d244b935b86983738be0a6580916662bbe1ef))

## [1.10.2](https://github.com/googleapis/go-gorm-spanner/compare/v1.10.1...v1.10.2) (2026-06-23)


### Bug Fixes

* Update all dependencies ([#226](https://github.com/googleapis/go-gorm-spanner/issues/226)) ([5314824](https://github.com/googleapis/go-gorm-spanner/commit/531482472d35a7be9cdb0fa7620d0affbcd14f59))
* Update all dependencies ([#233](https://github.com/googleapis/go-gorm-spanner/issues/233)) ([bfbb6fa](https://github.com/googleapis/go-gorm-spanner/commit/bfbb6faff24233a6eadd4ea8a1a7d0f9c6c5b870))
* Update all dependencies ([#237](https://github.com/googleapis/go-gorm-spanner/issues/237)) ([9d5e7cd](https://github.com/googleapis/go-gorm-spanner/commit/9d5e7cd58b2221c7a718d7acb3f2a788661d8934))
* Update all dependencies to 7ab31c2 ([#231](https://github.com/googleapis/go-gorm-spanner/issues/231)) ([2cbfc6f](https://github.com/googleapis/go-gorm-spanner/commit/2cbfc6f461e3b8724edd6b03254dc7c9d063f8ca))
* Update all dependencies to 87f3d3e ([#235](https://github.com/googleapis/go-gorm-spanner/issues/235)) ([de7e453](https://github.com/googleapis/go-gorm-spanner/commit/de7e45366ed7888a1f270afb82da75bb6b72478b))
* Update all dependencies to v0.285.0 ([#234](https://github.com/googleapis/go-gorm-spanner/issues/234)) ([e6efc3b](https://github.com/googleapis/go-gorm-spanner/commit/e6efc3b4b0c04b30439838bc2fa092e47d731cfd))
* Update all dependencies to v1 ([#229](https://github.com/googleapis/go-gorm-spanner/issues/229)) ([823f215](https://github.com/googleapis/go-gorm-spanner/commit/823f21527ba43e083a0098d5750ac5c25078807f))

## [1.10.1](https://github.com/googleapis/go-gorm-spanner/compare/v1.10.0...v1.10.1) (2026-04-14)


### Bug Fixes

* Update all dependencies ([#202](https://github.com/googleapis/go-gorm-spanner/issues/202)) ([fb966b4](https://github.com/googleapis/go-gorm-spanner/commit/fb966b426529d62d645999cdb79d0433702a928b))
* Update all dependencies ([#224](https://github.com/googleapis/go-gorm-spanner/issues/224)) ([26a1f20](https://github.com/googleapis/go-gorm-spanner/commit/26a1f20b828c696fc34c99f4ed872e2e54a3d239))

## [1.10.0](https://github.com/googleapis/go-gorm-spanner/compare/v1.9.1...v1.10.0) (2026-02-13)


### Features

* Support Spanner PostgreSQL databases ([#199](https://github.com/googleapis/go-gorm-spanner/issues/199)) ([7ebcabc](https://github.com/googleapis/go-gorm-spanner/commit/7ebcabc44a114cd146cb34e5a68ac89866b7fd01))


### Bug Fixes

* Update all dependencies ([#197](https://github.com/googleapis/go-gorm-spanner/issues/197)) ([7f65c12](https://github.com/googleapis/go-gorm-spanner/commit/7f65c12c7062783c1e0951a9bde0a2578190015c))
* Update all dependencies ([#201](https://github.com/googleapis/go-gorm-spanner/issues/201)) ([a8ab50e](https://github.com/googleapis/go-gorm-spanner/commit/a8ab50eab0af8893c3f1d1bc4b3850a3c8ab314b))

## [1.9.1](https://github.com/googleapis/go-gorm-spanner/compare/v1.9.0...v1.9.1) (2026-01-05)


### Bug Fixes

* Update all dependencies ([#190](https://github.com/googleapis/go-gorm-spanner/issues/190)) ([4a0488d](https://github.com/googleapis/go-gorm-spanner/commit/4a0488dc185363bfeedbe788bc56f12dfcee4836))
* Update all dependencies ([#193](https://github.com/googleapis/go-gorm-spanner/issues/193)) ([14819e4](https://github.com/googleapis/go-gorm-spanner/commit/14819e4e447996a158ade875bf768161da925fbd))

## [1.9.0](https://github.com/googleapis/go-gorm-spanner/compare/v1.8.6...v1.9.0) (2025-09-12)


### Features

* Use multiplexed sessions ([#189](https://github.com/googleapis/go-gorm-spanner/issues/189)) ([1130710](https://github.com/googleapis/go-gorm-spanner/commit/11307103f63534342dd7ad552e5d5921f417e8da))


### Bug Fixes

* Update all dependencies ([#186](https://github.com/googleapis/go-gorm-spanner/issues/186)) ([72d8a48](https://github.com/googleapis/go-gorm-spanner/commit/72d8a488457dd118f659a13b52a768d3c5073476))

## [1.8.6](https://github.com/googleapis/go-gorm-spanner/compare/v1.8.5...v1.8.6) (2025-08-18)


### Bug Fixes

* Update all dependencies ([#178](https://github.com/googleapis/go-gorm-spanner/issues/178)) ([9b45e14](https://github.com/googleapis/go-gorm-spanner/commit/9b45e146d5b3222c4af3655bf9dbca6a08073697))

## [1.8.5](https://github.com/googleapis/go-gorm-spanner/compare/v1.8.4...v1.8.5) (2025-08-06)


### Bug Fixes

* Update all dependencies ([#181](https://github.com/googleapis/go-gorm-spanner/issues/181)) ([7bed712](https://github.com/googleapis/go-gorm-spanner/commit/7bed712fc8ff94d5390452d62bee71f6fb056485))

## [1.8.4](https://github.com/googleapis/go-gorm-spanner/compare/v1.8.3...v1.8.4) (2025-08-05)


### Bug Fixes

* Update all dependencies ([#179](https://github.com/googleapis/go-gorm-spanner/issues/179)) ([ce25d99](https://github.com/googleapis/go-gorm-spanner/commit/ce25d99fa9b937c245f0562d9baf7946cde17b2f))

## [1.8.3](https://github.com/googleapis/go-gorm-spanner/compare/v1.8.2...v1.8.3) (2025-07-30)


### Bug Fixes

* Update all dependencies ([#172](https://github.com/googleapis/go-gorm-spanner/issues/172)) ([efad0e0](https://github.com/googleapis/go-gorm-spanner/commit/efad0e0b27e63f3b1421ceaf915dc23b2f953f70))
* Update all dependencies ([#174](https://github.com/googleapis/go-gorm-spanner/issues/174)) ([f8cbaf9](https://github.com/googleapis/go-gorm-spanner/commit/f8cbaf907f14a4fe4534f177fb5fb85d59cca861))

## [1.8.2](https://github.com/googleapis/go-gorm-spanner/compare/v1.8.1...v1.8.2) (2025-05-14)


### Bug Fixes

* Update all dependencies ([#170](https://github.com/googleapis/go-gorm-spanner/issues/170)) ([a0fefdf](https://github.com/googleapis/go-gorm-spanner/commit/a0fefdfd41d912f1fde8285023d5731604da6380))

## [1.8.1](https://github.com/googleapis/go-gorm-spanner/compare/v1.8.0...v1.8.1) (2025-04-28)


### Performance Improvements

* Skip gRPC trailers for queries ([#166](https://github.com/googleapis/go-gorm-spanner/issues/166)) ([faa75dd](https://github.com/googleapis/go-gorm-spanner/commit/faa75ddcb2600cd8a62348893dce54a3ed93628c))

## [1.8.0](https://github.com/googleapis/go-gorm-spanner/compare/v1.7.0...v1.8.0) (2025-03-28)


### Features

* Isolation level repeatable read ([#159](https://github.com/googleapis/go-gorm-spanner/issues/159)) ([44fee75](https://github.com/googleapis/go-gorm-spanner/commit/44fee75b8888b137ed8b64c01c8f1300c6450501))

## [1.7.0](https://github.com/googleapis/go-gorm-spanner/compare/v1.6.0...v1.7.0) (2025-03-10)


### Features

* Use IDENTITY for generated primary keys ([#150](https://github.com/googleapis/go-gorm-spanner/issues/150)) ([7e47047](https://github.com/googleapis/go-gorm-spanner/commit/7e47047f2a4ca7a9e899002dc734be70d853e7e5))


### Performance Improvements

* Use last_statement for auto-commit ([#154](https://github.com/googleapis/go-gorm-spanner/issues/154)) ([bd5a253](https://github.com/googleapis/go-gorm-spanner/commit/bd5a253d85e233d91b6cea98abdcc7742f2706c0))

## [1.6.0](https://github.com/googleapis/go-gorm-spanner/compare/v1.5.0...v1.6.0) (2025-02-17)


### Features

* Add native array data types ([#144](https://github.com/googleapis/go-gorm-spanner/issues/144)) ([6ecbebd](https://github.com/googleapis/go-gorm-spanner/commit/6ecbebd2973531414b78d1c43771ce452052a06a))
* Support custom Spanner configurations ([#136](https://github.com/googleapis/go-gorm-spanner/issues/136)) ([abc6937](https://github.com/googleapis/go-gorm-spanner/commit/abc69376fbda7def0862ce7e278312cefec3b9ae))


### Bug Fixes

* Return clear error message for unique constraints ([#138](https://github.com/googleapis/go-gorm-spanner/issues/138)) ([e97f49b](https://github.com/googleapis/go-gorm-spanner/commit/e97f49b1b4a625adf33964fa78114bc6d06b7cda))


### Documentation

* Add sample for using protobuf columns ([#140](https://github.com/googleapis/go-gorm-spanner/issues/140)) ([ea1290a](https://github.com/googleapis/go-gorm-spanner/commit/ea1290ac8d06fa149f783b81dee7103f65083ef7))
* Add samples and documentation for all data types ([#146](https://github.com/googleapis/go-gorm-spanner/issues/146)) ([29004ad](https://github.com/googleapis/go-gorm-spanner/commit/29004ad6dda7d92762a3684408cbf49d8df06f6c)), refs [#131](https://github.com/googleapis/go-gorm-spanner/issues/131)
* Add test to verify that FOR UPDATE clauses can be used ([#147](https://github.com/googleapis/go-gorm-spanner/issues/147)) ([9487235](https://github.com/googleapis/go-gorm-spanner/commit/9487235ea77b4eabf1180e958774e8d268fa7280))
* Update OnConflict limitations ([#148](https://github.com/googleapis/go-gorm-spanner/issues/148)) ([b635a27](https://github.com/googleapis/go-gorm-spanner/commit/b635a270c4e9bff3f581eab9b5ffe85e1acb145d))

## [1.5.0](https://github.com/googleapis/go-gorm-spanner/compare/v1.4.0...v1.5.0) (2025-01-20)


### Features

* Add sample code snippets for common Spanner and gorm features ([#123](https://github.com/googleapis/go-gorm-spanner/issues/123)) ([8ff4040](https://github.com/googleapis/go-gorm-spanner/commit/8ff4040de016d9e03bef66b439371ee2f45ee986))
* Add transaction runner ([#127](https://github.com/googleapis/go-gorm-spanner/issues/127)) ([b446423](https://github.com/googleapis/go-gorm-spanner/commit/b446423dfb01e1c4bc76a59a3bf98a445b899465))
* Support dry-run mode for auto-migrate ([#124](https://github.com/googleapis/go-gorm-spanner/issues/124)) ([abc7c9b](https://github.com/googleapis/go-gorm-spanner/commit/abc7c9b340a2b3127ee8e8849bb4366bd1254f8d))


### Bug Fixes

* Avoid getting column details from other tables ([#137](https://github.com/googleapis/go-gorm-spanner/issues/137)) ([0aac7e5](https://github.com/googleapis/go-gorm-spanner/commit/0aac7e5daf311d9783b536dbffde93de6a47f67a))

## [1.4.0](https://github.com/googleapis/go-gorm-spanner/compare/v1.3.0...v1.4.0) (2024-10-21)


### Features

* INSERT OR UPDATE ([#28](https://github.com/googleapis/go-gorm-spanner/issues/28)) ([df84b30](https://github.com/googleapis/go-gorm-spanner/commit/df84b306affc215a268dbddbc1f3af4ce0fb7e55))

## [1.3.0](https://github.com/googleapis/go-gorm-spanner/compare/v1.2.2...v1.3.0) (2024-08-23)


### Features

* Support migrator.GetIndexes ([#112](https://github.com/googleapis/go-gorm-spanner/issues/112)) ([08fa9fa](https://github.com/googleapis/go-gorm-spanner/commit/08fa9fa01f3f8db2737d38a1deba395d48e61524)), refs [#69](https://github.com/googleapis/go-gorm-spanner/issues/69)

## [1.2.2](https://github.com/googleapis/go-gorm-spanner/compare/v1.2.1...v1.2.2) (2024-06-03)


### Bug Fixes

* **deps:** Update google.golang.org/genproto digest to 5315273 ([#91](https://github.com/googleapis/go-gorm-spanner/issues/91)) ([81fb3d8](https://github.com/googleapis/go-gorm-spanner/commit/81fb3d86ed35e9c434f1bc6a0bb627dd3c6723d4))
* **deps:** Update module cloud.google.com/go to v0.114.0 ([#87](https://github.com/googleapis/go-gorm-spanner/issues/87)) ([5ab230d](https://github.com/googleapis/go-gorm-spanner/commit/5ab230d32f45d1bdb6038ebac26583d16d20f19f))
* **deps:** Update module cloud.google.com/go/longrunning to v0.5.7 ([#83](https://github.com/googleapis/go-gorm-spanner/issues/83)) ([7379858](https://github.com/googleapis/go-gorm-spanner/commit/7379858d7c968be44edfde6a7fd410f0983f9ad8))
* **deps:** Update module cloud.google.com/go/spanner to v1.63.0 ([#85](https://github.com/googleapis/go-gorm-spanner/issues/85)) ([55051a4](https://github.com/googleapis/go-gorm-spanner/commit/55051a4f967b3f227d4338e8a6537bfa4a7e9042))
* **deps:** Update module github.com/docker/docker to v26.1.3+incompatible ([#80](https://github.com/googleapis/go-gorm-spanner/issues/80)) ([a1dc3a7](https://github.com/googleapis/go-gorm-spanner/commit/a1dc3a79647002137f3acb77661a041d81d34f75))
* **deps:** Update module github.com/googleapis/go-gorm-spanner to v1.2.1 ([#76](https://github.com/googleapis/go-gorm-spanner/issues/76)) ([9ef0ef0](https://github.com/googleapis/go-gorm-spanner/commit/9ef0ef0b54f51ba3e42a2c898c7ed90cd875b3c0))
* **deps:** Update module github.com/googleapis/go-sql-spanner to v1.3.1 ([#77](https://github.com/googleapis/go-gorm-spanner/issues/77)) ([720aaf7](https://github.com/googleapis/go-gorm-spanner/commit/720aaf7db6e823a24b58eacefe8e499f22835a20))
* **deps:** Update module github.com/googleapis/go-sql-spanner to v1.4.0 ([#98](https://github.com/googleapis/go-gorm-spanner/issues/98)) ([735d275](https://github.com/googleapis/go-gorm-spanner/commit/735d275add5f6cfba76a84523f2d2d87e21ce31f))
* **deps:** Update module github.com/shopspring/decimal to v1.4.0 ([#86](https://github.com/googleapis/go-gorm-spanner/issues/86)) ([8585951](https://github.com/googleapis/go-gorm-spanner/commit/8585951eb744b6761b6d5568ace429a85e391275))
* **deps:** Update module google.golang.org/api to v0.182.0 ([#88](https://github.com/googleapis/go-gorm-spanner/issues/88)) ([e4cb401](https://github.com/googleapis/go-gorm-spanner/commit/e4cb401573af42cefa7bdc2ac759cf19a0a5a2e8))
* **deps:** Update module google.golang.org/grpc to v1.64.0 ([#89](https://github.com/googleapis/go-gorm-spanner/issues/89)) ([fa899c8](https://github.com/googleapis/go-gorm-spanner/commit/fa899c841b4979db98273dbe62794ca727d07e53))
* **deps:** Update module google.golang.org/protobuf to v1.34.1 ([#90](https://github.com/googleapis/go-gorm-spanner/issues/90)) ([1395b27](https://github.com/googleapis/go-gorm-spanner/commit/1395b2778a46e5f1c4616b3d8a09eab155722b6f))
* **deps:** Update module gorm.io/gorm to v1.25.10 ([#79](https://github.com/googleapis/go-gorm-spanner/issues/79)) ([3bc56b8](https://github.com/googleapis/go-gorm-spanner/commit/3bc56b84f54dc1aaff68f8941e4c5323bf544e4c))

## [1.2.1](https://github.com/googleapis/go-gorm-spanner/compare/v1.2.0...v1.2.1) (2024-04-20)


### Bug Fixes

* **deps:** Update google.golang.org/genproto digest to 8c6c420 ([#67](https://github.com/googleapis/go-gorm-spanner/issues/67)) ([367ab93](https://github.com/googleapis/go-gorm-spanner/commit/367ab9390310a662ed975c73fcbc1b73a5ccdb80))
* **deps:** Update google.golang.org/genproto digest to c3f9821 ([#59](https://github.com/googleapis/go-gorm-spanner/issues/59)) ([682f128](https://github.com/googleapis/go-gorm-spanner/commit/682f128db2063ff0176b5e9620c2e2cd3c43dca6))
* **deps:** Update module cloud.google.com/go to v0.112.2 ([#60](https://github.com/googleapis/go-gorm-spanner/issues/60)) ([04944ab](https://github.com/googleapis/go-gorm-spanner/commit/04944ab35bc860ead24d697551dac2f143e62917))
* **deps:** Update module github.com/docker/docker to v26 ([#64](https://github.com/googleapis/go-gorm-spanner/issues/64)) ([7edc78a](https://github.com/googleapis/go-gorm-spanner/commit/7edc78a3b3de8698fa871b625a400ad3f36ccff3))
* **deps:** Update module github.com/googleapis/go-gorm-spanner to v1 ([#65](https://github.com/googleapis/go-gorm-spanner/issues/65)) ([e024a54](https://github.com/googleapis/go-gorm-spanner/commit/e024a54e2439b764a4ccd927aa4e8b4b6b2ba132))
* **deps:** Update module google.golang.org/api to v0.172.0 ([#62](https://github.com/googleapis/go-gorm-spanner/issues/62)) ([e005a71](https://github.com/googleapis/go-gorm-spanner/commit/e005a71ee7db99d146ccee31ef960fd7512abf19))
* **deps:** Update module google.golang.org/grpc to v1.63.0 ([#63](https://github.com/googleapis/go-gorm-spanner/issues/63)) ([79fec61](https://github.com/googleapis/go-gorm-spanner/commit/79fec61955d18226a9387e22f72a83670c2f9534))
* **deps:** Update module gorm.io/gorm to v1.25.9 ([#61](https://github.com/googleapis/go-gorm-spanner/issues/61)) ([4606bf1](https://github.com/googleapis/go-gorm-spanner/commit/4606bf180729fb88b388f9ce0e08f2c3943b9ee7))

## [1.2.0](https://github.com/googleapis/go-gorm-spanner/compare/v1.1.0...v1.2.0) (2024-03-25)


### Features

* Add support for float32 ([#54](https://github.com/googleapis/go-gorm-spanner/issues/54)) ([7f30933](https://github.com/googleapis/go-gorm-spanner/commit/7f3093362687658ba50ad8fd19d9c363d932f4cf))


### Bug Fixes

* **deps:** Update google.golang.org/genproto digest to 6e1732d ([#51](https://github.com/googleapis/go-gorm-spanner/issues/51)) ([ce2a60e](https://github.com/googleapis/go-gorm-spanner/commit/ce2a60eedd77a7145be3d10fa665795d87a3a483))
* **deps:** Update google.golang.org/genproto digest to 94a12d6 ([#55](https://github.com/googleapis/go-gorm-spanner/issues/55)) ([82faa60](https://github.com/googleapis/go-gorm-spanner/commit/82faa60205d7428c7007c82d940753d87d8b2a0a))
* **deps:** Update google.golang.org/genproto digest to b0ce06b ([#33](https://github.com/googleapis/go-gorm-spanner/issues/33)) ([fcecf30](https://github.com/googleapis/go-gorm-spanner/commit/fcecf306c5754d6dafcbcda12027dc73f817fcb3))
* **deps:** Update google.golang.org/genproto digest to c811ad7 ([#40](https://github.com/googleapis/go-gorm-spanner/issues/40)) ([550e590](https://github.com/googleapis/go-gorm-spanner/commit/550e5905a6c0ba78253c0be39528385ef5596f08))
* **deps:** Update module cloud.google.com/go to v0.112.1 ([#41](https://github.com/googleapis/go-gorm-spanner/issues/41)) ([abc779e](https://github.com/googleapis/go-gorm-spanner/commit/abc779eaf6dd51539a929f302a4f105717d950c2))
* **deps:** Update module cloud.google.com/go/longrunning to v0.5.6 ([#52](https://github.com/googleapis/go-gorm-spanner/issues/52)) ([4230aac](https://github.com/googleapis/go-gorm-spanner/commit/4230aac0ce07a16e3b23ea443d3f2e44d1b5f55d))
* **deps:** Update module cloud.google.com/go/spanner to v1.57.0 ([#38](https://github.com/googleapis/go-gorm-spanner/issues/38)) ([dc07c18](https://github.com/googleapis/go-gorm-spanner/commit/dc07c18a672cdae74e7dbc36725023bd3a9a134e))
* **deps:** Update module cloud.google.com/go/spanner to v1.59.0 ([#45](https://github.com/googleapis/go-gorm-spanner/issues/45)) ([beadaeb](https://github.com/googleapis/go-gorm-spanner/commit/beadaeb25e1cd65b2185900f6b05fe7a7586e9a2))
* **deps:** Update module cloud.google.com/go/spanner to v1.60.0 ([#57](https://github.com/googleapis/go-gorm-spanner/issues/57)) ([cc431b8](https://github.com/googleapis/go-gorm-spanner/commit/cc431b80b998e05a233a435c666e0d6e11e5d765))
* **deps:** Update module github.com/docker/docker to v24.0.9+incompatible ([#34](https://github.com/googleapis/go-gorm-spanner/issues/34)) ([14a5b21](https://github.com/googleapis/go-gorm-spanner/commit/14a5b214676c7b0584462e48689e160dfaecf7f3))
* **deps:** Update module github.com/docker/go-connections to v0.5.0 ([#36](https://github.com/googleapis/go-gorm-spanner/issues/36)) ([0b2f6ff](https://github.com/googleapis/go-gorm-spanner/commit/0b2f6ff10ff03ed2b003e8fcea4ef83edd1eba77))
* **deps:** Update module github.com/googleapis/go-sql-spanner to v1.3.0 ([#58](https://github.com/googleapis/go-gorm-spanner/issues/58)) ([e36d37a](https://github.com/googleapis/go-gorm-spanner/commit/e36d37abd151346e80f51858021896c953b96ea9))
* **deps:** Update module github.com/stretchr/testify to v1.9.0 ([#42](https://github.com/googleapis/go-gorm-spanner/issues/42)) ([e9062a3](https://github.com/googleapis/go-gorm-spanner/commit/e9062a36f9f476299e271f13578356829474df46))
* **deps:** Update module google.golang.org/api to v0.169.0 ([#43](https://github.com/googleapis/go-gorm-spanner/issues/43)) ([8870a7f](https://github.com/googleapis/go-gorm-spanner/commit/8870a7f122fbc8335a993e4292eb6ee7dc2636e3))
* **deps:** Update module google.golang.org/grpc to v1.62.0 ([#37](https://github.com/googleapis/go-gorm-spanner/issues/37)) ([6ef1a41](https://github.com/googleapis/go-gorm-spanner/commit/6ef1a41423438562026e5e819606225c225f1016))
* **deps:** Update module google.golang.org/grpc to v1.62.1 ([#44](https://github.com/googleapis/go-gorm-spanner/issues/44)) ([4ba1696](https://github.com/googleapis/go-gorm-spanner/commit/4ba1696045fb88bd400655b672e607e93a4389d3))
* **deps:** Update module gorm.io/gorm to v1.25.7 ([#35](https://github.com/googleapis/go-gorm-spanner/issues/35)) ([cd7de7b](https://github.com/googleapis/go-gorm-spanner/commit/cd7de7bcb09bf54c38d76bd17471f65fede6ab0f))
* **deps:** Update module gorm.io/gorm to v1.25.8 ([#56](https://github.com/googleapis/go-gorm-spanner/issues/56)) ([65a6533](https://github.com/googleapis/go-gorm-spanner/commit/65a6533e554536e4d011295c2205ff9ac69862a3))

## [1.1.0](https://github.com/googleapis/go-gorm-spanner/compare/v1.0.0...v1.1.0) (2024-02-06)


### Features

* Commit timestamp fields ([#32](https://github.com/googleapis/go-gorm-spanner/issues/32)) ([aef6dfa](https://github.com/googleapis/go-gorm-spanner/commit/aef6dfaacc938287b7b2b2eb9c1ef36565967e2a))
* Support AutoMigrate for modifying existing tables ([#27](https://github.com/googleapis/go-gorm-spanner/issues/27)) ([cb7163b](https://github.com/googleapis/go-gorm-spanner/commit/cb7163b05a6bbfee022de63d5b09f98ea0f75830))


### Bug Fixes

* **deps:** Update github.com/googleapis/go-gorm-spanner digest to cb7163b ([#29](https://github.com/googleapis/go-gorm-spanner/issues/29)) ([1e345fe](https://github.com/googleapis/go-gorm-spanner/commit/1e345fed705fca89a55c07acc9d06c39fac55962))
* **deps:** Update github.com/googleapis/go-gorm-spanner digest to e5c0b83 ([#11](https://github.com/googleapis/go-gorm-spanner/issues/11)) ([dde97ac](https://github.com/googleapis/go-gorm-spanner/commit/dde97ac4a11b3ca1ca1ad7307a658952314cde70))
* **deps:** Update github.com/googleapis/go-sql-spanner digest to 4aa18f6 ([#12](https://github.com/googleapis/go-gorm-spanner/issues/12)) ([22da32d](https://github.com/googleapis/go-gorm-spanner/commit/22da32dc2fe901066b4b767dc11d34dd64339249))
* **deps:** Update google.golang.org/genproto digest to 1f4bbc5 ([#14](https://github.com/googleapis/go-gorm-spanner/issues/14)) ([0b9d283](https://github.com/googleapis/go-gorm-spanner/commit/0b9d283967c4d76298a3f588d5526f751ec62cb1))
* **deps:** Update module cloud.google.com/go to v0.112.0 ([#15](https://github.com/googleapis/go-gorm-spanner/issues/15)) ([3d24efc](https://github.com/googleapis/go-gorm-spanner/commit/3d24efce75fe9cfbe22375680673c0f2d0c0a957))
* **deps:** Update module cloud.google.com/go/longrunning to v0.5.5 ([#16](https://github.com/googleapis/go-gorm-spanner/issues/16)) ([4b1c0a7](https://github.com/googleapis/go-gorm-spanner/commit/4b1c0a7ca33ca0bed04379991073975b29fe22e3))
* **deps:** Update module google.golang.org/api to v0.161.0 ([#17](https://github.com/googleapis/go-gorm-spanner/issues/17)) ([6469d03](https://github.com/googleapis/go-gorm-spanner/commit/6469d03a2180920eed5e49c011b2d3b8488caeaa))

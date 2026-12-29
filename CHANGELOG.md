# Changelog

## [1.7.1](https://github.com/mynaparrot/plugnmeet-protocol/compare/v1.7.0...v1.7.1) (2026-12-29)


### Bug Fixes

* added template features proto ([6979644](https://github.com/mynaparrot/plugnmeet-protocol/commit/6979644b1e32efe4d3fb169429d5ed598f622e5b))

## [1.7.0](https://github.com/mynaparrot/plugnmeet-protocol/compare/v1.6.3...v1.7.0) (2026-12-21)


### Features

* 1-on-1 AI agent ([#351](https://github.com/mynaparrot/plugnmeet-protocol/issues/351)) ([576dec0](https://github.com/mynaparrot/plugnmeet-protocol/commit/576dec0662bbae2361c671c40714c3d349f76e62))
* add shared connections package for database and Redis ([bd72d12](https://github.com/mynaparrot/plugnmeet-protocol/commit/bd72d12a00c68ed425604d6d7c32fa3015ca7f5a))
* **countdown-timer:** host-controlled meeting countdown timer ([#341](https://github.com/mynaparrot/plugnmeet-protocol/issues/341)) ([0a3bbb0](https://github.com/mynaparrot/plugnmeet-protocol/commit/0a3bbb0b3f83111866bec1ef4741dd6938d86d1c))
* moved hook implementation with initialize ([b90e503](https://github.com/mynaparrot/plugnmeet-protocol/commit/b90e50361c8c2cb30061111763b75887f1287737))
* **polls:** add text-answer poll fields and result types ([#343](https://github.com/mynaparrot/plugnmeet-protocol/issues/343)) ([aa000c3](https://github.com/mynaparrot/plugnmeet-protocol/commit/aa000c3b22179e8a872966ffd4591065bf379ade))


### Bug Fixes

* added config nil checker ([9ec306b](https://github.com/mynaparrot/plugnmeet-protocol/commit/9ec306bdd182f45c94180ebfea35faeee70822f6))
* added detail agent continuation summary ([e3ada58](https://github.com/mynaparrot/plugnmeet-protocol/commit/e3ada58a606cfaf1c8574169d34b861d9188fae5))
* added few helper methods ([0773a3f](https://github.com/mynaparrot/plugnmeet-protocol/commit/0773a3f898aaea81f35ba578b0024a62c06cb7d4))
* added new `REQ_LEAVE_ROOM` event ([642a38d](https://github.com/mynaparrot/plugnmeet-protocol/commit/642a38db837d2b9c63c4b440953ce9a005105706))
* added NotepadExportReq ([fee9838](https://github.com/mynaparrot/plugnmeet-protocol/commit/fee9838277f32b4cdda2f81c2e686c670cba5558))
* added recorder variant store ([d96dd44](https://github.com/mynaparrot/plugnmeet-protocol/commit/d96dd4487b8ea22ecacb0ddcdca496031a0193f7))
* keep knowledge caching TTL longer and don't delete after parent room ended. ([0c87a19](https://github.com/mynaparrot/plugnmeet-protocol/commit/0c87a1943edd3b8924754d52d81167d876ad1374))
* make `mergeRoomFeatures` recursively ([3566f2f](https://github.com/mynaparrot/plugnmeet-protocol/commit/3566f2ffd9412e14e35b968bfa8d513a6142900b))
* removed `gte` as server will take care that ([4435e63](https://github.com/mynaparrot/plugnmeet-protocol/commit/4435e630e61e1a6e0944d2c85f84bd1c64b756ec))
* removed unnecessary fields ([a9d5de4](https://github.com/mynaparrot/plugnmeet-protocol/commit/a9d5de4e8f863042cbf9a9e455f347207b4a901d))
* removed validation logic ([1bcdc2a](https://github.com/mynaparrot/plugnmeet-protocol/commit/1bcdc2a766fc0ca225ed25a53f737db5ef0e0f4f))
* removed validation logic ([3f53ba9](https://github.com/mynaparrot/plugnmeet-protocol/commit/3f53ba93a5d2abd739a6d4c072749cbc7b07523c))
* set `BreakoutRoomMaxCap` correctly with every request ([2b630e9](https://github.com/mynaparrot/plugnmeet-protocol/commit/2b630e9c4728b640c3abcfa4fe31d946ef75193e))

## [1.6.3](https://github.com/mynaparrot/plugnmeet-protocol/compare/v1.6.2...v1.6.3) (2026-10-28)


### Bug Fixes

* added new field ([aa5a0b6](https://github.com/mynaparrot/plugnmeet-protocol/commit/aa5a0b6dfe88a6b62502af13e1c110d1d27f2747))
* added new PollResponsesDetails defination ([daa945e](https://github.com/mynaparrot/plugnmeet-protocol/commit/daa945e0167d85c382507ac7bbdad03bc8ea4531))
* added seperate fields to mark for breakout room ([2debbc3](https://github.com/mynaparrot/plugnmeet-protocol/commit/2debbc32505fa761af071ae6a95f27842655b4cd))
* bump proto + deps ([7233db3](https://github.com/mynaparrot/plugnmeet-protocol/commit/7233db3530435b23e5c00229bc409323b55349d4))
* **deps:** update module github.com/nats-io/nats.go to v1.55.0 ([#340](https://github.com/mynaparrot/plugnmeet-protocol/issues/340)) ([7f539c8](https://github.com/mynaparrot/plugnmeet-protocol/commit/7f539c8040ce82496d86c639fe2802c817271d44))
* **js:** add exports map for proper Node ESM/CJS resolution ([868fc7f](https://github.com/mynaparrot/plugnmeet-protocol/commit/868fc7fc8de71ce967a0e9f3294c7a2728817916))
* **refactor:** migrate project to vite ([549cde8](https://github.com/mynaparrot/plugnmeet-protocol/commit/549cde89c6476239e6e69898dad0de5828cde100))
* **turn:** fallback now requires meaningful, measured evidence that the current connection is struggling, rather than simply waiting for a timer ([65a5b1f](https://github.com/mynaparrot/plugnmeet-protocol/commit/65a5b1f82b738f36f4e46d5ff752facb31e87e1d))

## [1.6.2](https://github.com/mynaparrot/plugnmeet-protocol/compare/v1.6.1...v1.6.2) (2026-09-12)


### Bug Fixes

* added `ChatMeta` definition ([16f3d2a](https://github.com/mynaparrot/plugnmeet-protocol/commit/16f3d2a34745440a5769440e1d9e7d5842e20029))
* migration to `buf-action` ([1b5ea63](https://github.com/mynaparrot/plugnmeet-protocol/commit/1b5ea6383778b702f2180ab9b2a5ab9658b367d6))

## [1.6.1](https://github.com/mynaparrot/plugnmeet-protocol/compare/v1.6.0...v1.6.1) (2026-09-08)


### Bug Fixes

* **breakout-rooms:** added protobuf definations ([#327](https://github.com/mynaparrot/plugnmeet-protocol/issues/327)) ([5e947d4](https://github.com/mynaparrot/plugnmeet-protocol/commit/5e947d495f87f17bbe517e30390ba0008de68d2f))
* **polls:** added protobuf definations ([f57f4e3](https://github.com/mynaparrot/plugnmeet-protocol/commit/f57f4e399dc9772d47069b2b73e931b51efb9445))
* **polls:** added protobuf definitions ([e5af805](https://github.com/mynaparrot/plugnmeet-protocol/commit/e5af8050821fa0cfc1cc5d8ceb8e9032270eae47))
* replaced `proto.Merge` without own `mergeRoomFeatures` ([66ec166](https://github.com/mynaparrot/plugnmeet-protocol/commit/66ec1669abcd2952b11721297867871cc0d57a7d))

## [1.6.0](https://github.com/mynaparrot/plugnmeet-protocol/compare/v1.5.0...v1.6.0) (2026-08-31)


### Features

* add server-first session data store for whiteboard and notepad sync ([3e1793c](https://github.com/mynaparrot/plugnmeet-protocol/commit/3e1793c1a271e29fdcc57322818a9a7e25771763))
* renamed to `SHARED_NOTEPAD` ([cd30ff0](https://github.com/mynaparrot/plugnmeet-protocol/commit/cd30ff05a5e0b37325fe9fff88c81545d2a7ed92))
* replaced `Etherpad` with `BlockNote` ([#321](https://github.com/mynaparrot/plugnmeet-protocol/issues/321)) ([b21400b](https://github.com/mynaparrot/plugnmeet-protocol/commit/b21400b606599de5ac1d5f476909cc236db68ee5))
* **whiteboard:** add `AI Text-to-Diagram` support to the whiteboard ([afa7e27](https://github.com/mynaparrot/plugnmeet-protocol/commit/afa7e271e876c07703405a4cee783cf4f862d12d))


### Bug Fixes

* renamed to match with notepad ([5eede13](https://github.com/mynaparrot/plugnmeet-protocol/commit/5eede13d26f439f39ea95186a370cfb0c5734aa3))

## [1.5.0](https://github.com/mynaparrot/plugnmeet-protocol/compare/v1.4.0...v1.5.0) (2026-08-11)


### Features

* Native Bridge for Hybrid Integration. ([b1e1809](https://github.com/mynaparrot/plugnmeet-protocol/commit/b1e1809432581956cd74cad9693c54dcee2028d7))


### Bug Fixes

* added error message notifier ([6be08cb](https://github.com/mynaparrot/plugnmeet-protocol/commit/6be08cbead2ed587289741e42a295f795cfc1ae7))
* **feat:** new feature nativeBridge ([#316](https://github.com/mynaparrot/plugnmeet-protocol/issues/316)) ([ed382f4](https://github.com/mynaparrot/plugnmeet-protocol/commit/ed382f48e26f806a911f608c3ca83bee283d353b))
* generation script should follow version from go.md ([76296d0](https://github.com/mynaparrot/plugnmeet-protocol/commit/76296d0201841f8dac8eb3dcd71033f363e99c9d))
* use proper `Content-Type` otherwise may blocked by firewall ([8e8f655](https://github.com/mynaparrot/plugnmeet-protocol/commit/8e8f6551c814b01ce36289dcd5e3391b07b65454))

## [1.4.0](https://github.com/mynaparrot/plugnmeet-protocol/compare/v1.3.0...v1.4.0) (2026-07-04)


### Features

* add emoji reaction ([11cd9ec](https://github.com/mynaparrot/plugnmeet-protocol/commit/11cd9ec0de0ccdb4a827e2650e4b1f875227bfd1))
* add emoji reaction ([83751f2](https://github.com/mynaparrot/plugnmeet-protocol/commit/83751f22c05b302b7f5bbe47e2b15de311f231b5))
* add raised_hand_at to UserMetadata ([4b9c36b](https://github.com/mynaparrot/plugnmeet-protocol/commit/4b9c36b8f2b7fff669dffbc77f13f6fd797f850a))
* add raised_hand_at to UserMetadata ([f11dfc3](https://github.com/mynaparrot/plugnmeet-protocol/commit/f11dfc38b9787d3f08d2fea02e26e775d9a231a6))
* storage hook ([1c87725](https://github.com/mynaparrot/plugnmeet-protocol/commit/1c8772501aef86146ddfa880ab14b92e39ba2aa6))
* storage hook ([b47de63](https://github.com/mynaparrot/plugnmeet-protocol/commit/b47de63a6a89d352500b9be4160c05f896f3c324))


### Bug Fixes

* added `Error` field to response with common error message ([a6681c1](https://github.com/mynaparrot/plugnmeet-protocol/commit/a6681c16ee70a3a444747e8ca88c70c840146040))
* added `ShouldCleanup` filed ([6034086](https://github.com/mynaparrot/plugnmeet-protocol/commit/60340864e10109dabcec7949eb627eff93160299))
* added `SourceForCleanup` field ([54a703b](https://github.com/mynaparrot/plugnmeet-protocol/commit/54a703ba7cd5bbfb8b0a5a85239c417d4c9b96c1))
* added option to execute one short comment as well like for `curl`, `wget` ([8b0c139](https://github.com/mynaparrot/plugnmeet-protocol/commit/8b0c139676bd9be69182cb3731f22be359c00649))
* added option to set `LogOutput` ([a3039b0](https://github.com/mynaparrot/plugnmeet-protocol/commit/a3039b095c753377d46bb9d2754ae164c447f59e))
* added recovery counter as well cool-down period of 5s ([6cd6c18](https://github.com/mynaparrot/plugnmeet-protocol/commit/6cd6c1825790eac3f850fa3903f5c6c2a7fe741a))
* changes hooks fields to make universal ([dabb274](https://github.com/mynaparrot/plugnmeet-protocol/commit/dabb2744cf2f1c321ba7ba50e4092ed7de31acc1))
* check the error's nature before recover ([135d330](https://github.com/mynaparrot/plugnmeet-protocol/commit/135d330886b4958a118038f1a3060659f22d35c7))
* extended `DeleteHookData` to delete by `GroupId` ([a08b455](https://github.com/mynaparrot/plugnmeet-protocol/commit/a08b455d221d877fb84c54aa14708e962ab90a6a))
* implemented process manager ([efff9a5](https://github.com/mynaparrot/plugnmeet-protocol/commit/efff9a53e6fe5331b988ee36013b7b8c615fbd3c))
* implemented self recovery if script exit ([2434379](https://github.com/mynaparrot/plugnmeet-protocol/commit/24343792ff71ca312d24f89a0304ad5af4b4d08f))
* logs + order of code ([884bde2](https://github.com/mynaparrot/plugnmeet-protocol/commit/884bde2a76c7a60b61d058080c18b9f300310345))
* moved `raised_hand` to its own `UserRaisedHand` message ([71b87d6](https://github.com/mynaparrot/plugnmeet-protocol/commit/71b87d60fd1271212812bce316c91de3039d7d6e))
* moved hooks related code to proto ([974aa69](https://github.com/mynaparrot/plugnmeet-protocol/commit/974aa69a88a7a574192149e046771681c3c2f4f4))
* new `HookFileType` for `file-group` ([01682c4](https://github.com/mynaparrot/plugnmeet-protocol/commit/01682c4cfc1b98ef3d46668b70a6c23abc200db3))
* possible race condition ([f497a0a](https://github.com/mynaparrot/plugnmeet-protocol/commit/f497a0aff46b49d65a30fe58e08a104fe901d915))
* **refactor:** implemented multi pools hook script ([dc07cad](https://github.com/mynaparrot/plugnmeet-protocol/commit/dc07cad99a54eb2739b0363b664f4301f7ecc32a))
* **refactor:** refactored recovery process in better way ([dde34d2](https://github.com/mynaparrot/plugnmeet-protocol/commit/dde34d23ebc56a45342e9e4b0e137e573f5b59be))
* **refactor:** support for both `long-lived` and `one-shot` commands ([f8c758f](https://github.com/mynaparrot/plugnmeet-protocol/commit/f8c758fb58caebdda78808a53c1a99721f5cd990))
* use `cmd.Wait()` to determine if the process still healthy otherwise recover ([6296f24](https://github.com/mynaparrot/plugnmeet-protocol/commit/6296f247d3a6e3cce39f8e17c59afa16c313b04d))
* use timeout to prevent infinitive hang ([3f9bafc](https://github.com/mynaparrot/plugnmeet-protocol/commit/3f9bafcd9f9f762635e7d0d7a7f0ad55dc45a6a7))

## [1.3.0](https://github.com/mynaparrot/plugnmeet-protocol/compare/v1.2.1...v1.3.0) (2026-05-26)


### Features

* added recorder bot options ([610bafd](https://github.com/mynaparrot/plugnmeet-protocol/commit/610bafdbd16145776ef8495d3bd4ff5d940c1d18))
* added recorder bot options ([4e7dc6a](https://github.com/mynaparrot/plugnmeet-protocol/commit/4e7dc6aae99cd720c2e3894bae15f4429312c8d2))
* **API:** merge recordings API ([1c3db18](https://github.com/mynaparrot/plugnmeet-protocol/commit/1c3db182a535dae5d0e712074c1868b8be35f0a7))
* new API `BroadcastToRoom` ([0748d0a](https://github.com/mynaparrot/plugnmeet-protocol/commit/0748d0a44d33ec212dab3a062324b01cdb07cabd))


### Bug Fixes

* add last dir path with filename ([e364a8b](https://github.com/mynaparrot/plugnmeet-protocol/commit/e364a8b521fbf063319bf43eb475fd97aa2dba9e))
* added better logs ([8eba50b](https://github.com/mynaparrot/plugnmeet-protocol/commit/8eba50bb0231b325cfab5d306b8258f2d03091fb))
* added fields for CPU ([87fa483](https://github.com/mynaparrot/plugnmeet-protocol/commit/87fa4831118758aa4a08f4758b580f621bbabc48))
* added new option max_preloaded_wb_file_size ([f2fdd32](https://github.com/mynaparrot/plugnmeet-protocol/commit/f2fdd32400a651497e33e8c60819e5269dd3528f))
* added option ([e72444d](https://github.com/mynaparrot/plugnmeet-protocol/commit/e72444dfabd851ee708c8a3923631f55053e3610))
* added option `fallback_timer_duration` ([20a8917](https://github.com/mynaparrot/plugnmeet-protocol/commit/20a8917641ffd0453ee0bbd82833dfaa593c149c))
* added pong ([cc85685](https://github.com/mynaparrot/plugnmeet-protocol/commit/cc856852dad1cbcee6a1d9cb0b1b73f38d53fa42))
* added seperate subject for system_core_worker ([85b2b90](https://github.com/mynaparrot/plugnmeet-protocol/commit/85b2b900f7498a1726daf3b54ad53459427fec58))
* added StatusCode ([1fcae9b](https://github.com/mynaparrot/plugnmeet-protocol/commit/1fcae9b9441ed8f4603be5a07c7c4173a6eb15de))
* backed previous value will delete upcoming releases ([53b9c95](https://github.com/mynaparrot/plugnmeet-protocol/commit/53b9c95206b6d6ed725a33d9495cce09b8d854c0))
* bump dependencies ([e79fb34](https://github.com/mynaparrot/plugnmeet-protocol/commit/e79fb34c4d362aa1717676a6c81b6fa0ccaa0b0d))
* bump proto ([53593ce](https://github.com/mynaparrot/plugnmeet-protocol/commit/53593ce87dbec0e941ad7fec152a00f773742d01))
* deps update ([adcf6ca](https://github.com/mynaparrot/plugnmeet-protocol/commit/adcf6ca1c8b9b3090b790dd5f6593b61f5ef782a))
* **deps:** update module github.com/gofiber/fiber/v2 to v3 ([9f877fb](https://github.com/mynaparrot/plugnmeet-protocol/commit/9f877fbe384cf8d49f2e0924c92ccf2121110647))
* **deps:** update module github.com/gofiber/fiber/v2 to v3 ([e4648f4](https://github.com/mynaparrot/plugnmeet-protocol/commit/e4648f43dbccf5d5bce3b58601f95d45479e23dc))
* **deps:** update module github.com/nats-io/nkeys to v0.4.15 ([0afa376](https://github.com/mynaparrot/plugnmeet-protocol/commit/0afa3765f02a8959e220b6d3ffc70a5befa27504))
* **deps:** update module github.com/nats-io/nkeys to v0.4.15 ([4c099b7](https://github.com/mynaparrot/plugnmeet-protocol/commit/4c099b78a5474357745e2ea06a35abeb7298bf33))
* **feat:** option to configure custom turn servers ([aa92a14](https://github.com/mynaparrot/plugnmeet-protocol/commit/aa92a14682e42a0cf0056456136f914ca4b2a92d))
* initializing values better way ([7c2478e](https://github.com/mynaparrot/plugnmeet-protocol/commit/7c2478e2b0cc84e110acc1c95b38231906c7bfd6))
* invalid value was passing ([fdc9f2a](https://github.com/mynaparrot/plugnmeet-protocol/commit/fdc9f2a232816f54973e2c631de655c0c0184b4d))
* moved to_user_id to root ([c77d7dd](https://github.com/mynaparrot/plugnmeet-protocol/commit/c77d7dd7d3d7b058d6bf4ddf5c059ebf960b4a25))
* option fallback_on_flapping ([00d728e](https://github.com/mynaparrot/plugnmeet-protocol/commit/00d728e4f564f3662978ac3d78ae99cef38a0914))
* option to deliver private messages ([3727f9a](https://github.com/mynaparrot/plugnmeet-protocol/commit/3727f9a7d80e5e60eb47f3c6be74765be476240d))
* removed detracted code ([fbed9ac](https://github.com/mynaparrot/plugnmeet-protocol/commit/fbed9ac5168f2d207cef12aaf4cd5cb8f759e676))
* renamed to proper format ([b41181f](https://github.com/mynaparrot/plugnmeet-protocol/commit/b41181f39b4bf10b8447f106f36ed2fd74b420f7))
* separate default values + clean up ([11c8f0a](https://github.com/mynaparrot/plugnmeet-protocol/commit/11c8f0a9ef770d618e13fffbc6e3e73b77ba45fe))
* update `NkeyOptionFromSeedText` to handle raw key better way ([8f375e8](https://github.com/mynaparrot/plugnmeet-protocol/commit/8f375e8ff2152ecd6ce0c9493bd7101cab8775ff))
* updated to support roomId as well ([3bedcbb](https://github.com/mynaparrot/plugnmeet-protocol/commit/3bedcbbabb6dba324efcb4fc99a37c214cf50fc1))
* upgrade to fiber v3 ([aee556b](https://github.com/mynaparrot/plugnmeet-protocol/commit/aee556bb5bb4dc3211e98b32dbb224c824df5cfc))
* use workerpool library ([e4cdbb1](https://github.com/mynaparrot/plugnmeet-protocol/commit/e4cdbb15b0fc90ea71050dc958d7be658e513a11))

## [1.2.1](https://github.com/mynaparrot/plugnmeet-protocol/compare/v1.2.0...v1.2.1) (2026-01-29)


### Bug Fixes

* added option `room_stream_name` and chat `REQ/RES` ([4d9b163](https://github.com/mynaparrot/plugnmeet-protocol/commit/4d9b163b3453e732b2e61648bbe7a72760d5cceb))
* added recorder's KV fields helper methods ([9b2c18e](https://github.com/mynaparrot/plugnmeet-protocol/commit/9b2c18eded4ebfd0b60bb102a17fb4f931e01aac))
* bump deps ([37912d4](https://github.com/mynaparrot/plugnmeet-protocol/commit/37912d49fb59a6519bb999fcfdea61680df67a4d))
* cleaning up ([43b2532](https://github.com/mynaparrot/plugnmeet-protocol/commit/43b2532ad657d00aa1e6104806c47c122eb21f0c))
* moved RecorderInfo as well ([708ae46](https://github.com/mynaparrot/plugnmeet-protocol/commit/708ae46235cf570c4cb74cfadddae20a52c8f831))
* open to req/res `ONLINE_USERS_LIST` ([1a95c77](https://github.com/mynaparrot/plugnmeet-protocol/commit/1a95c77fe733dabd35ce9faba4457554b78f5830))
* remove deprecated code ([9cf10b8](https://github.com/mynaparrot/plugnmeet-protocol/commit/9cf10b8a2e99f19ea7357dbe90cb313ce4050058))

## [1.2.0](https://github.com/mynaparrot/plugnmeet-protocol/compare/v1.1.0...v1.2.0) (2026-01-20)


### Features

* SIP dial in ([6c061ac](https://github.com/mynaparrot/plugnmeet-protocol/commit/6c061acaedbf51d32d9574450170a69035640366))
* SIP dial in ([2d3e813](https://github.com/mynaparrot/plugnmeet-protocol/commit/2d3e813d137c4c02449133c7a34b3669710fe2c0))


### Bug Fixes

* added option to set CDN url for static_assets_path ([76e31ac](https://github.com/mynaparrot/plugnmeet-protocol/commit/76e31acd1766564f6b26fc726c4936bdaa2eca04))
* clean up and remove old code ([24c95d8](https://github.com/mynaparrot/plugnmeet-protocol/commit/24c95d801b9681bc4f3990e700dfe3a61606f8b9))
* replace BBB `%%CONFNAME%%` with correct value ([70ce32e](https://github.com/mynaparrot/plugnmeet-protocol/commit/70ce32e460f824eec1a849c7aa312e58451b40e6))

## [1.1.0](https://github.com/mynaparrot/plugnmeet-protocol/compare/v2.0.1...v1.1.0) (2025-12-19)


### ⚠ BREAKING CHANGES

* **refactor:** changed extra_data to map
* breaking changes in new UI + API

### Features

* ability to download transcription in vtt format ([78c9792](https://github.com/mynaparrot/plugnmeet-protocol/commit/78c9792661e10b501c919f9ed2cb5e892674273b))
* breaking changes in new UI + API ([61f2438](https://github.com/mynaparrot/plugnmeet-protocol/commit/61f24386fdcef5fdd9ca362eb14dd555ecd729a1))
* estimated cost calculation ([6005a95](https://github.com/mynaparrot/plugnmeet-protocol/commit/6005a95cec05d4d03fdd52a4d20fe26047781b18))
* Insights framework ([72f9bb2](https://github.com/mynaparrot/plugnmeet-protocol/commit/72f9bb2e6f53fde9473da7aca99cb4decdf017eb))
* recording metadata ([a30a92d](https://github.com/mynaparrot/plugnmeet-protocol/commit/a30a92d5516ffb69203ed73d21e5109d87ac7b35))
* **refactor:** changed extra_data to map ([7ae4269](https://github.com/mynaparrot/plugnmeet-protocol/commit/7ae42698395b9825a32810075b9e0b04de96cd44))
* use bufbuild ([73eee1f](https://github.com/mynaparrot/plugnmeet-protocol/commit/73eee1f2c3390296d53db48ac2cfb8013e7e8207))
* use bufbuild ([62fc477](https://github.com/mynaparrot/plugnmeet-protocol/commit/62fc477565b4cc452b8234b4e1078d831a8f6481))


### Bug Fixes

* add more clear log ([ab0334d](https://github.com/mynaparrot/plugnmeet-protocol/commit/ab0334d7c9f5918f232406ee450ef5830a46dbeb))
* add protobuf as peerDependencies ([3b0898d](https://github.com/mynaparrot/plugnmeet-protocol/commit/3b0898d1b07bab416119545f2652204668d78f0c))
* added ([25df533](https://github.com/mynaparrot/plugnmeet-protocol/commit/25df5338ea6ae66720ed3cce26599cd7a580f12f))
* added missing GetClientFilesRes ([1d48e85](https://github.com/mynaparrot/plugnmeet-protocol/commit/1d48e852101975227f5d841a51d7f9e7a1da44c5))
* added new option WHITEBOARD_RESET ([54aa849](https://github.com/mynaparrot/plugnmeet-protocol/commit/54aa849c30b71d026c6b59faec5234dc33e8b617))
* added option `UPDATE_CURRENT_OFFICE_FILE_PAGES` ([0cc3f3e](https://github.com/mynaparrot/plugnmeet-protocol/commit/0cc3f3e8a71fcba997d505caa5cdd7575d3560ab))
* added option for ([0ac59f0](https://github.com/mynaparrot/plugnmeet-protocol/commit/0ac59f0d63b58c6b5c5c22795a892bfca550a83b))
* added option for requesting media server info ([c84d04b](https://github.com/mynaparrot/plugnmeet-protocol/commit/c84d04b6a00e5811fcf108ee86b1f7262efd940c))
* added option to push notification for breakout room ([0ec4e0f](https://github.com/mynaparrot/plugnmeet-protocol/commit/0ec4e0fd75a5926c4ef4e30742986731afd394a6))
* backward compatibility ([d22c9a2](https://github.com/mynaparrot/plugnmeet-protocol/commit/d22c9a2a723b05352764f86b9a06b8e4dbbcfdaa))
* bump dep ([dcfa2ca](https://github.com/mynaparrot/plugnmeet-protocol/commit/dcfa2ca40cd116709f780ed3f376009626f05fd5))
* bump dependencies ([bdd943b](https://github.com/mynaparrot/plugnmeet-protocol/commit/bdd943ba3391f9200215e77e78c96abd5ad95fc4))
* bump proto ([500cfc9](https://github.com/mynaparrot/plugnmeet-protocol/commit/500cfc9c9f7564e3123e548f41cd1b233c2b08ff))
* change the way to verify token ([7f7257b](https://github.com/mynaparrot/plugnmeet-protocol/commit/7f7257bf8befbe13d96a045153a96f58107af078))
* **ci:** added `release-please-action` ([be14170](https://github.com/mynaparrot/plugnmeet-protocol/commit/be14170f173e0cb24c4c8cde29b2a845dff8c6d4))
* **ci:** bump beta version ([16b85f9](https://github.com/mynaparrot/plugnmeet-protocol/commit/16b85f945a216cd38b693ffe7e8bbef3d31a19a2))
* **ci:** calculate beta version based on next version ([9402b78](https://github.com/mynaparrot/plugnmeet-protocol/commit/9402b78373ef22be80302050f217d9c282802b1f))
* **ci:** missed to add steps ([37ffed4](https://github.com/mynaparrot/plugnmeet-protocol/commit/37ffed44b00836a37da8a8eb2bf01c01e0d48eac))
* **ci:** release a beta version on each commit ([7e36c97](https://github.com/mynaparrot/plugnmeet-protocol/commit/7e36c9795372cf5a3a591e168a2125ca91da1f12))
* **ci:** removed rebase again ([aa60bba](https://github.com/mynaparrot/plugnmeet-protocol/commit/aa60bba6b1eb0c88d321346c323ed012cbf6887c))
* **ci:** To rebase again ([26be5fd](https://github.com/mynaparrot/plugnmeet-protocol/commit/26be5fde5463ffd6c07bcf69c9c7622f1a6163d1))
* **ci:** use `npm version` ([242cfa7](https://github.com/mynaparrot/plugnmeet-protocol/commit/242cfa72d44995689d2321e19f1f8050afdafc4e))
* **ci:** version path ([4c1784a](https://github.com/mynaparrot/plugnmeet-protocol/commit/4c1784aa7a5da2a85210acfac798ab07d1b46167))
* deps update ([d5b80c3](https://github.com/mynaparrot/plugnmeet-protocol/commit/d5b80c3c6dc07fb94cb595ea68024768f9861fcd))
* deps update ([08045dd](https://github.com/mynaparrot/plugnmeet-protocol/commit/08045ddd7d96f4a01ee4018d5ebb52388cb1f643))
* deps update ([d0a19df](https://github.com/mynaparrot/plugnmeet-protocol/commit/d0a19dfcebe9316eeacdb729b372de58d4d96856))
* deps update ([da7567c](https://github.com/mynaparrot/plugnmeet-protocol/commit/da7567c7a69bfa3bc21e4bff77a0772a2185edf1))
* deps update ([4add58e](https://github.com/mynaparrot/plugnmeet-protocol/commit/4add58ee5ea28ac98263284e14f778730ef5e3e4))
* deps update ([f35a2ed](https://github.com/mynaparrot/plugnmeet-protocol/commit/f35a2ed762609aaac5ae4079f7275fe86b7547da))
* deps update ([ed82bac](https://github.com/mynaparrot/plugnmeet-protocol/commit/ed82bac7ab8d6e768f8c8c8c3d5a96d1f852f7a4))
* deps update + recording variant added ([87a743c](https://github.com/mynaparrot/plugnmeet-protocol/commit/87a743caef45e27e2ec37097a7f94ba1c06c0e54))
* deps upgrade ([bef681c](https://github.com/mynaparrot/plugnmeet-protocol/commit/bef681cc4d4e3860a92e6bff0f575edcb48bb9f1))
* **deps:** bump `buf.build/bufbuild/es:v2.2.3` ([d227f95](https://github.com/mynaparrot/plugnmeet-protocol/commit/d227f95993b7c5720c80d71d4dafc45ebfbb7009))
* **deps:** deps update ([30edd95](https://github.com/mynaparrot/plugnmeet-protocol/commit/30edd95bd4f5adb708ef90a1bddbbad36c63b168))
* **deps:** update dependency @bufbuild/protobuf to v2.2.5 ([627b388](https://github.com/mynaparrot/plugnmeet-protocol/commit/627b388b7f64c84d43f6460f5e59a1ca84ab24db))
* **deps:** update dependency @bufbuild/protobuf to v2.2.5 ([0f7b41a](https://github.com/mynaparrot/plugnmeet-protocol/commit/0f7b41a1077a5ea510175e2ba13738e5f95695b1))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.33.0-20240401165935-b983156c5e99.1 ([c65f049](https://github.com/mynaparrot/plugnmeet-protocol/commit/c65f04954759d94f645d8f577a88e2eb520ffb70))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.34.0-20240401165935-b983156c5e99.1 ([59661a5](https://github.com/mynaparrot/plugnmeet-protocol/commit/59661a576409de983ed9a391384f40b05271a581))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.34.0-20240401165935-b983156c5e99.1 ([bd13071](https://github.com/mynaparrot/plugnmeet-protocol/commit/bd130717c14db3e93662750fc10f08880bf16a57))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.34.1-20240401165935-b983156c5e99.1 ([cd62e7e](https://github.com/mynaparrot/plugnmeet-protocol/commit/cd62e7e4c9aa9a3ca916803cfbb8806ee2f9398f))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.34.1-20240401165935-b983156c5e99.1 ([a838b57](https://github.com/mynaparrot/plugnmeet-protocol/commit/a838b57169041fdf97236ff2d1f6cd97659e8aaa))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.34.1-20240508200655-46a4cf4ba109.1 ([8415fab](https://github.com/mynaparrot/plugnmeet-protocol/commit/8415fab73c2491ab67d051fed2896a76bc924068))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.34.1-20240508200655-46a4cf4ba109.1 ([f871034](https://github.com/mynaparrot/plugnmeet-protocol/commit/f871034e89db19da42806d68d31007b761b35f23))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.34.2-20240508200655-46a4cf4ba109.2 ([28623c5](https://github.com/mynaparrot/plugnmeet-protocol/commit/28623c5d4f67cc89aecfdcd1d5bc09db50e05eb2))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.34.2-20240508200655-46a4cf4ba109.2 ([e1abf99](https://github.com/mynaparrot/plugnmeet-protocol/commit/e1abf990a6a29282ae46c6cdbf3ad131a2f2d533))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.34.2-20240717164558-a6c49f84cc0f.2 ([4ed1608](https://github.com/mynaparrot/plugnmeet-protocol/commit/4ed1608d4214658fdcfe00faf8d7d73c7747b02a))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.34.2-20240717164558-a6c49f84cc0f.2 ([35db1a2](https://github.com/mynaparrot/plugnmeet-protocol/commit/35db1a2f847c1fee8d377a0c0062f1c8d13585c7))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.36.1-20241127180247-a33202765966.1 ([42fa2a1](https://github.com/mynaparrot/plugnmeet-protocol/commit/42fa2a19f0e278df2de220775f65ea70ed37a69c))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.36.1-20241127180247-a33202765966.1 ([b760f47](https://github.com/mynaparrot/plugnmeet-protocol/commit/b760f4783ece235b52938333091e6c1a9cbc2128))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.36.11-20251209175733-2a1774d88802.1 ([f203552](https://github.com/mynaparrot/plugnmeet-protocol/commit/f2035528080b2311f8e3e06de84e78ddd5de8d5b))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.36.11-20251209175733-2a1774d88802.1 ([47436ce](https://github.com/mynaparrot/plugnmeet-protocol/commit/47436cea5a05a918f21962121b81c6e6ce602e7a))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.36.3-20241127180247-a33202765966.1 ([d22c420](https://github.com/mynaparrot/plugnmeet-protocol/commit/d22c42056127e20b2a21cb00d7828f75674e31f3))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.36.3-20241127180247-a33202765966.1 ([52c8bbf](https://github.com/mynaparrot/plugnmeet-protocol/commit/52c8bbfac1bd393594f7dc2edc76c484b9e9be23))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.36.4-20241127180247-a33202765966.1 ([eb068f4](https://github.com/mynaparrot/plugnmeet-protocol/commit/eb068f42f14c35fd1d7f1495f1ebcce9b2062a68))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.36.4-20241127180247-a33202765966.1 ([40852df](https://github.com/mynaparrot/plugnmeet-protocol/commit/40852dfe73ee2b23934808cbeebda96dba83c472))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.36.4-20250130201111-63bb56e20495.1 ([39b6abf](https://github.com/mynaparrot/plugnmeet-protocol/commit/39b6abfa49c6975c4488c3d5e1736eba540eb0e8))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.36.4-20250130201111-63bb56e20495.1 ([52dfdef](https://github.com/mynaparrot/plugnmeet-protocol/commit/52dfdef1d515443e4e7eb29cc47c96388b163e5a))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.36.5-20250219170025-d39267d9df8f.1 ([2358381](https://github.com/mynaparrot/plugnmeet-protocol/commit/23583819ab27dfdd6ee1326dbe808ef224abd61f))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.36.5-20250219170025-d39267d9df8f.1 ([8b9c6b3](https://github.com/mynaparrot/plugnmeet-protocol/commit/8b9c6b391306f11ec5c735899b85750b8b6c8d4a))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.36.6-20250307204501-0409229c3780.1 ([8d3bea5](https://github.com/mynaparrot/plugnmeet-protocol/commit/8d3bea572c9646f9467e95cc89d8581b87242970))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.36.6-20250307204501-0409229c3780.1 ([b1b66db](https://github.com/mynaparrot/plugnmeet-protocol/commit/b1b66db1e089a27f0a1d50f0b60d27313f519ad3))
* **deps:** update module github.com/go-jose/go-jose/v3 to v4 ([77d4bca](https://github.com/mynaparrot/plugnmeet-protocol/commit/77d4bca622500c9d0ef9b1898a39af5bff8861ae))
* **deps:** update module github.com/go-jose/go-jose/v3 to v4 ([0b7b506](https://github.com/mynaparrot/plugnmeet-protocol/commit/0b7b506ae4eef1f41deb9639340bf6cff8e93772))
* **deps:** update module github.com/go-jose/go-jose/v3 to v4 ([b37a3f6](https://github.com/mynaparrot/plugnmeet-protocol/commit/b37a3f6b73b8c50c33df8058c6924f4328519586))
* **deps:** update module github.com/go-jose/go-jose/v4 to v4.0.2 ([feec5e9](https://github.com/mynaparrot/plugnmeet-protocol/commit/feec5e9b31b7ad5f937c02641cdf56e8edf75f47))
* **deps:** update module github.com/go-jose/go-jose/v4 to v4.0.2 ([9768141](https://github.com/mynaparrot/plugnmeet-protocol/commit/9768141854c91d1ef65ddd6c9057ff76b135ef40))
* **deps:** update module github.com/go-jose/go-jose/v4 to v4.0.3 ([067ec2d](https://github.com/mynaparrot/plugnmeet-protocol/commit/067ec2d3640a018e70f5969446953f883e85d963))
* **deps:** update module github.com/go-jose/go-jose/v4 to v4.0.3 ([1fe873f](https://github.com/mynaparrot/plugnmeet-protocol/commit/1fe873f3407175405f235b273c4ad183e975dca9))
* **deps:** update module github.com/go-jose/go-jose/v4 to v4.0.4 ([76539e3](https://github.com/mynaparrot/plugnmeet-protocol/commit/76539e3c239c41b03c1d5f9ce68175b571a68113))
* **deps:** update module github.com/go-jose/go-jose/v4 to v4.0.4 ([439e09a](https://github.com/mynaparrot/plugnmeet-protocol/commit/439e09aa977fb146edb9a343807f0175fd80e2f4))
* **deps:** update module github.com/go-jose/go-jose/v4 to v4.0.5 ([2881d00](https://github.com/mynaparrot/plugnmeet-protocol/commit/2881d000afc7031a4b73e455c9720a133e7eb504))
* **deps:** update module github.com/go-jose/go-jose/v4 to v4.0.5 ([c810273](https://github.com/mynaparrot/plugnmeet-protocol/commit/c8102731a6140208b0d00ee27fb78a0fcb277de2))
* **deps:** update module github.com/go-jose/go-jose/v4 to v4.1.0 ([016526e](https://github.com/mynaparrot/plugnmeet-protocol/commit/016526e260d5cc374ade6bcce0000777eb0cd5ca))
* **deps:** update module github.com/go-jose/go-jose/v4 to v4.1.0 ([da7351c](https://github.com/mynaparrot/plugnmeet-protocol/commit/da7351c4f75497f7bc07f622b8774289f1aad774))
* **deps:** update module github.com/gofiber/fiber/v2 to v2.52.5 ([438bba1](https://github.com/mynaparrot/plugnmeet-protocol/commit/438bba1ddd8611e729174c256ee98b6df3d02939))
* **deps:** update module github.com/gofiber/fiber/v2 to v2.52.5 ([993989b](https://github.com/mynaparrot/plugnmeet-protocol/commit/993989b0c101ee66633255bd1c7b012e29521a0d))
* **deps:** update module github.com/gofiber/fiber/v2 to v2.52.6 ([75ec8ab](https://github.com/mynaparrot/plugnmeet-protocol/commit/75ec8abc08d434c8231f0389179b936b41179e17))
* **deps:** update module github.com/gofiber/fiber/v2 to v2.52.6 ([23140fd](https://github.com/mynaparrot/plugnmeet-protocol/commit/23140fd74b803d62b90e9dcfc2b6daaf03150133))
* **deps:** update module github.com/hashicorp/go-retryablehttp to v0.7.6 ([304155e](https://github.com/mynaparrot/plugnmeet-protocol/commit/304155e97aa482602d1c6166bc36c59c508c0182))
* **deps:** update module github.com/hashicorp/go-retryablehttp to v0.7.6 ([debfd81](https://github.com/mynaparrot/plugnmeet-protocol/commit/debfd8112d81ca7e855e72d57882d0d751500500))
* **deps:** update module github.com/hashicorp/go-retryablehttp to v0.7.7 ([0819e83](https://github.com/mynaparrot/plugnmeet-protocol/commit/0819e83cb8db7792bee9a947ca1a7f51d52b27c3))
* **deps:** update module github.com/hashicorp/go-retryablehttp to v0.7.7 ([d7813b4](https://github.com/mynaparrot/plugnmeet-protocol/commit/d7813b413a3f907309c64e0e1e51e075ace823d7))
* **deps:** update module github.com/livekit/protocol to v1.12.0 ([96cea3f](https://github.com/mynaparrot/plugnmeet-protocol/commit/96cea3fc9d14bb7618ef322c9f95c259d432a3a6))
* **deps:** update module github.com/livekit/protocol to v1.12.0 ([9223166](https://github.com/mynaparrot/plugnmeet-protocol/commit/9223166fccf51be1d598a787f044d525bf1186cf))
* **deps:** update module github.com/livekit/protocol to v1.15.0 ([8502f4e](https://github.com/mynaparrot/plugnmeet-protocol/commit/8502f4e67f083812f1fdff978c72a0852e5aa677))
* **deps:** update module github.com/livekit/protocol to v1.15.0 ([3aff06a](https://github.com/mynaparrot/plugnmeet-protocol/commit/3aff06ac70a6ba267e23ee3a66c6645f6fa08faa))
* **deps:** update module github.com/livekit/protocol to v1.16.0 ([b542c3f](https://github.com/mynaparrot/plugnmeet-protocol/commit/b542c3f97e6d239638156faaaf56c81e72c06dee))
* **deps:** update module github.com/livekit/protocol to v1.16.0 ([f090a44](https://github.com/mynaparrot/plugnmeet-protocol/commit/f090a441dcfc3928efcd0b91cba397d86d532aa2))
* **deps:** update module github.com/livekit/protocol to v1.19.0 ([5a79e5a](https://github.com/mynaparrot/plugnmeet-protocol/commit/5a79e5a4040f84c1b0ff7feefcd4cfd5b12abe30))
* **deps:** update module github.com/livekit/protocol to v1.19.0 ([6774f7d](https://github.com/mynaparrot/plugnmeet-protocol/commit/6774f7d3e3a1c6a969a643b61b7136eca44f7dfc))
* **deps:** update module github.com/livekit/protocol to v1.19.1 ([5f7afa8](https://github.com/mynaparrot/plugnmeet-protocol/commit/5f7afa85f1845df3f1239dbdc70f44c476886428))
* **deps:** update module github.com/livekit/protocol to v1.19.1 ([6a57017](https://github.com/mynaparrot/plugnmeet-protocol/commit/6a5701746b08aa0281f3056b2f34262e52a8a3f1))
* **deps:** update module github.com/livekit/protocol to v1.30.0 ([2fa6e98](https://github.com/mynaparrot/plugnmeet-protocol/commit/2fa6e9892ae0f45dfbbcc2c3fae41226d6600b8f))
* **deps:** update module github.com/livekit/protocol to v1.30.0 ([0b9a908](https://github.com/mynaparrot/plugnmeet-protocol/commit/0b9a908a1be09c72ca2c7fd55be688d4207adaf8))
* **deps:** update module github.com/livekit/protocol to v1.31.0 ([2a3249a](https://github.com/mynaparrot/plugnmeet-protocol/commit/2a3249a39c43a02d1d891b472d970b2261eddaa8))
* **deps:** update module github.com/livekit/protocol to v1.31.0 ([a2380d1](https://github.com/mynaparrot/plugnmeet-protocol/commit/a2380d1faebc90aaea4c3969abd92dc0e4ca0e7f))
* **deps:** update module github.com/livekit/protocol to v1.32.1 ([70354a5](https://github.com/mynaparrot/plugnmeet-protocol/commit/70354a5586b5e164819909681f919b264efae39a))
* **deps:** update module github.com/livekit/protocol to v1.32.1 ([3fcbc9e](https://github.com/mynaparrot/plugnmeet-protocol/commit/3fcbc9e6293db2bb1c5201fbf129c955bfa60ec7))
* **deps:** update module github.com/livekit/protocol to v1.33.0 ([64f2c7d](https://github.com/mynaparrot/plugnmeet-protocol/commit/64f2c7d1868c853717c691d79e106349e6bafceb))
* **deps:** update module github.com/livekit/protocol to v1.33.0 ([8489bee](https://github.com/mynaparrot/plugnmeet-protocol/commit/8489bee27bc69c7e1c2c2986c99e7dd3e0960a4a))
* **deps:** update module github.com/livekit/protocol to v1.34.0 ([95ad32c](https://github.com/mynaparrot/plugnmeet-protocol/commit/95ad32c9365a7ee4a88a3975e25a20f106c8ad70))
* **deps:** update module github.com/livekit/protocol to v1.34.0 ([da05d11](https://github.com/mynaparrot/plugnmeet-protocol/commit/da05d1134edaa3c62ff1e73ca76b2724f9841d3f))
* **deps:** update module github.com/livekit/protocol to v1.36.1 ([cacad2d](https://github.com/mynaparrot/plugnmeet-protocol/commit/cacad2db8bf239c421b86f52c747be499287919c))
* **deps:** update module github.com/livekit/protocol to v1.36.1 ([cde46c6](https://github.com/mynaparrot/plugnmeet-protocol/commit/cde46c604656d8ed5920531776ca4d81f5224194))
* **deps:** update module github.com/nats-io/nats.go to v1.39.1 ([aca00fb](https://github.com/mynaparrot/plugnmeet-protocol/commit/aca00fbce51203bc54e21850b099187ec700ff9b))
* **deps:** update module github.com/nats-io/nats.go to v1.39.1 ([3f290bd](https://github.com/mynaparrot/plugnmeet-protocol/commit/3f290bd7e1e4974b64779cd5f81ec980e993c6d4))
* **deps:** update module github.com/nats-io/nats.go to v1.40.1 ([72a1b8d](https://github.com/mynaparrot/plugnmeet-protocol/commit/72a1b8de12fdcce81dbb182af38cd69cf4ebe43a))
* **deps:** update module github.com/nats-io/nats.go to v1.40.1 ([20acc84](https://github.com/mynaparrot/plugnmeet-protocol/commit/20acc84aa575afc09ca9fd58d5d7c33258a787fb))
* **deps:** update module github.com/nats-io/nats.go to v1.41.1 ([8935d8c](https://github.com/mynaparrot/plugnmeet-protocol/commit/8935d8cdcfeef004a54de18e2467ea830281c3c3))
* **deps:** update module github.com/nats-io/nats.go to v1.41.1 ([3817231](https://github.com/mynaparrot/plugnmeet-protocol/commit/38172318de45af0e7f0bc687d98d6cc46d923c17))
* **deps:** update module github.com/nats-io/nats.go to v1.48.0 ([c963bc5](https://github.com/mynaparrot/plugnmeet-protocol/commit/c963bc57dc1a42676c53210bc104ea295592592a))
* **deps:** update module github.com/nats-io/nats.go to v1.48.0 ([5961ba8](https://github.com/mynaparrot/plugnmeet-protocol/commit/5961ba8ff32793ffacbf5f2095aaaf8a1608f925))
* **deps:** update module github.com/redis/go-redis/v9 to v9.5.2 ([a63427e](https://github.com/mynaparrot/plugnmeet-protocol/commit/a63427e568f6ad4c062d47507a6f6577f59434eb))
* **deps:** update module github.com/redis/go-redis/v9 to v9.5.2 ([cd7600e](https://github.com/mynaparrot/plugnmeet-protocol/commit/cd7600e144d4b6acbf45a74de8db39887bbde2c2))
* **deps:** update module github.com/redis/go-redis/v9 to v9.5.3 ([eed083b](https://github.com/mynaparrot/plugnmeet-protocol/commit/eed083bb0c7bbeeab17b07edafa4e9aafd933206))
* **deps:** update module github.com/redis/go-redis/v9 to v9.5.3 ([5306355](https://github.com/mynaparrot/plugnmeet-protocol/commit/5306355f56c0ff4cc4e582301e6400caa215e61d))
* **deps:** update module github.com/redis/go-redis/v9 to v9.5.4 ([7809433](https://github.com/mynaparrot/plugnmeet-protocol/commit/7809433461629d75a17cd45284747452c2c77e66))
* **deps:** update module github.com/redis/go-redis/v9 to v9.5.4 ([08c6630](https://github.com/mynaparrot/plugnmeet-protocol/commit/08c6630ae14fde35a593b13cf5230c5ad18f4875))
* **deps:** update module github.com/redis/go-redis/v9 to v9.6.0 ([225c77f](https://github.com/mynaparrot/plugnmeet-protocol/commit/225c77fece9a9e2ed80ca4fb545650b10ac8dc64))
* **deps:** update module github.com/redis/go-redis/v9 to v9.6.0 ([2dbbbde](https://github.com/mynaparrot/plugnmeet-protocol/commit/2dbbbde6b08d2002af0cfc5d62ac1cee489fa19f))
* **deps:** update module github.com/redis/go-redis/v9 to v9.6.1 ([7d8fa7c](https://github.com/mynaparrot/plugnmeet-protocol/commit/7d8fa7cb684d2b5767752d33676bb692f8bbc3bd))
* **deps:** update module github.com/redis/go-redis/v9 to v9.6.1 ([b2c632e](https://github.com/mynaparrot/plugnmeet-protocol/commit/b2c632e2648191505a7ef6582eb1cddb22b70ae6))
* **deps:** update module google.golang.org/protobuf to v1.34.0 ([fa75e12](https://github.com/mynaparrot/plugnmeet-protocol/commit/fa75e123417ea6ca34b612892ab0a92ae9e69e29))
* **deps:** update module google.golang.org/protobuf to v1.34.0 ([db2a4b7](https://github.com/mynaparrot/plugnmeet-protocol/commit/db2a4b766fecaaea936295b43e46cafdbdcb8562))
* **deps:** update module google.golang.org/protobuf to v1.34.1 ([a030e8f](https://github.com/mynaparrot/plugnmeet-protocol/commit/a030e8f1c9f762e6c54dcadaa6b54f0efc915fc2))
* **deps:** update module google.golang.org/protobuf to v1.34.1 ([cb662e3](https://github.com/mynaparrot/plugnmeet-protocol/commit/cb662e3bc5d124aba7145493ed0a6fa7d73ee23c))
* error with `protovalidate-go` ([ed58ee2](https://github.com/mynaparrot/plugnmeet-protocol/commit/ed58ee210fde51c318e1887ff13ff0a2bd635f20))
* gen again ([32cb4a3](https://github.com/mynaparrot/plugnmeet-protocol/commit/32cb4a39dc8daff4e88f7400eefdad7d30daf730))
* **improve:** improve webhook notifier to handle each room's request ([aa8f4d0](https://github.com/mynaparrot/plugnmeet-protocol/commit/aa8f4d0e87ae749e17bc3a3963411dd268dcfb01))
* missed to update version prefix ([92a6f94](https://github.com/mynaparrot/plugnmeet-protocol/commit/92a6f94abd1394aed4945b3790ad1c80dfc95da0))
* moved  to proto ([919a988](https://github.com/mynaparrot/plugnmeet-protocol/commit/919a9885cad1527efea091799c87e181a469797b))
* moved logging in proto to share with recorder ([0fc8660](https://github.com/mynaparrot/plugnmeet-protocol/commit/0fc866004f8ed59dab93d08600748adfac12d497))
* moved poll option to own features option ([70c0690](https://github.com/mynaparrot/plugnmeet-protocol/commit/70c06901e143dabfd1192835e84e8f5c1b730c2d))
* moved upload file req/res + room file def ([f3a000b](https://github.com/mynaparrot/plugnmeet-protocol/commit/f3a000bfefb56e252f0948009e70b7d828b0cab3))
* OIDC ID token ([fc6dcd8](https://github.com/mynaparrot/plugnmeet-protocol/commit/fc6dcd8bc130a72b7e23d8333d4ec42e1ca844eb))
* option to share user connection status ([c33a27c](https://github.com/mynaparrot/plugnmeet-protocol/commit/c33a27cfc29324c161a8dd729a2a18a80a22e7b3))
* option to upload base64 data ([e7bb8d0](https://github.com/mynaparrot/plugnmeet-protocol/commit/e7bb8d02490157d8db15ce65ed5e10254399984c))
* update BBB metadata to match with new format ([24f1fde](https://github.com/mynaparrot/plugnmeet-protocol/commit/24f1fde94caf84549c375eaf01f2c621527c361a))
* update protobuf ([9d88de2](https://github.com/mynaparrot/plugnmeet-protocol/commit/9d88de2f48736423fb5cbd4b70bc4d30ae997f6d))
* update protobuf ([5639acc](https://github.com/mynaparrot/plugnmeet-protocol/commit/5639accc3ae09e891dc08f95d78b35c7b1e15eb6))
* use the same pattern ([adba734](https://github.com/mynaparrot/plugnmeet-protocol/commit/adba734ac858e743ebd0ab0870ba0c6cf9c48d2e))
* version ([e687a2a](https://github.com/mynaparrot/plugnmeet-protocol/commit/e687a2afa249c8f5e65a47e988219925b9403b89))
* version ([4829365](https://github.com/mynaparrot/plugnmeet-protocol/commit/482936520c3b2217daff6fe0d84287bdce37bf18))

## [1.0.15](https://github.com/mynaparrot/plugnmeet-protocol/compare/v1.0.14...v1.0.15) (2025-04-01)


### Bug Fixes

* deps update ([4add58e](https://github.com/mynaparrot/plugnmeet-protocol/commit/4add58ee5ea28ac98263284e14f778730ef5e3e4))
* deps update ([f35a2ed](https://github.com/mynaparrot/plugnmeet-protocol/commit/f35a2ed762609aaac5ae4079f7275fe86b7547da))
* **deps:** update dependency @bufbuild/protobuf to v2.2.5 ([627b388](https://github.com/mynaparrot/plugnmeet-protocol/commit/627b388b7f64c84d43f6460f5e59a1ca84ab24db))
* **deps:** update dependency @bufbuild/protobuf to v2.2.5 ([0f7b41a](https://github.com/mynaparrot/plugnmeet-protocol/commit/0f7b41a1077a5ea510175e2ba13738e5f95695b1))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.36.6-20250307204501-0409229c3780.1 ([8d3bea5](https://github.com/mynaparrot/plugnmeet-protocol/commit/8d3bea572c9646f9467e95cc89d8581b87242970))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.36.6-20250307204501-0409229c3780.1 ([b1b66db](https://github.com/mynaparrot/plugnmeet-protocol/commit/b1b66db1e089a27f0a1d50f0b60d27313f519ad3))
* **deps:** update module github.com/livekit/protocol to v1.36.1 ([cacad2d](https://github.com/mynaparrot/plugnmeet-protocol/commit/cacad2db8bf239c421b86f52c747be499287919c))
* **deps:** update module github.com/livekit/protocol to v1.36.1 ([cde46c6](https://github.com/mynaparrot/plugnmeet-protocol/commit/cde46c604656d8ed5920531776ca4d81f5224194))
* **deps:** update module github.com/nats-io/nats.go to v1.40.1 ([72a1b8d](https://github.com/mynaparrot/plugnmeet-protocol/commit/72a1b8de12fdcce81dbb182af38cd69cf4ebe43a))
* **deps:** update module github.com/nats-io/nats.go to v1.40.1 ([20acc84](https://github.com/mynaparrot/plugnmeet-protocol/commit/20acc84aa575afc09ca9fd58d5d7c33258a787fb))

## [1.0.14](https://github.com/mynaparrot/plugnmeet-protocol/compare/v1.0.13...v1.0.14) (2025-03-07)


### Bug Fixes

* added option for ([0ac59f0](https://github.com/mynaparrot/plugnmeet-protocol/commit/0ac59f0d63b58c6b5c5c22795a892bfca550a83b))
* bump dep ([dcfa2ca](https://github.com/mynaparrot/plugnmeet-protocol/commit/dcfa2ca40cd116709f780ed3f376009626f05fd5))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.36.5-20250219170025-d39267d9df8f.1 ([2358381](https://github.com/mynaparrot/plugnmeet-protocol/commit/23583819ab27dfdd6ee1326dbe808ef224abd61f))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.36.5-20250219170025-d39267d9df8f.1 ([8b9c6b3](https://github.com/mynaparrot/plugnmeet-protocol/commit/8b9c6b391306f11ec5c735899b85750b8b6c8d4a))
* **deps:** update module github.com/go-jose/go-jose/v4 to v4.0.5 ([2881d00](https://github.com/mynaparrot/plugnmeet-protocol/commit/2881d000afc7031a4b73e455c9720a133e7eb504))
* **deps:** update module github.com/go-jose/go-jose/v4 to v4.0.5 ([c810273](https://github.com/mynaparrot/plugnmeet-protocol/commit/c8102731a6140208b0d00ee27fb78a0fcb277de2))
* **deps:** update module github.com/livekit/protocol to v1.34.0 ([95ad32c](https://github.com/mynaparrot/plugnmeet-protocol/commit/95ad32c9365a7ee4a88a3975e25a20f106c8ad70))
* **deps:** update module github.com/livekit/protocol to v1.34.0 ([da05d11](https://github.com/mynaparrot/plugnmeet-protocol/commit/da05d1134edaa3c62ff1e73ca76b2724f9841d3f))
* **deps:** update module github.com/nats-io/nats.go to v1.39.1 ([aca00fb](https://github.com/mynaparrot/plugnmeet-protocol/commit/aca00fbce51203bc54e21850b099187ec700ff9b))
* **deps:** update module github.com/nats-io/nats.go to v1.39.1 ([3f290bd](https://github.com/mynaparrot/plugnmeet-protocol/commit/3f290bd7e1e4974b64779cd5f81ec980e993c6d4))

## [1.0.13](https://github.com/mynaparrot/plugnmeet-protocol/compare/v1.0.12...v1.0.13) (2025-02-18)


### Bug Fixes

* moved  to proto ([919a988](https://github.com/mynaparrot/plugnmeet-protocol/commit/919a9885cad1527efea091799c87e181a469797b))

## [1.0.12](https://github.com/mynaparrot/plugnmeet-protocol/compare/v1.0.11...v1.0.12) (2025-02-12)


### Bug Fixes

* error with `protovalidate-go` ([ed58ee2](https://github.com/mynaparrot/plugnmeet-protocol/commit/ed58ee210fde51c318e1887ff13ff0a2bd635f20))

## [1.0.11](https://github.com/mynaparrot/plugnmeet-protocol/compare/v1.0.10...v1.0.11) (2025-02-01)


### Bug Fixes

* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.36.4-20241127180247-a33202765966.1 ([40852df](https://github.com/mynaparrot/plugnmeet-protocol/commit/40852dfe73ee2b23934808cbeebda96dba83c472))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.36.4-20250130201111-63bb56e20495.1 ([52dfdef](https://github.com/mynaparrot/plugnmeet-protocol/commit/52dfdef1d515443e4e7eb29cc47c96388b163e5a))
* **deps:** update module github.com/livekit/protocol to v1.32.1 ([3fcbc9e](https://github.com/mynaparrot/plugnmeet-protocol/commit/3fcbc9e6293db2bb1c5201fbf129c955bfa60ec7))

## [1.0.10](https://github.com/mynaparrot/plugnmeet-protocol/compare/v1.0.9...v1.0.10) (2025-01-18)


### Bug Fixes

* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.36.3-20241127180247-a33202765966.1 ([52c8bbf](https://github.com/mynaparrot/plugnmeet-protocol/commit/52c8bbfac1bd393594f7dc2edc76c484b9e9be23))
* **deps:** update module github.com/livekit/protocol to v1.31.0 ([a2380d1](https://github.com/mynaparrot/plugnmeet-protocol/commit/a2380d1faebc90aaea4c3969abd92dc0e4ca0e7f))
* gen again ([32cb4a3](https://github.com/mynaparrot/plugnmeet-protocol/commit/32cb4a39dc8daff4e88f7400eefdad7d30daf730))

## [1.0.10](https://github.com/mynaparrot/plugnmeet-protocol/compare/v1.0.9...v1.0.10) (2025-01-18)


### Bug Fixes

* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.36.3-20241127180247-a33202765966.1 ([52c8bbf](https://github.com/mynaparrot/plugnmeet-protocol/commit/52c8bbfac1bd393594f7dc2edc76c484b9e9be23))
* **deps:** update module github.com/livekit/protocol to v1.31.0 ([a2380d1](https://github.com/mynaparrot/plugnmeet-protocol/commit/a2380d1faebc90aaea4c3969abd92dc0e4ca0e7f))

## [1.0.9](https://github.com/mynaparrot/plugnmeet-protocol/compare/v1.0.8...v1.0.9) (2025-01-03)


### Bug Fixes

* **ci:** bump beta version ([16b85f9](https://github.com/mynaparrot/plugnmeet-protocol/commit/16b85f945a216cd38b693ffe7e8bbef3d31a19a2))
* **ci:** calculate beta version based on next version ([9402b78](https://github.com/mynaparrot/plugnmeet-protocol/commit/9402b78373ef22be80302050f217d9c282802b1f))
* **ci:** release a beta version on each commit ([7e36c97](https://github.com/mynaparrot/plugnmeet-protocol/commit/7e36c9795372cf5a3a591e168a2125ca91da1f12))
* **ci:** removed rebase again ([aa60bba](https://github.com/mynaparrot/plugnmeet-protocol/commit/aa60bba6b1eb0c88d321346c323ed012cbf6887c))
* **ci:** To rebase again ([26be5fd](https://github.com/mynaparrot/plugnmeet-protocol/commit/26be5fde5463ffd6c07bcf69c9c7622f1a6163d1))
* **ci:** use `npm version` ([242cfa7](https://github.com/mynaparrot/plugnmeet-protocol/commit/242cfa72d44995689d2321e19f1f8050afdafc4e))
* deps update ([ed82bac](https://github.com/mynaparrot/plugnmeet-protocol/commit/ed82bac7ab8d6e768f8c8c8c3d5a96d1f852f7a4))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.36.1-20241127180247-a33202765966.1 ([b760f47](https://github.com/mynaparrot/plugnmeet-protocol/commit/b760f4783ece235b52938333091e6c1a9cbc2128))
* **deps:** update module github.com/gofiber/fiber/v2 to v2.52.6 ([23140fd](https://github.com/mynaparrot/plugnmeet-protocol/commit/23140fd74b803d62b90e9dcfc2b6daaf03150133))
* **deps:** update module github.com/livekit/protocol to v1.30.0 ([0b9a908](https://github.com/mynaparrot/plugnmeet-protocol/commit/0b9a908a1be09c72ca2c7fd55be688d4207adaf8))

## [1.0.8](https://github.com/mynaparrot/plugnmeet-protocol/compare/v1.0.7...v1.0.8) (2024-12-21)


### Bug Fixes

* **ci:** missed to add steps ([37ffed4](https://github.com/mynaparrot/plugnmeet-protocol/commit/37ffed44b00836a37da8a8eb2bf01c01e0d48eac))
* **ci:** version path ([4c1784a](https://github.com/mynaparrot/plugnmeet-protocol/commit/4c1784aa7a5da2a85210acfac798ab07d1b46167))
* **deps:** bump `buf.build/bufbuild/es:v2.2.3` ([d227f95](https://github.com/mynaparrot/plugnmeet-protocol/commit/d227f95993b7c5720c80d71d4dafc45ebfbb7009))

## [1.0.7](https://github.com/mynaparrot/plugnmeet-protocol/compare/v1.0.7...v1.0.7) (2024-12-21)


### Features

* API recordingInfo ([dff3a41](https://github.com/mynaparrot/plugnmeet-protocol/commit/dff3a41b42629133a406eabaa2ee7b4a0c6519f7))
* auto recording ([836d004](https://github.com/mynaparrot/plugnmeet-protocol/commit/836d00410a6aa2f9a28f895a648ab42d095dcb6a))
* control user webcam to be record ([a175225](https://github.com/mynaparrot/plugnmeet-protocol/commit/a175225507bf2c314bfd4f747e7408bd66706859))
* fetch past rooms ([d435e91](https://github.com/mynaparrot/plugnmeet-protocol/commit/d435e9174224f1f8782551c70fa1a47a1f72d074))
* logout_url ([9069061](https://github.com/mynaparrot/plugnmeet-protocol/commit/9069061b9f26b2511a2549b7eb67e6a30d2fa702))
* use bufbuild ([62fc477](https://github.com/mynaparrot/plugnmeet-protocol/commit/62fc477565b4cc452b8234b4e1078d831a8f6481))


### Bug Fixes

* **ci:** added `release-please-action` ([be14170](https://github.com/mynaparrot/plugnmeet-protocol/commit/be14170f173e0cb24c4c8cde29b2a845dff8c6d4))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.32.0-20231115204500-e097f827e652.1 ([ee3e900](https://github.com/mynaparrot/plugnmeet-protocol/commit/ee3e900a3466d58e0ad123844befdf5d815f7a96))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.32.0-20240221180331-f05a6f4403ce.1 ([61acce0](https://github.com/mynaparrot/plugnmeet-protocol/commit/61acce0c71b4f6991cdf680fa43e26b94c1fe197))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.33.0-20240221180331-f05a6f4403ce.1 ([4243ab5](https://github.com/mynaparrot/plugnmeet-protocol/commit/4243ab5040632ed7f76de1595832b0adfd8ca177))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.33.0-20240401165935-b983156c5e99.1 ([6935002](https://github.com/mynaparrot/plugnmeet-protocol/commit/6935002a1de79c7556c037f07903c0e1d84b18b1))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.34.0-20240401165935-b983156c5e99.1 ([bd13071](https://github.com/mynaparrot/plugnmeet-protocol/commit/bd130717c14db3e93662750fc10f08880bf16a57))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.34.1-20240401165935-b983156c5e99.1 ([a838b57](https://github.com/mynaparrot/plugnmeet-protocol/commit/a838b57169041fdf97236ff2d1f6cd97659e8aaa))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.34.1-20240508200655-46a4cf4ba109.1 ([f871034](https://github.com/mynaparrot/plugnmeet-protocol/commit/f871034e89db19da42806d68d31007b761b35f23))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.34.2-20240508200655-46a4cf4ba109.2 ([e1abf99](https://github.com/mynaparrot/plugnmeet-protocol/commit/e1abf990a6a29282ae46c6cdbf3ad131a2f2d533))
* **deps:** update module buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go to v1.34.2-20240717164558-a6c49f84cc0f.2 ([35db1a2](https://github.com/mynaparrot/plugnmeet-protocol/commit/35db1a2f847c1fee8d377a0c0062f1c8d13585c7))
* **deps:** update module github.com/envoyproxy/protoc-gen-validate to v0.10.1 ([c8d3628](https://github.com/mynaparrot/plugnmeet-protocol/commit/c8d36281534f8cf02e7b97f107c8105cd74e3ebd))
* **deps:** update module github.com/envoyproxy/protoc-gen-validate to v0.9.1 ([eaaf021](https://github.com/mynaparrot/plugnmeet-protocol/commit/eaaf02199552738a462a2a4b33b3dda688a150f5))
* **deps:** update module github.com/envoyproxy/protoc-gen-validate to v1 ([65e86fa](https://github.com/mynaparrot/plugnmeet-protocol/commit/65e86fae7b4947e727bce06d31d65d1aeed7f1d2))
* **deps:** update module github.com/envoyproxy/protoc-gen-validate to v1.0.2 ([a14eb16](https://github.com/mynaparrot/plugnmeet-protocol/commit/a14eb165ce18fd913ae429cc4f7587d0a2c491de))
* **deps:** update module github.com/go-jose/go-jose/v3 to v3.0.1 ([84ea057](https://github.com/mynaparrot/plugnmeet-protocol/commit/84ea057054adfce3db6461baef40c8a782ed603f))
* **deps:** update module github.com/go-jose/go-jose/v3 to v3.0.2 ([597b246](https://github.com/mynaparrot/plugnmeet-protocol/commit/597b24681c44f9ef720bc58e2570798f28dddf8c))
* **deps:** update module github.com/go-jose/go-jose/v3 to v3.0.3 ([d086168](https://github.com/mynaparrot/plugnmeet-protocol/commit/d086168d8f65dd239ea97b1b1944a86e9ea12471))
* **deps:** update module github.com/go-jose/go-jose/v3 to v4 ([0b7b506](https://github.com/mynaparrot/plugnmeet-protocol/commit/0b7b506ae4eef1f41deb9639340bf6cff8e93772))
* **deps:** update module github.com/go-jose/go-jose/v3 to v4 ([8f6fc6b](https://github.com/mynaparrot/plugnmeet-protocol/commit/8f6fc6bcf52839cc7a33ec4507a6d45ca4c818e0))
* **deps:** update module github.com/go-jose/go-jose/v3 to v4 ([e0529b9](https://github.com/mynaparrot/plugnmeet-protocol/commit/e0529b9ce735f6ea62f27e27448aff6a06af9ca4))
* **deps:** update module github.com/go-jose/go-jose/v3 to v4 ([130f6e5](https://github.com/mynaparrot/plugnmeet-protocol/commit/130f6e575806b07f65dc34a5e8468924846d05fa))
* **deps:** update module github.com/go-jose/go-jose/v4 to v4.0.2 ([9768141](https://github.com/mynaparrot/plugnmeet-protocol/commit/9768141854c91d1ef65ddd6c9057ff76b135ef40))
* **deps:** update module github.com/go-jose/go-jose/v4 to v4.0.3 ([1fe873f](https://github.com/mynaparrot/plugnmeet-protocol/commit/1fe873f3407175405f235b273c4ad183e975dca9))
* **deps:** update module github.com/go-jose/go-jose/v4 to v4.0.4 ([439e09a](https://github.com/mynaparrot/plugnmeet-protocol/commit/439e09aa977fb146edb9a343807f0175fd80e2f4))
* **deps:** update module github.com/go-sql-driver/mysql to v1.7.1 ([0be6d15](https://github.com/mynaparrot/plugnmeet-protocol/commit/0be6d152c01f9b7a9b197fbd790e24a8ccd704b8))
* **deps:** update module github.com/go-sql-driver/mysql to v1.8.0 ([b187bf6](https://github.com/mynaparrot/plugnmeet-protocol/commit/b187bf605305c53ee32be2e0639c827bd2aa2cf2))
* **deps:** update module github.com/go-sql-driver/mysql to v1.8.1 ([519432a](https://github.com/mynaparrot/plugnmeet-protocol/commit/519432a81ea54be186b112003a128640d90222a4))
* **deps:** update module github.com/gofiber/fiber/v2 to v2.41.0 ([8a8f63a](https://github.com/mynaparrot/plugnmeet-protocol/commit/8a8f63ac543b57ccc52d54467afca2d9b2226692))
* **deps:** update module github.com/gofiber/fiber/v2 to v2.43.0 ([65d4818](https://github.com/mynaparrot/plugnmeet-protocol/commit/65d48183983b6826b7c5c1f1970d033aa4955e56))
* **deps:** update module github.com/gofiber/fiber/v2 to v2.44.0 ([35449de](https://github.com/mynaparrot/plugnmeet-protocol/commit/35449de5b989bc9a522942e51059af5de20dbe96))
* **deps:** update module github.com/gofiber/fiber/v2 to v2.47.0 ([0ca4cdd](https://github.com/mynaparrot/plugnmeet-protocol/commit/0ca4cddbab30fd878db05428decf5865daa8225f))
* **deps:** update module github.com/gofiber/fiber/v2 to v2.48.0 ([90221d0](https://github.com/mynaparrot/plugnmeet-protocol/commit/90221d074ebda0a8b86c5861546e6173051a1327))
* **deps:** update module github.com/gofiber/fiber/v2 to v2.49.2 ([8e98f88](https://github.com/mynaparrot/plugnmeet-protocol/commit/8e98f8841e2950f79a6e6734e82f867ba006a950))
* **deps:** update module github.com/gofiber/fiber/v2 to v2.50.0 ([5105778](https://github.com/mynaparrot/plugnmeet-protocol/commit/5105778b945546cfdececc3ae646d1c7c47fa85b))
* **deps:** update module github.com/gofiber/fiber/v2 to v2.51.0 ([3d02997](https://github.com/mynaparrot/plugnmeet-protocol/commit/3d02997439879e15c94154a21003d36e80a8303a))
* **deps:** update module github.com/gofiber/fiber/v2 to v2.52.0 ([103e93b](https://github.com/mynaparrot/plugnmeet-protocol/commit/103e93b753fc3de55d4ec0575e7a27a8deeec876))
* **deps:** update module github.com/gofiber/fiber/v2 to v2.52.1 ([fed0ce4](https://github.com/mynaparrot/plugnmeet-protocol/commit/fed0ce4d6bd645b30f46a6925dd98c6148016f7f))
* **deps:** update module github.com/gofiber/fiber/v2 to v2.52.2 ([9fb0fc0](https://github.com/mynaparrot/plugnmeet-protocol/commit/9fb0fc0a82b1f1f311d7f12efd2fa3fa4b35b565))
* **deps:** update module github.com/gofiber/fiber/v2 to v2.52.3 ([a8ce0ba](https://github.com/mynaparrot/plugnmeet-protocol/commit/a8ce0ba531cdbc71cf27f05fc70c34919569a284))
* **deps:** update module github.com/gofiber/fiber/v2 to v2.52.4 ([249e39f](https://github.com/mynaparrot/plugnmeet-protocol/commit/249e39fca3e516e27295beb5da9a0a50793ab9cf))
* **deps:** update module github.com/gofiber/fiber/v2 to v2.52.5 ([993989b](https://github.com/mynaparrot/plugnmeet-protocol/commit/993989b0c101ee66633255bd1c7b012e29521a0d))
* **deps:** update module github.com/google/uuid to v1.6.0 ([531d235](https://github.com/mynaparrot/plugnmeet-protocol/commit/531d2351bf3844b690686847e1a9c5f0c3a33e25))
* **deps:** update module github.com/hashicorp/go-retryablehttp to v0.7.5 ([99a5717](https://github.com/mynaparrot/plugnmeet-protocol/commit/99a571717f374fcca88f8105365c03e2fa6b04c3))
* **deps:** update module github.com/hashicorp/go-retryablehttp to v0.7.6 ([debfd81](https://github.com/mynaparrot/plugnmeet-protocol/commit/debfd8112d81ca7e855e72d57882d0d751500500))
* **deps:** update module github.com/hashicorp/go-retryablehttp to v0.7.7 ([d7813b4](https://github.com/mynaparrot/plugnmeet-protocol/commit/d7813b413a3f907309c64e0e1e51e075ace823d7))
* **deps:** update module github.com/livekit/protocol to v1.11.0 ([daab4e4](https://github.com/mynaparrot/plugnmeet-protocol/commit/daab4e41710d5e7c6bc3d2072533339b7af0036b))
* **deps:** update module github.com/livekit/protocol to v1.12.0 ([9223166](https://github.com/mynaparrot/plugnmeet-protocol/commit/9223166fccf51be1d598a787f044d525bf1186cf))
* **deps:** update module github.com/livekit/protocol to v1.15.0 ([3aff06a](https://github.com/mynaparrot/plugnmeet-protocol/commit/3aff06ac70a6ba267e23ee3a66c6645f6fa08faa))
* **deps:** update module github.com/livekit/protocol to v1.16.0 ([f090a44](https://github.com/mynaparrot/plugnmeet-protocol/commit/f090a441dcfc3928efcd0b91cba397d86d532aa2))
* **deps:** update module github.com/livekit/protocol to v1.19.0 ([6774f7d](https://github.com/mynaparrot/plugnmeet-protocol/commit/6774f7d3e3a1c6a969a643b61b7136eca44f7dfc))
* **deps:** update module github.com/livekit/protocol to v1.19.1 ([6a57017](https://github.com/mynaparrot/plugnmeet-protocol/commit/6a5701746b08aa0281f3056b2f34262e52a8a3f1))
* **deps:** update module github.com/livekit/protocol to v1.3.1 ([203533a](https://github.com/mynaparrot/plugnmeet-protocol/commit/203533a2447ffca7ccbd07b07e20a619d16b63e2))
* **deps:** update module github.com/livekit/protocol to v1.5.0 ([9b8d0d4](https://github.com/mynaparrot/plugnmeet-protocol/commit/9b8d0d45bf268ecc9a14075ca48d36e2f2f76b43))
* **deps:** update module github.com/livekit/protocol to v1.5.1 ([2ac32fa](https://github.com/mynaparrot/plugnmeet-protocol/commit/2ac32fa048d809b1408f26138f46edad42750922))
* **deps:** update module github.com/livekit/protocol to v1.5.10 ([1a6f7c6](https://github.com/mynaparrot/plugnmeet-protocol/commit/1a6f7c6be7c3c0d64e5c40f5fdcd81278654870a))
* **deps:** update module github.com/livekit/protocol to v1.5.5 ([b864636](https://github.com/mynaparrot/plugnmeet-protocol/commit/b864636f5b9dcf0de8ea9443f0275433b3486183))
* **deps:** update module github.com/livekit/protocol to v1.5.8 ([5d06ee3](https://github.com/mynaparrot/plugnmeet-protocol/commit/5d06ee381485f55c0a609a8b28a564de50a0c160))
* **deps:** update module github.com/livekit/protocol to v1.5.9 ([0be0988](https://github.com/mynaparrot/plugnmeet-protocol/commit/0be09886323ce181ceccee28dba15492f0624ea8))
* **deps:** update module github.com/livekit/protocol to v1.6.1 ([995eb8f](https://github.com/mynaparrot/plugnmeet-protocol/commit/995eb8f5d4bc3bf7853dd03a065ae358cd1fe4d0))
* **deps:** update module github.com/livekit/protocol to v1.7.2 ([0f9c714](https://github.com/mynaparrot/plugnmeet-protocol/commit/0f9c7143f6b4752c61d8a8aca195ea38e8a70065))
* **deps:** update module github.com/livekit/protocol to v1.8.0 ([e190138](https://github.com/mynaparrot/plugnmeet-protocol/commit/e1901389a22df035d5893c33cdc9313fd227d491))
* **deps:** update module github.com/livekit/protocol to v1.9.1 ([000d534](https://github.com/mynaparrot/plugnmeet-protocol/commit/000d534e259a81eac0301e1fe945ef8e25b9a2f2))
* **deps:** update module github.com/livekit/protocol to v1.9.3 ([cdc83ce](https://github.com/mynaparrot/plugnmeet-protocol/commit/cdc83ce8ba5da34bf50b30eb3c9b563696578f90))
* **deps:** update module github.com/livekit/protocol to v1.9.4 ([39a4edd](https://github.com/mynaparrot/plugnmeet-protocol/commit/39a4edda6e69a4da2e96dabad68766c0447528e3))
* **deps:** update module github.com/livekit/protocol to v1.9.7 ([ba42529](https://github.com/mynaparrot/plugnmeet-protocol/commit/ba42529d5a1ccc6e0da3f7fb29bfc32ad83a040a))
* **deps:** update module github.com/livekit/protocol to v1.9.9 ([4b62189](https://github.com/mynaparrot/plugnmeet-protocol/commit/4b62189bac46229e2447d6789dca599148101164))
* **deps:** update module github.com/redis/go-redis/v9 to v9.0.3 ([bd4abb1](https://github.com/mynaparrot/plugnmeet-protocol/commit/bd4abb1b8788015ab97038e98cef92b61f688392))
* **deps:** update module github.com/redis/go-redis/v9 to v9.2.1 ([37ec6b5](https://github.com/mynaparrot/plugnmeet-protocol/commit/37ec6b5bb7efb1e3783272a105befe1ddfc3ea83))
* **deps:** update module github.com/redis/go-redis/v9 to v9.3.1 ([758bf6b](https://github.com/mynaparrot/plugnmeet-protocol/commit/758bf6b24be6acb7da6f4b46474ad0e11fff8054))
* **deps:** update module github.com/redis/go-redis/v9 to v9.4.0 ([50302d0](https://github.com/mynaparrot/plugnmeet-protocol/commit/50302d098ec61a0a0a6f3166e6b0a4f22beba3cd))
* **deps:** update module github.com/redis/go-redis/v9 to v9.5.1 ([800f354](https://github.com/mynaparrot/plugnmeet-protocol/commit/800f3546464ff0e64c12393cd1bc77114c0b72d4))
* **deps:** update module github.com/redis/go-redis/v9 to v9.5.2 ([cd7600e](https://github.com/mynaparrot/plugnmeet-protocol/commit/cd7600e144d4b6acbf45a74de8db39887bbde2c2))
* **deps:** update module github.com/redis/go-redis/v9 to v9.5.3 ([5306355](https://github.com/mynaparrot/plugnmeet-protocol/commit/5306355f56c0ff4cc4e582301e6400caa215e61d))
* **deps:** update module github.com/redis/go-redis/v9 to v9.5.4 ([08c6630](https://github.com/mynaparrot/plugnmeet-protocol/commit/08c6630ae14fde35a593b13cf5230c5ad18f4875))
* **deps:** update module github.com/redis/go-redis/v9 to v9.6.0 ([2dbbbde](https://github.com/mynaparrot/plugnmeet-protocol/commit/2dbbbde6b08d2002af0cfc5d62ac1cee489fa19f))
* **deps:** update module github.com/redis/go-redis/v9 to v9.6.1 ([b2c632e](https://github.com/mynaparrot/plugnmeet-protocol/commit/b2c632e2648191505a7ef6582eb1cddb22b70ae6))
* **deps:** update module google.golang.org/protobuf to v1.29.0 ([0a33f2b](https://github.com/mynaparrot/plugnmeet-protocol/commit/0a33f2bd4245e0d0036b9b106938171b76de8c24))
* **deps:** update module google.golang.org/protobuf to v1.30.0 ([d684afd](https://github.com/mynaparrot/plugnmeet-protocol/commit/d684afd22965f0b0a40fed4f44f088a9fbc2cac8))
* **deps:** update module google.golang.org/protobuf to v1.31.0 ([e2d26f7](https://github.com/mynaparrot/plugnmeet-protocol/commit/e2d26f7f9a087ce90e3ff4a77610482b0f135367))
* **deps:** update module google.golang.org/protobuf to v1.32.0 ([d027d45](https://github.com/mynaparrot/plugnmeet-protocol/commit/d027d45be14c5afbeb5b7b16fb4f30102fa4c2e5))
* **deps:** update module google.golang.org/protobuf to v1.34.0 ([db2a4b7](https://github.com/mynaparrot/plugnmeet-protocol/commit/db2a4b766fecaaea936295b43e46cafdbdcb8562))
* **deps:** update module google.golang.org/protobuf to v1.34.1 ([cb662e3](https://github.com/mynaparrot/plugnmeet-protocol/commit/cb662e3bc5d124aba7145493ed0a6fa7d73ee23c))

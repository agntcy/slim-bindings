# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [3.1.0](https://github.com/agntcy/slim-bindings/compare/protoc-slimrpc-plugin-v3.0.1...protoc-slimrpc-plugin-v3.1.0) - 2026-12-01

### Added

- *(slimrpc)* cancel streaming calls the caller abandons ([#178](https://github.com/agntcy/slim-bindings/pull/178))

## [3.0.1](https://github.com/agntcy/slim-bindings/compare/protoc-slimrpc-plugin-v3.0.0...protoc-slimrpc-plugin-v3.0.1) - 2026-10-29

### Fixed

- dco release plz in merge queue ([#156](https://github.com/agntcy/slim-bindings/pull/156))

### Other

- update and fix bindings docs ([#159](https://github.com/agntcy/slim-bindings/pull/159))

## [3.0.0](https://github.com/agntcy/slim-bindings/compare/protoc-slimrpc-plugin-v2.0.2...protoc-slimrpc-plugin-v3.0.0) - 2026-10-13

### Added

- *(slimrpc-compiler)* [**breaking**] target slim-bindings-go/v3 ([#118](https://github.com/agntcy/slim-bindings/pull/118))

## [2.0.2](https://github.com/agntcy/slim-bindings/compare/protoc-slimrpc-plugin-v2.0.1...protoc-slimrpc-plugin-v2.0.2) - 2026-10-02

### Other

- update Cargo.lock dependencies

## [2.0.1](https://github.com/agntcy/slim-bindings/compare/protoc-slimrpc-plugin-v2.0.0...protoc-slimrpc-plugin-v2.0.1) - 2026-08-07

### Fixed

- fix nondeterministic import in python compiler ([#62](https://github.com/agntcy/slim-bindings/pull/62))

## [2.0.0](https://github.com/agntcy/slim-bindings/compare/protoc-slimrpc-plugin-v2.0.0-alpha.4...protoc-slimrpc-plugin-v2.0.0) - 2026-08-05

### Changed

- move to v2.0.0 stable

### Fixed

- *(slimrpc-compiler)* golang and python fixes ([#58](https://github.com/agntcy/slim-bindings/pull/58))

## [2.0.0-alpha.4](https://github.com/agntcy/slim-bindings/compare/protoc-slimrpc-plugin-v1.5.0...protoc-slimrpc-plugin-v2.0.0-alpha.4) - 2026-07-21

### Added

- bump crate version ([#31](https://github.com/agntcy/slim-bindings/pull/31))

### Fixed

- relese please to separete pr ([#33](https://github.com/agntcy/slim-bindings/pull/33))

### Other

- move slim-bindings and slimrpc back to slim core ([#28](https://github.com/agntcy/slim-bindings/pull/28))

## [1.5.0](https://github.com/agntcy/slim-bindings/compare/protoc-slimrpc-plugin-v1.4.1...protoc-slimrpc-plugin-v1.5.0) - 2026-07-13

### Added

- slimrpc support for js/ts bindings ([#22](https://github.com/agntcy/slim-bindings/pull/22))

### Other

- add missing features ([#2](https://github.com/agntcy/slim-bindings/pull/2))

## [1.4.1](https://github.com/agntcy/slim/compare/protoc-slimrpc-plugin-v1.4.0...protoc-slimrpc-plugin-v1.4.1) - 2026-06-03

### Other

- update Cargo.lock dependencies

## [1.4.0](https://github.com/agntcy/slim/compare/protoc-slimrpc-plugin-v1.3.0...protoc-slimrpc-plugin-v1.4.0) - 2026-04-21

### Fixed

- *(bindings/go)* use ChannelInterface and ServerInterface in generated stubs ([#1426](https://github.com/agntcy/slim/pull/1426))

### Other

- prepare 1.4.0 ([#1530](https://github.com/agntcy/slim/pull/1530))

## [1.3.0](https://github.com/agntcy/slim/compare/protoc-slimrpc-plugin-v1.2.0...protoc-slimrpc-plugin-v1.3.0) - 2026-03-31

### Added

- slimrcp multicast examples ([#1346](https://github.com/agntcy/slim/pull/1346))
- Fix dotnet bindings ([#1403](https://github.com/agntcy/slim/pull/1403))
- Add slimrpc support for .NET (C#) ([#1345](https://github.com/agntcy/slim/pull/1345))

## [1.2.0](https://github.com/agntcy/slim/compare/protoc-slimrpc-plugin-v1.1.0...protoc-slimrpc-plugin-v1.2.0) - 2026-03-20

### Added

- java plugin for slimrpc compiler ([#1342](https://github.com/agntcy/slim/pull/1342))

## [1.1.0](https://github.com/agntcy/slim/compare/protoc-slimrpc-plugin-v1.0.2...protoc-slimrpc-plugin-v1.1.0) - 2026-02-27

### Added

- *(slimrpc-compiler)* add types_import/types_alias params to Go plugin ([#1274](https://github.com/agntcy/slim/pull/1274))

### Fixed

- remove finalize keyword from bindings ([#1237](https://github.com/agntcy/slim/pull/1237))

## [1.0.2](https://github.com/agntcy/slim/compare/protoc-slimrpc-plugin-v1.0.1...protoc-slimrpc-plugin-v1.0.2) - 2026-02-13

### Fixed

- *(slimrpc-compiler)* correctly process errors from handlers ([#1229](https://github.com/agntcy/slim/pull/1229))

## [1.0.1](https://github.com/agntcy/slim/compare/protoc-slimrpc-plugin-v1.0.0...protoc-slimrpc-plugin-v1.0.1) - 2026-02-12

### Fixed

- typos in python slimrpc compiler generated code ([#1226](https://github.com/agntcy/slim/pull/1226))

## [1.0.0](https://github.com/agntcy/slim/compare/protoc-slimrpc-plugin-v0.2.0...protoc-slimrpc-plugin-v1.0.0) - 2026-02-12

### Added

- slimrpc-compiler for golang + example ([#1163](https://github.com/agntcy/slim/pull/1163))

## [0.1.3](https://github.com/agntcy/slim/compare/protoc-slimrpc-plugin-v0.1.2...protoc-slimrpc-plugin-v0.1.3) - 2026-02-06

### Other

- *(data-plane)* upgrade to rust 1.93 ([#1190](https://github.com/agntcy/slim/pull/1190))

## [0.1.2](https://github.com/agntcy/slim/compare/protoc-slimrpc-plugin-v0.1.1...protoc-slimrpc-plugin-v0.1.2) - 2026-01-29

### Added

- *(slimrpc,slima2a,slim-mcp)* Upgrade to v0.7.1 slim_bindings ([#839](https://github.com/agntcy/slim/pull/839))

## [0.1.1](https://github.com/agntcy/slim/compare/protoc-slimrpc-plugin-v0.1.0...protoc-slimrpc-plugin-v0.1.1) - 2025-10-17

### Other

- update Cargo.lock dependencies

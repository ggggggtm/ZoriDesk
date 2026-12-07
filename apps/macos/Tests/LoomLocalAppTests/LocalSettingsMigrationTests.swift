import XCTest
import Foundation
@testable import LoomLocalAppCore

final class LocalSettingsMigrationTests: XCTestCase {
    private func repoRoot() -> URL {
        var repo = URL(fileURLWithPath: #filePath)
        for _ in 0..<5 { repo.deleteLastPathComponent() }
        return repo
    }

    func testSettingsMigrationSharedFixturePreviewAndDigestParity() throws {
        let fixtureURL = repoRoot().appendingPathComponent("testdata/settings-migration-v1.json")
        let fixtureData = try Data(contentsOf: fixtureURL)
        let root = URL(fileURLWithPath: "/private/tmp")
            .appendingPathComponent("zd-settings-mig-\(UUID().uuidString.prefix(8))")
        try FileManager.default.createDirectory(
            at: root,
            withIntermediateDirectories: false,
            attributes: [.posixPermissions: 0o700]
        )
        defer { try? FileManager.default.removeItem(at: root) }

        let exportURL = root.appendingPathComponent("loom-settings-export.json")
        try fixtureData.write(to: exportURL)
        try FileManager.default.setAttributes([.posixPermissions: 0o600], ofItemAtPath: exportURL.path)

        let paths = try LocalProductPaths(home: root.path)
        let preview = try LocalSettingsMigration.preview(
            sourceURL: exportURL,
            targetPaths: paths,
            selectedKeys: ["show_runtime_health_banner", "ui_density", "diagnostics_retention_days"],
            conflictPolicy: .keepTarget
        )
        XCTAssertEqual(preview.format, LocalSettingsMigration.exportFormatV1)
        XCTAssertEqual(preview.schemaVersion, LocalSettingsMigration.schemaVersionV1)
        XCTAssertEqual(preview.sourceProduct, "loom")
        XCTAssertEqual(preview.newKeys, ["diagnostics_retention_days", "show_runtime_health_banner", "ui_density"])
        XCTAssertEqual(preview.conflictKeys, [])
        XCTAssertEqual(preview.unchangedKeys, [])
        XCTAssertEqual(preview.targetGeneration, 0)
        XCTAssertEqual(preview.targetSHA256, LocalSettingsMigration.absentDigest)
        XCTAssertEqual(preview.previewDigest.count, 64)

        // Canonical digest must match exact Go previewDigest specification.
        let expectedDigest = LocalSettingsMigration.canonicalPreviewDigest(
            format: LocalSettingsMigration.exportFormatV1,
            schemaVersion: 1,
            sourceProduct: "loom",
            sourceSHA256: preview.sourceSHA256,
            selectedKeys: ["diagnostics_retention_days", "show_runtime_health_banner", "ui_density"],
            conflictPolicy: .keepTarget,
            targetGeneration: 0,
            targetSHA256: LocalSettingsMigration.absentDigest
        )
        XCTAssertEqual(preview.previewDigest, expectedDigest)
        XCTAssertFalse(FileManager.default.fileExists(atPath: paths.root.path))
    }

    func testSettingsMigrationPreviewDetectsConflictsWithoutWrites() throws {
        let fixtureURL = repoRoot().appendingPathComponent("testdata/settings-migration-v1.json")
        let fixtureData = try Data(contentsOf: fixtureURL)
        let root = URL(fileURLWithPath: "/private/tmp")
            .appendingPathComponent("zd-settings-conf-\(UUID().uuidString.prefix(8))")
        try FileManager.default.createDirectory(
            at: root,
            withIntermediateDirectories: false,
            attributes: [.posixPermissions: 0o700]
        )
        defer { try? FileManager.default.removeItem(at: root) }

        let exportURL = root.appendingPathComponent("export.json")
        try fixtureData.write(to: exportURL)
        try FileManager.default.setAttributes([.posixPermissions: 0o600], ofItemAtPath: exportURL.path)

        let paths = try LocalProductPaths(home: root.path)
        let settingsDir = paths.root.appendingPathComponent("settings", isDirectory: true)
        try FileManager.default.createDirectory(
            at: settingsDir,
            withIntermediateDirectories: true,
            attributes: [.posixPermissions: 0o700]
        )
        try FileManager.default.setAttributes([.posixPermissions: 0o700], ofItemAtPath: paths.root.path)
        let targetJSON = """
        {
          "format": "zoridesk-settings-preferences-v1",
          "schema_version": 1,
          "generation": 2,
          "settings": {
            "ui_density": "comfortable",
            "show_runtime_health_banner": true
          }
        }
        """
        let prefURL = settingsDir.appendingPathComponent("preferences.json")
        try Data(targetJSON.utf8).write(to: prefURL)
        try FileManager.default.setAttributes([.posixPermissions: 0o600], ofItemAtPath: prefURL.path)

        let preview = try LocalSettingsMigration.preview(
            sourceURL: exportURL,
            targetPaths: paths,
            selectedKeys: ["ui_density", "diagnostics_retention_days", "show_runtime_health_banner"],
            conflictPolicy: .keepTarget
        )
        XCTAssertEqual(preview.targetGeneration, 2)
        XCTAssertEqual(preview.newKeys, ["diagnostics_retention_days"])
        XCTAssertEqual(preview.conflictKeys, ["ui_density"])
        XCTAssertEqual(preview.unchangedKeys, ["show_runtime_health_banner"])
        XCTAssertEqual(try String(contentsOf: prefURL, encoding: .utf8), targetJSON)
    }

    func testSettingsMigrationRejectsCredentialsUnknownFieldsAndSymlinks() throws {
        let root = URL(fileURLWithPath: "/private/tmp")
            .appendingPathComponent("zd-settings-bad-\(UUID().uuidString.prefix(8))")
        try FileManager.default.createDirectory(
            at: root,
            withIntermediateDirectories: false,
            attributes: [.posixPermissions: 0o700]
        )
        defer { try? FileManager.default.removeItem(at: root) }
        let paths = try LocalProductPaths(home: root.path)

        let payloads: [(String, String, LocalSettingsMigrationError)] = [
            ("unsupported_version", #"{"format":"zoridesk-settings-export-v1","schema_version":2,"source_product":"loom","settings":{"ui_density":"compact"}}"#, .unsupportedSchema),
            ("credential_field", #"{"format":"zoridesk-settings-export-v1","schema_version":1,"source_product":"loom","api_key":"sk-secret","settings":{"ui_density":"compact"}}"#, .forbiddenField),
            ("grant_setting", #"{"format":"zoridesk-settings-export-v1","schema_version":1,"source_product":"loom","settings":{"ui_density":"compact","endpoint_grants":["https://example.com"]}}"#, .forbiddenField),
            ("invalid_retention", #"{"format":"zoridesk-settings-export-v1","schema_version":1,"source_product":"loom","settings":{"diagnostics_retention_days":999}}"#, .invalidValue),
            ("float_retention", #"{"format":"zoridesk-settings-export-v1","schema_version":1,"source_product":"loom","settings":{"diagnostics_retention_days":14.5}}"#, .invalidValue),
        ]
        for (name, body, expected) in payloads {
            let fileURL = root.appendingPathComponent("\(name).json")
            try Data(body.utf8).write(to: fileURL)
            try FileManager.default.setAttributes([.posixPermissions: 0o600], ofItemAtPath: fileURL.path)
            XCTAssertThrowsError(
                try LocalSettingsMigration.preview(
                    sourceURL: fileURL,
                    targetPaths: paths,
                    selectedKeys: ["ui_density"],
                    conflictPolicy: .keepTarget
                ),
                name
            ) { error in
                XCTAssertEqual(error as? LocalSettingsMigrationError, expected, name)
            }
        }

        let validURL = root.appendingPathComponent("valid.json")
        try Data(contentsOf: repoRoot().appendingPathComponent("testdata/settings-migration-v1.json")).write(to: validURL)
        try FileManager.default.setAttributes([.posixPermissions: 0o600], ofItemAtPath: validURL.path)
        let linkURL = root.appendingPathComponent("link.json")
        try FileManager.default.createSymbolicLink(at: linkURL, withDestinationURL: validURL)
        XCTAssertThrowsError(
            try LocalSettingsMigration.preview(
                sourceURL: linkURL,
                targetPaths: paths,
                selectedKeys: ["ui_density"],
                conflictPolicy: .keepTarget
            )
        ) { error in
            XCTAssertEqual(error as? LocalSettingsMigrationError, .unsafePath)
        }
    }
}

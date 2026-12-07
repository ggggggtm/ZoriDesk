import CryptoKit
import Darwin
import Foundation

public enum LocalSettingsMigrationConflictPolicy: String, Equatable, Sendable {
    case keepTarget = "keep_target"
    case overwriteTarget = "overwrite_target"
}

public enum LocalSettingsMigrationError: Error, Equatable, Sendable {
    case unsafePath
    case unsupportedSchema
    case forbiddenField
    case invalidValue
    case invalidSelection
}

public struct LocalSettingsMigrationPreview: Equatable, Sendable {
    public let format: String
    public let schemaVersion: Int
    public let sourceProduct: String
    public let sourceSHA256: String
    public let selectedKeys: [String]
    public let conflictPolicy: LocalSettingsMigrationConflictPolicy
    public let newKeys: [String]
    public let conflictKeys: [String]
    public let unchangedKeys: [String]
    public let targetGeneration: UInt64
    public let targetSHA256: String
    public let previewDigest: String
}

private enum SettingValue: Equatable {
    case string(String)
    case bool(Bool)
    case int(Int)
}

public enum LocalSettingsMigration {
    public static let exportFormatV1 = "zoridesk-settings-export-v1"
    public static let targetFormatV1 = "zoridesk-settings-preferences-v1"
    public static let previewFormatV1 = "zoridesk-settings-preview-v1"
    public static let schemaVersionV1 = 1
    public static let absentDigest = "absent"

    private static let maxFileBytes = 64 * 1024
    private static let allowedExportTopLevelKeys: Set<String> = [
        "format", "schema_version", "source_product", "settings",
    ]
    private static let allowedTargetTopLevelKeys: Set<String> = [
        "format", "schema_version", "generation", "settings",
    ]
    private static let allowedSettingKeys: Set<String> = [
        "ui_density",
        "default_workspace_view",
        "sidebar_collapsed",
        "diagnostics_retention_days",
        "show_runtime_health_banner",
    ]

    public static func preview(
        sourceURL: URL,
        targetPaths: LocalProductPaths,
        selectedKeys: [String],
        conflictPolicy: LocalSettingsMigrationConflictPolicy = .keepTarget
    ) throws -> LocalSettingsMigrationPreview {
        let sourceData = try readSafeRegularFile(
            at: sourceURL,
            requireMode0600: false
        )
        let (sourceProduct, sourceSettings) = try parseExportDocument(sourceData)
        let normalizedSelection = try normalizeSelection(
            selectedKeys,
            present: Set(sourceSettings.keys)
        )
        let (targetGeneration, targetSettings, targetSHA256) = try readTargetReadOnly(
            paths: targetPaths
        )

        var newKeys: [String] = []
        var conflictKeys: [String] = []
        var unchangedKeys: [String] = []
        for key in normalizedSelection {
            guard let sourceValue = sourceSettings[key] else {
                throw LocalSettingsMigrationError.invalidSelection
            }
            if let existingValue = targetSettings[key] {
                if existingValue == sourceValue {
                    unchangedKeys.append(key)
                } else {
                    conflictKeys.append(key)
                }
            } else {
                newKeys.append(key)
            }
        }

        let sourceSHA256 = sha256Hex(sourceData)
        let digest = canonicalPreviewDigest(
            format: exportFormatV1,
            schemaVersion: schemaVersionV1,
            sourceProduct: sourceProduct,
            sourceSHA256: sourceSHA256,
            selectedKeys: normalizedSelection,
            conflictPolicy: conflictPolicy,
            targetGeneration: targetGeneration,
            targetSHA256: targetSHA256
        )

        return LocalSettingsMigrationPreview(
            format: exportFormatV1,
            schemaVersion: schemaVersionV1,
            sourceProduct: sourceProduct,
            sourceSHA256: sourceSHA256,
            selectedKeys: normalizedSelection,
            conflictPolicy: conflictPolicy,
            newKeys: newKeys,
            conflictKeys: conflictKeys,
            unchangedKeys: unchangedKeys,
            targetGeneration: targetGeneration,
            targetSHA256: targetSHA256,
            previewDigest: digest
        )
    }

    public static func canonicalPreviewDigest(
        format: String,
        schemaVersion: Int,
        sourceProduct: String,
        sourceSHA256: String,
        selectedKeys: [String],
        conflictPolicy: LocalSettingsMigrationConflictPolicy,
        targetGeneration: UInt64,
        targetSHA256: String
    ) -> String {
        let sorted = selectedKeys.sorted().joined(separator: ",")
        let canonical =
            "\(previewFormatV1)\n"
            + "format=\(format)\n"
            + "schema_version=\(schemaVersion)\n"
            + "source_product=\(sourceProduct)\n"
            + "source_sha256=\(sourceSHA256)\n"
            + "selected_keys=\(sorted)\n"
            + "conflict_policy=\(conflictPolicy.rawValue)\n"
            + "target_generation=\(targetGeneration)\n"
            + "target_sha256=\(targetSHA256)\n"
        return sha256Hex(Data(canonical.utf8))
    }

    private static func normalizeSelection(
        _ requested: [String],
        present: Set<String>
    ) throws -> [String] {
        guard !requested.isEmpty else {
            throw LocalSettingsMigrationError.invalidSelection
        }
        var seen = Set<String>()
        var result: [String] = []
        for key in requested {
            guard allowedSettingKeys.contains(key), present.contains(key) else {
                throw LocalSettingsMigrationError.invalidSelection
            }
            if seen.insert(key).inserted {
                result.append(key)
            }
        }
        return result.sorted()
    }

    private static func parseExportDocument(
        _ data: Data
    ) throws -> (String, [String: SettingValue]) {
        guard let object = try? JSONSerialization.jsonObject(with: data, options: []) as? [String: Any] else {
            throw LocalSettingsMigrationError.unsupportedSchema
        }
        for key in object.keys where !allowedExportTopLevelKeys.contains(key) {
            throw LocalSettingsMigrationError.forbiddenField
        }
        guard let format = object["format"] as? String, format == exportFormatV1,
              let version = strictInt(object["schema_version"]), version == schemaVersionV1,
              let sourceProduct = object["source_product"] as? String,
              sourceProduct == "loom" || sourceProduct == "zoridesk",
              let rawSettings = object["settings"] as? [String: Any]
        else {
            throw LocalSettingsMigrationError.unsupportedSchema
        }
        let settings = try parseSettings(rawSettings, requireNonEmpty: true)
        return (sourceProduct, settings)
    }

    private static func parseTargetPreferences(
        _ data: Data
    ) throws -> (UInt64, [String: SettingValue]) {
        guard let object = try? JSONSerialization.jsonObject(with: data, options: []) as? [String: Any] else {
            throw LocalSettingsMigrationError.unsupportedSchema
        }
        for key in object.keys where !allowedTargetTopLevelKeys.contains(key) {
            throw LocalSettingsMigrationError.forbiddenField
        }
        guard let format = object["format"] as? String, format == targetFormatV1,
              let version = strictInt(object["schema_version"]), version == schemaVersionV1,
              let generation = strictUInt64(object["generation"]),
              let rawSettings = object["settings"] as? [String: Any]
        else {
            throw LocalSettingsMigrationError.unsupportedSchema
        }
        let settings = try parseSettings(rawSettings, requireNonEmpty: false)
        return (generation, settings)
    }

    private static func parseSettings(
        _ raw: [String: Any],
        requireNonEmpty: Bool
    ) throws -> [String: SettingValue] {
        if requireNonEmpty && raw.isEmpty {
            throw LocalSettingsMigrationError.invalidValue
        }
        var parsed: [String: SettingValue] = [:]
        for (key, value) in raw {
            guard allowedSettingKeys.contains(key) else {
                throw LocalSettingsMigrationError.forbiddenField
            }
            switch key {
            case "ui_density":
                guard let str = value as? String,
                      str == "comfortable" || str == "compact"
                else { throw LocalSettingsMigrationError.invalidValue }
                parsed[key] = .string(str)
            case "default_workspace_view":
                guard let str = value as? String,
                      str == "chat" || str == "mission" || str == "roundtable"
                else { throw LocalSettingsMigrationError.invalidValue }
                parsed[key] = .string(str)
            case "sidebar_collapsed", "show_runtime_health_banner":
                guard let boolVal = strictBool(value) else {
                    throw LocalSettingsMigrationError.invalidValue
                }
                parsed[key] = .bool(boolVal)
            case "diagnostics_retention_days":
                guard let intVal = strictInt(value), intVal >= 1 && intVal <= 90 else {
                    throw LocalSettingsMigrationError.invalidValue
                }
                parsed[key] = .int(intVal)
            default:
                throw LocalSettingsMigrationError.forbiddenField
            }
        }
        return parsed
    }

    private static func strictBool(_ raw: Any?) -> Bool? {
        guard let number = raw as? NSNumber,
              CFGetTypeID(number) == CFBooleanGetTypeID()
        else { return nil }
        return number.boolValue
    }

    private static func strictInt(_ raw: Any?) -> Int? {
        guard let number = raw as? NSNumber,
              CFGetTypeID(number) != CFBooleanGetTypeID()
        else { return nil }
        let doubleVal = number.doubleValue
        guard doubleVal.isFinite, doubleVal.rounded() == doubleVal,
              doubleVal >= Double(Int.min), doubleVal <= Double(Int.max)
        else { return nil }
        return Int(doubleVal)
    }

    private static func strictUInt64(_ raw: Any?) -> UInt64? {
        guard let number = raw as? NSNumber,
              CFGetTypeID(number) != CFBooleanGetTypeID()
        else { return nil }
        let doubleVal = number.doubleValue
        guard doubleVal.isFinite, doubleVal >= 0, doubleVal.rounded() == doubleVal else {
            return nil
        }
        return number.uint64Value
    }

    private static func readTargetReadOnly(
        paths: LocalProductPaths
    ) throws -> (UInt64, [String: SettingValue], String) {
        let home = paths.root
            .deletingLastPathComponent()
            .deletingLastPathComponent()
            .deletingLastPathComponent()
        let ancestors = [
            home,
            home.appendingPathComponent("Library"),
            home.appendingPathComponent("Library/Application Support"),
            paths.root,
            paths.root.appendingPathComponent("settings"),
        ]
        for (idx, directory) in ancestors.enumerated() {
            var info = stat()
            if lstat(directory.path, &info) != 0 {
                if errno == ENOENT && idx > 0 {
                    return (0, [:], absentDigest)
                }
                throw LocalSettingsMigrationError.unsafePath
            }
            guard info.st_mode & S_IFMT == S_IFDIR,
                  info.st_uid == geteuid(),
                  info.st_mode & 0o022 == 0,
                  canonicalPath(directory.path) == directory.path,
                  idx < 3 || (info.st_mode & 0o777) == 0o700
            else {
                throw LocalSettingsMigrationError.unsafePath
            }
        }
        let prefURL = paths.root
            .appendingPathComponent("settings", isDirectory: true)
            .appendingPathComponent("preferences.json")
        var prefStat = stat()
        if lstat(prefURL.path, &prefStat) != 0 {
            if errno == ENOENT {
                return (0, [:], absentDigest)
            }
            throw LocalSettingsMigrationError.unsafePath
        }
        let data = try readSafeRegularFile(at: prefURL, requireMode0600: true)
        let (generation, settings) = try parseTargetPreferences(data)
        return (generation, settings, sha256Hex(data))
    }

    private static func readSafeRegularFile(
        at url: URL,
        requireMode0600: Bool
    ) throws -> Data {
        let path = url.path
        guard path.hasPrefix("/"), !path.contains("\0") else {
            throw LocalSettingsMigrationError.unsafePath
        }
        let parent = url.deletingLastPathComponent().path
        var parentInfo = stat()
        guard lstat(parent, &parentInfo) == 0,
              parentInfo.st_mode & S_IFMT == S_IFDIR,
              parentInfo.st_uid == geteuid(),
              parentInfo.st_mode & 0o022 == 0,
              canonicalPath(parent) == parent
        else {
            throw LocalSettingsMigrationError.unsafePath
        }

        var linfo = stat()
        guard lstat(path, &linfo) == 0,
              linfo.st_mode & S_IFMT == S_IFREG,
              linfo.st_uid == geteuid(),
              linfo.st_nlink == 1,
              linfo.st_mode & 0o022 == 0,
              !requireMode0600 || (linfo.st_mode & 0o777) == 0o600,
              linfo.st_size >= 0,
              linfo.st_size <= maxFileBytes
        else {
            throw LocalSettingsMigrationError.unsafePath
        }

        let fd = Darwin.open(path, O_RDONLY | O_NOFOLLOW)
        guard fd >= 0 else {
            throw LocalSettingsMigrationError.unsafePath
        }
        defer { Darwin.close(fd) }

        var finfo = stat()
        guard fstat(fd, &finfo) == 0,
              finfo.st_mode & S_IFMT == S_IFREG,
              finfo.st_dev == linfo.st_dev,
              finfo.st_ino == linfo.st_ino,
              finfo.st_uid == geteuid(),
              finfo.st_nlink == 1,
              finfo.st_size >= 0,
              finfo.st_size <= maxFileBytes
        else {
            throw LocalSettingsMigrationError.unsafePath
        }

        let size = Int(finfo.st_size)
        var data = Data(count: size)
        var offset = 0
        while offset < size {
            let count = data.withUnsafeMutableBytes { buf in
                Darwin.read(fd, buf.baseAddress!.advanced(by: offset), size - offset)
            }
            guard count > 0 else {
                throw LocalSettingsMigrationError.unsafePath
            }
            offset += count
        }
        return data
    }

    private static func canonicalPath(_ path: String) -> String? {
        guard let resolved = realpath(path, nil) else { return nil }
        defer { free(resolved) }
        return String(cString: resolved)
    }

    private static func sha256Hex(_ data: Data) -> String {
        SHA256.hash(data: data).map { String(format: "%02x", $0) }.joined()
    }
}

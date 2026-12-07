import XCTest
@testable import LoomLocalAppCore

final class LocalServiceBootstrapTests: XCTestCase {
    func testRegistersMissingBundledService() {
        let registration = StubLocalServiceRegistration(status: .notRegistered)

        let outcome = LocalServiceBootstrapper(registration: registration).prepare()

        XCTAssertEqual(outcome, .registered)
        XCTAssertEqual(registration.registerCalls, 1)
    }

    func testDoesNotReregisterEnabledService() {
        let registration = StubLocalServiceRegistration(status: .enabled)

        let outcome = LocalServiceBootstrapper(registration: registration).prepare()

        XCTAssertEqual(outcome, .enabled)
        XCTAssertEqual(registration.registerCalls, 0)
    }

    func testPreservesApprovalRequirement() {
        let registration = StubLocalServiceRegistration(status: .requiresApproval)

        let outcome = LocalServiceBootstrapper(registration: registration).prepare()

        XCTAssertEqual(outcome, .requiresApproval)
        XCTAssertEqual(registration.registerCalls, 0)
    }

    func testDefaultServiceRegistrationTargetsOnlyZoriDeskLabel() {
        XCTAssertEqual(
            SystemLocalServiceRegistration.defaultPlistName,
            LocalProductPaths.serviceLabel + ".plist"
        )
        XCTAssertFalse(SystemLocalServiceRegistration.defaultPlistName.contains("com.earendilworks.loom"))
    }

    func testUnregistersEnabledBundledService() {
        let registration = StubLocalServiceRegistration(status: .enabled)

        let outcome = LocalServiceBootstrapper(registration: registration).unregister()

        XCTAssertEqual(outcome, .unregistered)
        XCTAssertEqual(registration.unregisterCalls, 1)
    }

    func testUnregistersApprovalPendingBundledService() {
        let registration = StubLocalServiceRegistration(status: .requiresApproval)

        let outcome = LocalServiceBootstrapper(registration: registration).unregister()

        XCTAssertEqual(outcome, .unregistered)
        XCTAssertEqual(registration.unregisterCalls, 1)
    }

    func testDoesNotUnregisterMissingOrNotRegisteredService() {
        for status in [LocalServiceRegistrationStatus.notRegistered, .notFound] {
            let registration = StubLocalServiceRegistration(status: status)

            let outcome = LocalServiceBootstrapper(registration: registration).unregister()

            XCTAssertEqual(outcome, .notRegistered)
            XCTAssertEqual(registration.unregisterCalls, 0)
        }
    }

    func testUnregisterFailureReportsUnavailableWhenStillRegistered() {
        let registration = StubLocalServiceRegistration(
            status: .enabled,
            unregisterError: StubRegistrationError.failed,
            statusAfterUnregisterError: .enabled
        )

        let outcome = LocalServiceBootstrapper(registration: registration).unregister()

        XCTAssertEqual(outcome, .unavailable)
        XCTAssertEqual(registration.unregisterCalls, 1)
    }

    func testUnregisterFailureNormalizesToNotRegisteredWhenAlreadyGone() {
        let registration = StubLocalServiceRegistration(
            status: .enabled,
            unregisterError: StubRegistrationError.failed,
            statusAfterUnregisterError: .notRegistered
        )

        let outcome = LocalServiceBootstrapper(registration: registration).unregister()

        XCTAssertEqual(outcome, .notRegistered)
        XCTAssertEqual(registration.unregisterCalls, 1)
    }
}

private enum StubRegistrationError: Error {
    case failed
}

private final class StubLocalServiceRegistration: LocalServiceRegistration {
    var status: LocalServiceRegistrationStatus
    private let unregisterError: Error?
    private let statusAfterUnregisterError: LocalServiceRegistrationStatus?
    private(set) var registerCalls = 0
    private(set) var unregisterCalls = 0

    init(
        status: LocalServiceRegistrationStatus,
        unregisterError: Error? = nil,
        statusAfterUnregisterError: LocalServiceRegistrationStatus? = nil
    ) {
        self.status = status
        self.unregisterError = unregisterError
        self.statusAfterUnregisterError = statusAfterUnregisterError
    }

    func register() throws {
        registerCalls += 1
    }

    func unregister() throws {
        unregisterCalls += 1
        if let unregisterError {
            if let statusAfterUnregisterError {
                status = statusAfterUnregisterError
            }
            throw unregisterError
        }
        status = .notRegistered
    }
}

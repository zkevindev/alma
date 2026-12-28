import XCTest
@testable import Alma

/// Which model each member of a room answers with (X: @Tom75921632 could not
/// see it): the bot's own, else the room's, else the default one.
final class BotRoomModelsTests: XCTestCase {
    private let models = ([
        ["providerId": "p1", "id": "claude-opus-5-6", "name": "Claude Opus 5.6"],
        ["providerId": "p2", "id": "gpt-5.6", "name": "GPT-5.6"],
        ["providerId": "p1", "id": "both", "name": "Both, by one"],
        ["providerId": "p2", "id": "both", "name": "Both, by two"],
    ] as [JSONValue]).compactMap(ModelInfo.init)

    func testTheBotsOwnThenTheRoomsThenTheDefault() {
        XCTAssertEqual(BotRoomModels.key(bot: "a:own", room: "b:room", fallback: "c:default"), "a:own")
        XCTAssertEqual(BotRoomModels.key(bot: nil, room: "b:room", fallback: "c:default"), "b:room")
        XCTAssertEqual(BotRoomModels.key(bot: " ", room: "", fallback: " c:default "), "c:default")
        XCTAssertNil(BotRoomModels.key(bot: nil, room: " ", fallback: nil))
    }

    func testNames() {
        XCTAssertEqual(BotRoomModels.name("p2:gpt-5.6", in: models), "GPT-5.6")
        // Typed without its provider: the one model of that id.
        XCTAssertEqual(BotRoomModels.name("gpt-5.6", in: models), "GPT-5.6")
        // Two of that id: which one is not known, so neither's name.
        XCTAssertEqual(BotRoomModels.name("both", in: models), "both")
        // Not in the list, and an id with a colon of its own (Ollama).
        XCTAssertEqual(BotRoomModels.name("gone:qwen3:8b", in: models), "qwen3:8b")
    }

    func testCaption() {
        XCTAssertEqual(BotRoomModels.caption(slug: "ann", role: "Lead", model: "GPT-5.6"), "@ann · Lead · GPT-5.6")
        XCTAssertEqual(BotRoomModels.caption(slug: "ann", role: nil, model: "GPT-5.6"), "@ann · GPT-5.6")
        XCTAssertEqual(BotRoomModels.caption(slug: "ann", role: nil, model: nil), "@ann")
    }
}

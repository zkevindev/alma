import Foundation

/// Which model each bot of a room answers with, in the order the computer
/// picks it (server-go botTurnModel): the bot's own, else the room's, else the
/// default one. Desktop's botRoomModel.
enum BotRoomModels {
    static func key(bot: String?, room: String?, fallback: String?) -> String? {
        [bot, room, fallback].lazy
            .compactMap { $0?.trimmingCharacters(in: .whitespacesAndNewlines) }
            .first { !$0.isEmpty }
    }

    /// The model's name as the pickers write it. A bot's own model may be
    /// typed without its provider: it is then the one model of that id.
    static func name(_ key: String, in models: [ModelInfo]) -> String {
        if let m = models.first(where: { $0.id == key }) { return m.name }
        let same = models.filter { $0.modelId == key }
        if same.count == 1 { return same[0].name }
        let id = key.split(separator: ":", maxSplits: 1).last.map(String.init) ?? key
        return ModelInfo.shortName(id)
    }

    /// The line under a member's name.
    static func caption(slug: String, role: String?, model: String?) -> String {
        ["@\(slug)", role, model].compactMap { $0 }.joined(separator: " · ")
    }
}

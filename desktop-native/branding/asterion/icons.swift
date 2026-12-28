// Run from desktop-native. Compile the square artwork into Apple icon sizes.
import AppKit

let source = NSImage(contentsOfFile: "branding/asterion/portrait.png")!
let output = CommandLine.arguments[1]
func render(_ size: Int, _ path: String, draw: () -> Void) throws {
    let bitmap = NSBitmapImageRep(bitmapDataPlanes: nil, pixelsWide: size, pixelsHigh: size,
        bitsPerSample: 8, samplesPerPixel: 4, hasAlpha: true, isPlanar: false,
        colorSpaceName: .deviceRGB, bytesPerRow: 0, bitsPerPixel: 0)!
    NSGraphicsContext.saveGraphicsState()
    let context = NSGraphicsContext(bitmapImageRep: bitmap)!
    NSGraphicsContext.current = context
    context.imageInterpolation = .high
    draw()
    NSGraphicsContext.restoreGraphicsState()
    try bitmap.representation(using: .png, properties: [:])!.write(to: URL(fileURLWithPath: path))
}

try FileManager.default.createDirectory(atPath: output + "/AppIcon.iconset", withIntermediateDirectories: true)
for points in [16, 32, 128, 256, 512] {
    for scale in [1, 2] {
        let size = points * scale
        let suffix = scale == 2 ? "@2x" : ""
        try render(size, "\(output)/AppIcon.iconset/icon_\(points)x\(points)\(suffix).png") {
            let unit = CGFloat(size) / 1024
            let rect = NSRect(x: 100 * unit, y: 100 * unit, width: 824 * unit, height: 824 * unit)
            let mask = NSBezierPath(roundedRect: rect, xRadius: 180 * unit, yRadius: 180 * unit)
            NSGraphicsContext.saveGraphicsState()
            let shadow = NSShadow()
            shadow.shadowColor = NSColor.black.withAlphaComponent(0.32)
            shadow.shadowOffset = NSSize(width: 0, height: -12 * unit)
            shadow.shadowBlurRadius = 22 * unit
            shadow.set()
            NSColor.black.setFill()
            mask.fill()
            NSGraphicsContext.restoreGraphicsState()
            mask.addClip()
            source.draw(in: rect, from: .zero, operation: .sourceOver, fraction: 1)
        }
    }
}

// One-color template at 18pt @2x. The eyes are transparent in both appearances.
try render(36, output + "/tray.png") {
    // B2's domed head and upturned chat tail share one outline.
    let spirit = NSBezierPath()
    spirit.move(to: NSPoint(x: 1, y: 9))
    spirit.line(to: NSPoint(x: 1, y: 16))
    spirit.curve(to: NSPoint(x: 14, y: 29), controlPoint1: NSPoint(x: 1, y: 23), controlPoint2: NSPoint(x: 7, y: 29))
    spirit.curve(to: NSPoint(x: 27, y: 15), controlPoint1: NSPoint(x: 21.5, y: 29), controlPoint2: NSPoint(x: 27, y: 23))
    spirit.curve(to: NSPoint(x: 30, y: 20), controlPoint1: NSPoint(x: 29, y: 16), controlPoint2: NSPoint(x: 30, y: 18))
    spirit.curve(to: NSPoint(x: 35, y: 20), controlPoint1: NSPoint(x: 30, y: 23.5), controlPoint2: NSPoint(x: 35, y: 23.5))
    spirit.curve(to: NSPoint(x: 21, y: 6), controlPoint1: NSPoint(x: 35, y: 12), controlPoint2: NSPoint(x: 29, y: 6))
    spirit.line(to: NSPoint(x: 4, y: 6))
    spirit.curve(to: NSPoint(x: 1, y: 9), controlPoint1: NSPoint(x: 2, y: 6), controlPoint2: NSPoint(x: 1, y: 7))
    spirit.close()
    spirit.windingRule = .evenOdd
    for x: CGFloat in [12, 20] {
        spirit.appendRoundedRect(NSRect(x: x, y: 11, width: 4, height: 7), xRadius: 2, yRadius: 2)
    }
    NSColor.black.setFill()
    spirit.fill()
}

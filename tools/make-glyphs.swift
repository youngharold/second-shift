// make-glyphs FONT.ttf OUT_FOLDER   (macOS)
// Turn the letters the phone's screen needs into one grey picture and a list
// of their places. The font is Inter, SIL Open Font License 1.1.
import CoreText
import CoreGraphics
import Foundation
import ImageIO
import UniformTypeIdentifiers

let args = CommandLine.arguments
let url = URL(fileURLWithPath: args[1]) as CFURL
let base = (CTFontManagerCreateFontDescriptorsFromURL(url) as! [CTFontDescriptor])[0]
let ascii = (32...126).map { Character(UnicodeScalar($0)!) } + Array("°·…–")
struct Style { let name: String, size: CGFloat, weight: CGFloat, chars: [Character], even: Bool }
let styles = [
    Style(name: "clock", size: 380, weight: 250, chars: Array("0123456789:"), even: true),
    Style(name: "head", size: 104, weight: 600, chars: ascii, even: false),
    Style(name: "body", size: 46, weight: 500, chars: ascii, even: false),
    Style(name: "small", size: 40, weight: 400, chars: ascii, even: true),
]
let width = 2048, height = 2048
let ctx = CGContext(data: nil, width: width, height: height, bitsPerComponent: 8, bytesPerRow: width,
                    space: CGColorSpaceCreateDeviceGray(), bitmapInfo: CGImageAlphaInfo.none.rawValue)!
ctx.setFillColor(gray: 0, alpha: 1); ctx.fill(CGRect(x: 0, y: 0, width: width, height: height))
ctx.setFillColor(gray: 1, alpha: 1)
ctx.setAllowsFontSmoothing(false)
var x = 1, y = 1, rowHeight = 0
var out: [String: Any] = [:]
for s in styles {
    let d = CTFontDescriptorCreateCopyWithAttributes(base, [
        kCTFontVariationAttribute: [0x77676874: s.weight, 0x6F70737A: min(32, s.size)],
        kCTFontFeatureSettingsAttribute: [[kCTFontOpenTypeFeatureTag: "tnum", kCTFontOpenTypeFeatureValue: s.even ? 1 : 0]],
    ] as CFDictionary)
    let font = CTFontCreateWithFontDescriptor(d, s.size, nil)
    var glyphs: [String: [Int]] = [:]
    for c in s.chars {
        let line = CTLineCreateWithAttributedString(NSAttributedString(string: String(c), attributes: [
            NSAttributedString.Key(kCTFontAttributeName as String): font,
            NSAttributedString.Key(kCTForegroundColorFromContextAttributeName as String): true]))
        let advance = CTLineGetTypographicBounds(line, nil, nil, nil)
        let b = CTLineGetBoundsWithOptions(line, .useGlyphPathBounds)
        var w = 0, h = 0, left = 0, top = 0
        if !b.isNull && b.width > 0 {
            left = Int(floor(b.minX)) - 1; top = Int(ceil(b.maxY)) + 1
            w = Int(ceil(b.maxX)) + 1 - left; h = top - Int(floor(b.minY)) + 1
        }
        if x + w + 1 > width { x = 1; y += rowHeight + 1; rowHeight = 0 }
        precondition(y + h < height, "picture too small")
        if w > 0 {
            ctx.textPosition = CGPoint(x: x - left, y: height - y - top)
            CTLineDraw(line, ctx)
        }
        glyphs[String(c)] = [x, y, w, h, left, top, Int((advance * 64).rounded())]
        x += w + 1; rowHeight = max(rowHeight, h)
    }
    out[s.name] = glyphs
}
let used = y + rowHeight + 1
let image = ctx.makeImage()!.cropping(to: CGRect(x: 0, y: 0, width: width, height: used))!
let folder = URL(fileURLWithPath: args[2])
let png = CGImageDestinationCreateWithURL(folder.appendingPathComponent("glyphs.png") as CFURL, UTType.png.identifier as CFString, 1, nil)!
CGImageDestinationAddImage(png, image, nil); CGImageDestinationFinalize(png)
try! JSONSerialization.data(withJSONObject: out, options: [.sortedKeys]).write(to: folder.appendingPathComponent("glyphs.json"))
print("\(width) x \(used)")

import SwiftUI

/// The dog of the app's icon, holding a list: beside each step of setup,
/// showing what Fetchup is for. A drawing, so it keeps its own colours in
/// light and dark, and VoiceOver skips it.
struct SetupPicture: View {
    enum Tone { case running, needs, ready, done }
    struct Line: Identifiable {
        let title: String
        let text: String
        let tone: Tone
        var id: String { title }
    }

    let heading: String
    let lines: [Line]

    private static let ink = Color(red: 0.149, green: 0.137, blue: 0.122)
    private static let fur = Color(red: 0.890, green: 0.694, blue: 0.471)
    private static let words = Color(red: 0.106, green: 0.106, blue: 0.106)

    var body: some View {
        ZStack(alignment: .top) {
            DogHead().frame(width: 168, height: 118)
            VStack(alignment: .leading, spacing: 0) {
                Text(heading).font(.system(size: 13, weight: .bold)).foregroundStyle(Self.words).padding(.bottom, 8)
                ForEach(lines) { row($0) }
            }
            .padding(EdgeInsets(top: 22, leading: 14, bottom: 4, trailing: 14))
            .frame(width: 244, alignment: .leading)
            .background(Color.white, in: RoundedRectangle(cornerRadius: 16, style: .continuous))
            .overlay(RoundedRectangle(cornerRadius: 16, style: .continuous).strokeBorder(Self.ink, lineWidth: 4))
            .padding(.top, 104)
            HStack {
                paw
                Spacer()
                paw
            }
            .padding(.horizontal, 10)
            .frame(width: 244)
            .padding(.top, 88)
        }
        .fixedSize()
        .accessibilityHidden(true)
    }

    private var paw: some View {
        RoundedRectangle(cornerRadius: 18)
            .fill(Self.fur)
            .strokeBorder(Self.ink, lineWidth: 4)
            .frame(width: 36, height: 38)
    }

    private func colour(_ t: Tone) -> Color {
        switch t {
        case .running: Color(red: 0.059, green: 0.353, blue: 0.620)
        case .needs: Color(red: 0.561, green: 0.278, blue: 0)
        case .ready: Color(red: 0.357, green: 0.373, blue: 0.365)
        case .done: Color(red: 0.102, green: 0.373, blue: 0.231)
        }
    }

    private func row(_ l: Line) -> some View {
        HStack(alignment: .top, spacing: 9) {
            Group {
                if l.tone == .ready { Circle().strokeBorder(colour(l.tone), lineWidth: 2) } else { Circle().fill(colour(l.tone)) }
            }
            .frame(width: 9, height: 9)
            .padding(.top, 4)
            VStack(alignment: .leading, spacing: 1) {
                Text(l.title).font(.system(size: 13, weight: .semibold)).foregroundStyle(Self.words)
                Text(l.text).font(.system(size: 12)).foregroundStyle(colour(l.tone))
            }
            .fixedSize(horizontal: false, vertical: true)
            Spacer(minLength: 0)
        }
        .padding(.vertical, 9)
        .overlay(alignment: .top) { Rectangle().fill(Color.black.opacity(0.1)).frame(height: 1) }
    }

    // MARK: The pictures

    static let list = SetupPicture(heading: "Your list", lines: [
        Line(title: "Slides for Monday’s client meeting", text: "Claude is working on it", tone: .running),
        Line(title: "Which logo goes on the cover?", text: "Claude is asking you", tone: .needs),
        Line(title: "Compare the three supplier quotes", text: "Ready to start", tone: .ready),
    ])
    static let added = SetupPicture(heading: "Your list", lines: [
        Line(title: "Plan a weekend trip", text: "Just added by your AI", tone: .done),
        Line(title: "Slides for Monday’s client meeting", text: "Ready to start", tone: .ready),
    ])
    static let everywhere = SetupPicture(heading: "One list, everywhere", lines: [
        Line(title: "This Mac", text: "Your list", tone: .done),
        Line(title: "Your phone", text: "The same list", tone: .done),
        Line(title: "Your other computer", text: "The same list", tone: .done),
    ])
    static let back = SetupPicture(heading: "Your list", lines: [
        Line(title: "Slides for Monday’s client meeting", text: "Ready to start", tone: .ready),
        Line(title: "Compare the three supplier quotes", text: "Ready to start", tone: .ready),
        Line(title: "And everything else", text: "Still here", tone: .done),
    ])
}

/// The dog's head, as in apps/mac/Icon/icon.svg, on its 64-unit grid.
private struct DogHead: View {
    var body: some View {
        Canvas { context, size in
            context.scaleBy(x: size.width / 64, y: size.width / 64)
            let ink = GraphicsContext.Shading.color(Color(red: 0.149, green: 0.137, blue: 0.122))
            let fur = GraphicsContext.Shading.color(Color(red: 0.890, green: 0.694, blue: 0.471))
            let ear = GraphicsContext.Shading.color(Color(red: 0.541, green: 0.353, blue: 0.204))
            for (path, fill) in [(Self.head, fur), (Self.left, ear), (Self.right, ear)] {
                context.fill(path, with: fill)
                context.stroke(path, with: ink, style: StrokeStyle(lineWidth: 1.5, lineJoin: .round))
            }
            for x in [25.5, 38.5] { context.fill(Self.ellipse(x, 19, 2.7, 2.7), with: ink) }
            context.fill(Self.ellipse(32, 27.5, 4.4, 3.3), with: ink)
        }
    }

    private static func ellipse(_ x: Double, _ y: Double, _ rx: Double, _ ry: Double) -> Path {
        Path(ellipseIn: CGRect(x: x - rx, y: y - ry, width: rx * 2, height: ry * 2))
    }

    /// Curves from a start: six numbers each, as in SVG's C.
    private static func curves(_ x: Double, _ y: Double, _ numbers: [Double]) -> Path {
        var p = Path()
        p.move(to: CGPoint(x: x, y: y))
        for i in stride(from: 0, to: numbers.count - 5, by: 6) {
            p.addCurve(to: CGPoint(x: numbers[i + 4], y: numbers[i + 5]),
                       control1: CGPoint(x: numbers[i], y: numbers[i + 1]),
                       control2: CGPoint(x: numbers[i + 2], y: numbers[i + 3]))
        }
        p.closeSubpath()
        return p
    }

    private static let head = curves(32, 4, [45, 4, 52, 11, 52, 22, 52, 35, 44, 42, 32, 42, 20, 42, 12, 35, 12, 22, 12, 11, 19, 4, 32, 4])
    private static let left = curves(20, 6, [9, 3, 3, 12, 3, 23, 3, 31, 6, 36, 10, 36, 16, 36, 16, 27, 17, 20, 18, 15, 22, 12, 20, 6])
    private static let right = curves(44, 6, [55, 3, 61, 12, 61, 23, 61, 31, 58, 36, 54, 36, 48, 36, 48, 27, 47, 20, 46, 15, 42, 12, 44, 6])
}

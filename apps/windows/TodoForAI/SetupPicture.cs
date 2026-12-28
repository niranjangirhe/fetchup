using System.Windows;
using System.Windows.Controls;
using System.Windows.Media;
using System.Windows.Shapes;

namespace TodoForAI;

/// <summary>The dog of the app's icon, holding a list: beside each step of
/// setup, showing what Fetchup is for. A drawing, so it keeps its own
/// colours in every theme, and screen readers skip it.</summary>
public sealed class SetupPicture : Canvas
{
    public enum Tone { Running, NeedsYou, Ready, Done }
    public sealed record Line(string Title, string Text, Tone Tone);

    const double Wide = 244;
    static readonly Brush Ink = Brush("#26231F"), Fur = Brush("#E3B178"), Words = Brush("#1B1B1B"), Rule = Brush("#E6E2DB");

    static Brush Brush(string colour)
    {
        var b = new SolidColorBrush((Color)ColorConverter.ConvertFromString(colour));
        b.Freeze();
        return b;
    }

    static Brush Of(Tone t) => t switch
    {
        Tone.Running => Brush("#0F5A9E"),
        Tone.NeedsYou => Brush("#8F4700"),
        Tone.Done => Brush("#1A5F3B"),
        _ => Brush("#5B5F5D"),
    };

    public SetupPicture()
    {
        Width = Wide;
        IsHitTestVisible = false;
        VerticalAlignment = VerticalAlignment.Center;
    }

    /// <summary>No names for screen readers: the page says it all.</summary>
    protected override System.Windows.Automation.Peers.AutomationPeer? OnCreateAutomationPeer() => null;

    public void Show(string heading, params Line[] lines)
    {
        Children.Clear();
        var rows = new StackPanel();
        rows.Children.Add(new TextBlock { Text = heading, FontSize = 13, FontWeight = FontWeights.Bold, Foreground = Words, Margin = new Thickness(0, 0, 0, 8) });
        foreach (var l in lines) rows.Children.Add(Row(l));
        var card = new Border
        {
            Width = Wide, Background = Brushes.White, BorderBrush = Ink, BorderThickness = new Thickness(4), CornerRadius = new CornerRadius(16),
            Padding = new Thickness(14, 22, 14, 4), Child = rows,
        };
        Add(new DogHead(), 38, 0);
        Add(card, 0, 104);
        Add(Paw(), 10, 88);
        Add(Paw(), Wide - 46, 88);
        card.Measure(new Size(Wide, double.PositiveInfinity));
        Height = 104 + card.DesiredSize.Height;
    }

    void Add(UIElement e, double x, double y)
    {
        SetLeft(e, x);
        SetTop(e, y);
        Children.Add(e);
    }

    static Rectangle Paw() => new() { Width = 36, Height = 38, RadiusX = 18, RadiusY = 18, Fill = Fur, Stroke = Ink, StrokeThickness = 4 };

    static Border Row(Line l)
    {
        var dot = new Ellipse { Width = 9, Height = 9, Margin = new Thickness(0, 5, 9, 0), VerticalAlignment = VerticalAlignment.Top };
        if (l.Tone == Tone.Ready) { dot.Stroke = Brush("#80868A"); dot.StrokeThickness = 2; }
        else dot.Fill = Of(l.Tone);
        DockPanel.SetDock(dot, Dock.Left);
        return new Border
        {
            BorderBrush = Rule, BorderThickness = new Thickness(0, 1, 0, 0), Padding = new Thickness(0, 9, 0, 9),
            Child = new DockPanel
            {
                Children =
                {
                    dot,
                    new StackPanel
                    {
                        Children =
                        {
                            new TextBlock { Text = l.Title, FontSize = 13, FontWeight = FontWeights.SemiBold, Foreground = Words, TextWrapping = TextWrapping.Wrap },
                            new TextBlock { Text = l.Text, FontSize = 12, Foreground = Of(l.Tone), TextWrapping = TextWrapping.Wrap },
                        },
                    },
                },
            },
        };
    }
}

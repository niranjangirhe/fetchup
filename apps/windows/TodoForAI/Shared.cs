using System;
using System.Collections.Generic;
using System.Linq;
using System.Windows;
using System.Windows.Controls;
using Microsoft.Win32;
using TodoForAI.Core;

namespace TodoForAI;

/// <summary>The app's own small settings, in HKCU\Software\Fetchup
/// (the items and the server config live in the todo data folder).</summary>
public static class AppSettings
{
    const string Key = @"Software\Fetchup";
    /// <summary>The key's name before 0.6; its settings are taken along.</summary>
    const string OldKey = @"Software\To-do for AI";

    static AppSettings()
    {
        try
        {
            using (var old = Registry.CurrentUser.OpenSubKey(OldKey))
            {
                if (old == null) return;
                using var now = Registry.CurrentUser.CreateSubKey(Key);
                foreach (var name in old.GetValueNames())
                    if (now.GetValue(name) == null) now.SetValue(name, old.GetValue(name)!, old.GetValueKind(name));
            }
            Registry.CurrentUser.DeleteSubKeyTree(OldKey, throwOnMissingSubKey: false);
        }
        catch (Exception e) { Updater.Log("settings: " + e.Message); }
    }

    /// <summary>The setup window was closed once; it doesn't open by itself
    /// again.</summary>
    public static bool SetupShown
    {
        get
        {
            using var k = Registry.CurrentUser.OpenSubKey(Key);
            return k?.GetValue("SetupShown") is int v && v != 0;
        }
        set
        {
            if (removed) return;
            using var k = Registry.CurrentUser.CreateSubKey(Key);
            k.SetValue("SetupShown", value ? 1 : 0, RegistryValueKind.DWord);
        }
    }

    /// <summary>A notification when an agent asks something.</summary>
    public static bool Notifications { get => Read("Notifications", 1) != 0; set => Write("Notifications", value ? 1 : 0); }

    /// <summary>Win+Alt+N opens Quick add from any app.</summary>
    public static bool QuickAddKey { get => Read("QuickAddKey", 1) != 0; set => Write("QuickAddKey", value ? 1 : 0); }

    /// <summary>The entry that opens the app at sign-in was written once,
    /// or the user chose; if it is missing now, it stays missing.</summary>
    public static bool StartupEntryWritten { get => Read("StartupEntryWritten", 0) != 0; set => Write("StartupEntryWritten", value ? 1 : 0); }

    /// <summary>The list window's last size; 0 before it was ever closed.</summary>
    public static (double Width, double Height, bool Maximised) ListSize
    {
        get => (Read("ListWidth", 0), Read("ListHeight", 0), Read("ListMaximised", 0) != 0);
        set
        {
            Write("ListWidth", (int)value.Width);
            Write("ListHeight", (int)value.Height);
            Write("ListMaximised", value.Maximised ? 1 : 0);
        }
    }

    /// <summary>A copy running beside the normal one for testing keeps its
    /// settings apart too.</summary>
    static string Name(string name) => AppState.SideBySide ? "Test " + name : name;

    static int Read(string name, int otherwise)
    {
        try
        {
            using var k = Registry.CurrentUser.OpenSubKey(Key);
            return k?.GetValue(Name(name)) as int? ?? otherwise;
        }
        catch (Exception) { return otherwise; }
    }

    static void Write(string name, int value)
    {
        if (removed) return; // a window closing after Uninstall
        try
        {
            using var k = Registry.CurrentUser.CreateSubKey(Key);
            k.SetValue(Name(name), value, RegistryValueKind.DWord);
        }
        catch (Exception e) { Updater.Log("settings: " + e.Message); }
    }

    static bool removed;

    public static void Remove()
    {
        removed = true;
        Registry.CurrentUser.DeleteSubKeyTree(Key, throwOnMissingSubKey: false);
    }
}

/// <summary>Text made in code, in one of the theme's colours; it follows
/// when the theme changes.</summary>
static class Colours
{
    public static TextBlock Text(string text, string brush, double size = 14)
    {
        var t = new TextBlock { Text = text, FontSize = size, TextWrapping = TextWrapping.Wrap };
        t.SetResourceReference(TextBlock.ForegroundProperty, brush);
        return t;
    }
}

/// <summary>The AI apps on this PC. Rebuilt whenever AppState changes, but
/// the keyboard focus stays where it was.</summary>
public abstract class AgentPanel : StackPanel
{
    protected readonly AppState State = AppState.Shared;

    protected AgentPanel()
    {
        Loaded += (_, _) => { State.Changed += Rebuild; Rebuild(); };
        Unloaded += (_, _) => State.Changed -= Rebuild;
    }

    void Rebuild()
    {
        var focused = Children.Count > 0 && IsKeyboardFocusWithin ? System.Windows.Automation.AutomationProperties.GetAutomationId((DependencyObject)System.Windows.Input.Keyboard.FocusedElement) : "";
        Children.Clear();
        if (State.Status?.Agents == null) Children.Add(Colours.Text("Looking for your AI apps…", "SecondaryTextBrush"));
        else Build();
        if (focused.Length > 0) Dispatcher.BeginInvoke(System.Windows.Threading.DispatcherPriority.Input, () => Find(this, focused)?.Focus());
    }

    static UIElement? Find(DependencyObject from, string id)
    {
        for (var i = 0; i < System.Windows.Media.VisualTreeHelper.GetChildrenCount(from); i++)
        {
            var child = System.Windows.Media.VisualTreeHelper.GetChild(from, i);
            if (child is UIElement e && System.Windows.Automation.AutomationProperties.GetAutomationId(e) == id) return e;
            if (Find(child, id) is { } found) return found;
        }
        return null;
    }

    protected abstract void Build();

    protected static T Named<T>(T control, string id, string name, string help = "") where T : UIElement
    {
        System.Windows.Automation.AutomationProperties.SetAutomationId(control, id);
        System.Windows.Automation.AutomationProperties.SetName(control, name);
        System.Windows.Automation.AutomationProperties.SetHelpText(control, help);
        return control;
    }
}

/// <summary>Setup: which apps to connect. A tick only chooses; "Continue"
/// connects. An app that is connected already is disconnected at once.</summary>
public sealed class AgentChecks : AgentPanel
{
    public AgentChoice? Choice { get; set; }

    protected override void Build()
    {
        foreach (var g in AgentGroup.From(State.Status!.Agents))
        {
            var group = g;
            var names = group.Problem ?? group.Names(group.Members);
            var words = new StackPanel { Children = { new TextBlock { Text = group.Name, FontSize = 15, FontWeight = FontWeights.SemiBold } } };
            if (names.Length > 0) words.Children.Add(Colours.Text(names, group.Problem != null ? "NeedsBrush" : "SecondaryTextBrush", 13));
            var box = Named(new CheckBox
            {
                IsChecked = group.Members.Any(a => Choice!.IsTicked(a)), IsEnabled = !State.Busy, Content = words,
                Padding = new Thickness(8, 0, 0, 0), VerticalContentAlignment = VerticalAlignment.Center,
            }, "setup " + group.Name, group.Name, names);
            box.Click += async (_, _) =>
            {
                var on = box.IsChecked == true;
                foreach (var a in group.Members) Choice!.Tick(a, on);
                if (!on && group.IsOn) await State.SetAgents(group.ToSwitch(false), false);
            };
            var card = new Border { Child = box, Padding = new Thickness(14, 10, 14, 10), Margin = new Thickness(0, 0, 0, 8) };
            card.SetResourceReference(StyleProperty, "Card");
            Children.Add(card);
        }
    }
}

/// <summary>Settings › AI apps: a switch per app, which acts at once.</summary>
public sealed class AgentRows : AgentPanel
{
    readonly HashSet<string> open = [];

    protected override void Build()
    {
        var groups = AgentGroup.From(State.Status!.Agents);
        foreach (var g in groups)
        {
            var group = g;
            var right = new StackPanel { Orientation = Orientation.Horizontal };
            if (group.NeedGuide.Count > 0)
            {
                var add = Named(new Button { Content = "Add guide", IsEnabled = !State.Busy, Margin = new Thickness(0, 0, 12, 0),
                    ToolTip = $"Installs a short guide that teaches {group.Name} to use the list well" }, "guide " + group.Name, "Add the guide to " + group.Name);
                add.SetResourceReference(StyleProperty, "StandardButton");
                add.Click += async (_, _) => await State.SetAgents(group.NeedGuide, true);
                right.Children.Add(add);
            }
            if (group.HasParts)
            {
                var choose = Named(new Button { Content = open.Contains(group.Name) ? "Hide" : "Choose", FontSize = 13, Margin = new Thickness(0, 0, 14, 0) },
                    "choose " + group.Name, $"Choose which parts of {group.Name}");
                choose.SetResourceReference(StyleProperty, "TextLink");
                choose.Click += (_, _) =>
                {
                    if (!open.Remove(group.Name)) open.Add(group.Name);
                    State.Touch();
                };
                right.Children.Add(choose);
            }
            var says = group.Says(State.ToReopen);
            var on = Named(new CheckBox { IsChecked = group.IsOn, IsEnabled = !State.Busy }, "switch " + group.Name, group.Name, says);
            on.SetResourceReference(StyleProperty, "Switch");
            on.Click += async (_, _) => await State.SetAgents(group.ToSwitch(on.IsChecked == true), on.IsChecked == true);
            right.Children.Add(on);
            var row = new SettingRow { Title = group.Name, Text = says, IsWarning = group.IsWarning(State.ToReopen), Content = right };
            if (!group.HasParts) row.ToolTip = group.Members[0].ConfigPath;
            Children.Add(row);
            if (!open.Contains(group.Name)) continue;
            foreach (var a in group.Members)
            {
                var agent = a;
                var part = Named(new CheckBox { IsChecked = agent.Configured, IsEnabled = !State.Busy }, "part " + agent.Agent, agent.Name, agent.ConfigPath);
                part.SetResourceReference(StyleProperty, "Switch");
                part.Click += async (_, _) => await State.SetAgents([agent], part.IsChecked == true);
                Children.Add(new SettingRow { Title = group.PartName(agent), Text = agent.Problem ?? agent.ConfigPath, IsWarning = agent.Problem != null,
                    Content = part, Margin = new Thickness(24, 0, 0, 4) });
            }
        }
        var others = AgentGroup.NotHere(State.Status!.Agents);
        if (others.Length > 0)
        {
            var also = Colours.Text((groups.Count == 0 ? "Fetchup works with " : "Fetchup also works with ") + others
                + ". " + (others.Contains(" and ") ? "They show" : "It shows") + " up here once installed on this PC.", "SecondaryTextBrush", 13);
            also.Margin = new Thickness(0, 12, 0, 0);
            Children.Add(also);
        }
    }
}

/// <summary>The last action's error or message, under a window's content.</summary>
public sealed class ResultLine : TextBlock
{
    readonly AppState state = AppState.Shared;

    public ResultLine()
    {
        TextWrapping = TextWrapping.Wrap;
        Margin = new Thickness(0, 8, 0, 0);
        Loaded += (_, _) => { state.Changed += Update; Update(); };
        Unloaded += (_, _) => state.Changed -= Update;
    }

    void Update()
    {
        if (state.LastError is { } e)
        {
            Text = "⚠ " + e;
            SetResourceReference(ForegroundProperty, "ErrorBrush");
            Visibility = Visibility.Visible;
        }
        else if (state.Message is { } m)
        {
            Text = "✓ " + m;
            SetResourceReference(ForegroundProperty, "DoneBrush");
            Visibility = Visibility.Visible;
        }
        else
        {
            Visibility = Visibility.Collapsed;
        }
    }
}

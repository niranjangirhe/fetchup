using System;
using System.Collections.Generic;
using System.Linq;

namespace TodoForAI.Core;

public sealed record AgentStatus(
    string Agent,
    string Name,
    bool Installed,
    bool Configured,
    string ConfigPath,
    string? Problem,
    // Set up, but without the guide for agents (from before 0.6).
    bool NeedsGuide = false)
{
    /// <summary>What Set up would do something for.</summary>
    public bool WantsSetup => (Installed && !Configured) || NeedsGuide;
}

/// <summary>Which agents "Set up" connects: every installed one, unless the
/// user unticks it first.</summary>
public sealed class AgentChoice
{
    readonly HashSet<string> leftOut = [];

    public event Action? Changed;

    public bool IsTicked(AgentStatus a) => a.Configured || (a.Installed && !leftOut.Contains(a.Agent));

    public void Tick(AgentStatus a, bool ticked)
    {
        if (ticked ? leftOut.Remove(a.Agent) : leftOut.Add(a.Agent)) Changed?.Invoke();
    }

    public List<AgentStatus> ToSetUp(IEnumerable<AgentStatus>? agents) =>
        (agents ?? []).Where(a => a.WantsSetup && IsTicked(a)).ToList();
}

/// <summary>What people see as one app: Claude has a chat and Claude Code,
/// Antigravity an app and an IDE, and each of these is connected by itself.</summary>
public sealed class AgentGroup
{
    static readonly (string Name, (string Agent, string Part)[] Parts)[] families =
    [
        ("Claude", [("claude-desktop", "Chat"), ("claude-code", "Claude Code")]),
        ("Codex", [("codex", "Codex")]),
        ("Antigravity", [("antigravity", "App"), ("antigravity-ide", "IDE")]),
    ];

    readonly (string Agent, string Part)[] parts;

    AgentGroup(string name, (string, string)[] parts, List<AgentStatus> members)
    {
        (this.parts, Members) = (parts, members);
        // With only the IDE there, "Antigravity" would be the wrong name.
        Name = name == "Antigravity" && members.Count == 1 ? members[0].Name : name;
    }

    public string Name { get; }
    /// <summary>The ones on this PC.</summary>
    public IReadOnlyList<AgentStatus> Members { get; }
    public bool HasParts => Members.Count > 1;
    public string PartName(AgentStatus a) => parts.First(p => p.Agent == a.Agent).Part;

    public bool IsOn => Members.Any(a => a.Configured);
    public string? Problem => Members.Select(a => a.Problem).FirstOrDefault(p => p != null);
    public List<AgentStatus> NeedGuide => Members.Where(a => a.NeedsGuide).ToList();

    /// <summary>"Chat and Claude Code": which parts these are; "" if the
    /// name says it.</summary>
    public string Names(IEnumerable<AgentStatus> of)
    {
        var names = of.Select(PartName).ToList();
        return names.Count == 0 || (names.Count == 1 && !HasParts && Name != "Claude") ? "" : Wording.AllOf(names);
    }

    /// <summary>Under the name in Settings.</summary>
    public string Says(ICollection<string> toReopen)
    {
        if (Problem is { } problem) return problem;
        var on = Members.Where(a => a.Configured).ToList();
        if (on.Count == 0) return "Not connected";
        if (on.Any(a => toReopen.Contains(a.Agent))) return $"Quit {Name} and open it again to finish";
        if (NeedGuide.Count > 0) return "Works, but doesn’t have the guide for AI apps yet";
        return Names(on) is { Length: > 0 } names ? (on.Count < Members.Count ? "Only " : "") + names : "Connected";
    }

    public bool IsWarning(ICollection<string> toReopen) =>
        Problem != null || Members.Any(a => a.Configured && toReopen.Contains(a.Agent));

    /// <summary>What a click on the app's switch changes.</summary>
    public List<AgentStatus> ToSwitch(bool on) => Members.Where(a => on ? a.Installed && !a.Configured : a.Configured).ToList();

    /// <summary>The apps on this PC.</summary>
    public static List<AgentGroup> From(IEnumerable<AgentStatus>? agents)
    {
        var there = (agents ?? []).Where(a => a.Installed || a.Configured).ToList();
        var known = families.Select(f => new AgentGroup(f.Name, f.Parts,
            f.Parts.SelectMany(p => there.Where(a => a.Agent == p.Agent)).ToList())).Where(g => g.Members.Count > 0);
        // One that this app doesn't know yet, from a newer `todo`.
        var others = there.Where(a => !families.Any(f => f.Parts.Any(p => p.Agent == a.Agent)))
            .Select(a => new AgentGroup(a.Name, [(a.Agent, a.Name)], [a]));
        return [.. known, .. others];
    }

    /// <summary>"Codex and Antigravity": the ones that aren't on this PC.</summary>
    public static string NotHere(IEnumerable<AgentStatus>? agents)
    {
        var here = From(agents).SelectMany(g => g.Members).Select(a => a.Agent).ToHashSet();
        return Wording.AllOf(families.Where(f => !f.Parts.Any(p => here.Contains(p.Agent))).Select(f => f.Name).ToList());
    }
}

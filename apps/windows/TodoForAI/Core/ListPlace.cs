using System;
using System.Collections.Generic;
using System.Globalization;
using System.Text.Json;

namespace TodoForAI.Core;

/// <summary>The two places a list can be (docs/DATABASE-SETTINGS-PLAN.md).</summary>
public enum ListPlace { ThisPc, Online }

public static class ListPlaces
{
    public static readonly ListPlace[] All = [ListPlace.ThisPc, ListPlace.Online];

    /// <summary>`database` as `todo status --json` gives it.</summary>
    public static ListPlace From(string? database) =>
        database is null or "" or "local" ? ListPlace.ThisPc : ListPlace.Online;

    /// <summary>In the tray icon's menu.</summary>
    public static string Title(this ListPlace p) => p == ListPlace.ThisPc ? "On this PC" : "Online";

    /// <summary>Inside a sentence: "They are safe in the list on this PC".</summary>
    public static string Phrase(this ListPlace p) => p switch
    {
        ListPlace.ThisPc => "the list on this PC",
        _ => "your online list",
    };

    public static string PhraseStart(this ListPlace p) => char.ToUpperInvariant(p.Phrase()[0]) + p.Phrase()[1..];

    /// <summary>"no to-dos", "1 to-do", "24 to-dos".</summary>
    public static string ToDos(int n) => n == 0 ? "no to-dos" : n == 1 ? "1 to-do" : $"{n} to-dos";
}

/// <summary>What `todo status --json` says about where the list is.</summary>
public sealed record ListStatus(ListPlace Place, bool Running, string? Database = null, string? Provider = null,
    string? OnlineAddress = null, string? Problem = null, string? ProblemDetail = null)
{
    public bool IsFine => Running && Problem == null;

    /// <summary>The online list is on Fetchup's web version on a host, not in
    /// a database.</summary>
    public bool IsOnWebServer => DatabaseTarget.KindOf(OnlineAddress ?? "") == TargetKind.WebServer;

    /// <summary>The user's list that isn't in use: on this PC, or online if
    /// one was used before.</summary>
    public ListPlace? Other => Place switch
    {
        ListPlace.Online => ListPlace.ThisPc,
        ListPlace.ThisPc when !string.IsNullOrEmpty(OnlineAddress) => ListPlace.Online,
        _ => null,
    };
}

/// <summary>What `todo config test|set database … --json` and `todo copy …
/// --json` print: the counts, or why it didn't work.</summary>
public sealed record DatabaseAnswer(bool Ok, int Items = 0, int Skipped = 0, int Projects = 0, string? Provider = null,
    string? Code = null, string? Message = null, string? Detail = null, bool Upgrade = false)
{
    /// <summary>Changes made on this PC aren't online yet.</summary>
    public bool IsUnsent => !Ok && Code == "unsent";
    public static DatabaseAnswer Failed(string message) => new(false, Message: message);
}

public enum TargetKind { Unknown, WebServer, Database }

/// <summary>An online list as typed in: the address of a web server or of a
/// database, or the parts of the latter. Which of them it is shows from the
/// address, so nobody has to know the difference first.</summary>
public sealed class DatabaseTarget : Observable
{
    bool usesParts, secretMoved;
    string address = "", host = "", port = "", database = "", user = "", password = "";

    public DatabaseTarget(string? savedAddress = null)
    {
        SavedAddress = savedAddress ?? "";
        address = SavedAddress;
    }

    /// <summary>The address whose password `todo` has.</summary>
    public string SavedAddress { get; }

    public bool UsesParts { get => usesParts; set { if (Set(ref usesParts, value)) RaiseKind(); } }
    public bool IsWhole => !usesParts;

    public TargetKind Kind => usesParts ? TargetKind.Database : KindOf(address);
    public bool IsUnknown => Kind == TargetKind.Unknown;
    public bool IsKnown => !IsUnknown;
    public bool IsWebServer => Kind == TargetKind.WebServer;
    public bool IsDatabase => Kind == TargetKind.Database;
    /// <summary>A database whose address was recognised.</summary>
    public bool IsDatabaseAddress => IsDatabase && !usesParts;

    /// <summary>The same rules as `todo` (internal/weblist, Is).</summary>
    public static TargetKind KindOf(string address)
    {
        var s = address.Trim();
        if (s.StartsWith("psql ", StringComparison.Ordinal)) return TargetKind.Database;
        var at = s.IndexOf("://", StringComparison.Ordinal);
        if (at >= 0)
        {
            if (s.Length == at + 3) return TargetKind.Unknown; // still typing
            return s[..at].Trim('\'', '"').ToLowerInvariant() switch
            {
                "https" or "http" => TargetKind.WebServer,
                "postgresql" or "postgres" => TargetKind.Database,
                _ => TargetKind.Unknown,
            };
        }
        var host = s.Split('/')[0];
        return host.Contains('.') && !host.EndsWith('.') && host.IndexOfAny([' ', '@', '\'', '"', '=']) < 0
            ? TargetKind.WebServer : TargetKind.Unknown;
    }

    void RaiseKind()
    {
        foreach (var n in new[] { nameof(IsWhole), nameof(Kind), nameof(IsUnknown), nameof(IsKnown), nameof(IsWebServer), nameof(IsDatabase),
                     nameof(IsDatabaseAddress), nameof(SecretLabel), nameof(SecretHelp), nameof(HasSecretHelp), nameof(PasswordHint) })
            Raise(n);
    }

    public string Address
    {
        get => address;
        set
        {
            var (shown, secret) = Split(value);
            Set(ref address, shown);
            // The text box still has what was pasted, also when the part
            // that stays is the same as before.
            if (shown != value) Raise(nameof(Address));
            if (secret != null) Password = secret;
            secretMoved = secret != null || (secretMoved && password.Length > 0);
            RaiseKind();
        }
    }

    public string Host { get => host; set => Set(ref host, value); }
    public string Port { get => port; set => Set(ref port, value); }
    public string Database { get => database; set => Set(ref database, value); }
    public string User { get => user; set => Set(ref user, value); }
    public string Password { get => password; set => Set(ref password, value ?? ""); }

    public bool IsEmpty => (usesParts ? host : address).Trim().Length == 0;

    /// <summary>`todo` has the key or password for this address.</summary>
    bool IsSaved => !usesParts && !IsEmpty && address == SavedAddress;

    /// <summary>There is enough to try it. Of a database in parts `todo` may
    /// know the password, and says so if not.</summary>
    public bool IsReady => IsKnown && !IsEmpty && (password.Length > 0 || IsSaved || usesParts);

    public string PasswordHint => IsSaved ? "Saved (leave empty to keep)" : "";
    public string SecretLabel => IsWebServer ? "Access key" : "Password";
    public string SecretHelp =>
        IsWebServer ? "The key you use to sign in on that page."
        : IsDatabaseAddress && secretMoved ? "Taken out of the address you pasted, so nobody can read it on your screen." : "";
    public bool HasSecretHelp => SecretHelp.Length > 0;

    /// <summary>What `todo … --stdin` reads.</summary>
    public string Json
    {
        get
        {
            var o = new Dictionary<string, object>();
            if (usesParts)
            {
                o["host"] = host;
                o["user"] = user;
                o["database"] = database;
                // -1 is refused with a clear message.
                if (port.Trim().Length > 0)
                    o["port"] = int.TryParse(port.Trim(), NumberStyles.None, CultureInfo.InvariantCulture, out var p) ? p : -1;
            }
            else o["address"] = address;
            if (password.Length > 0) o["password"] = password;
            return JsonSerializer.Serialize(o);
        }
    }

    /// <summary>Without the password, so it can't end up in a log.</summary>
    public override string ToString() => usesParts ? host : address;

    /// <summary>Takes a password that was pasted with the address out of it,
    /// so it doesn't stay readable on the screen.</summary>
    static (string Address, string? Password) Split(string text)
    {
        var scheme = text.IndexOf("://", StringComparison.Ordinal);
        var at = text.LastIndexOf('@');
        if (scheme < 0 || at < scheme + 3) return (text, null);
        var colon = text.IndexOf(':', scheme + 3, at - scheme - 3);
        if (colon < 0) return (text, null);
        var raw = text[(colon + 1)..at];
        // Supabase's placeholder isn't a password.
        var isSecret = raw.Length > 0 && !raw.Equals("[YOUR-PASSWORD]", StringComparison.OrdinalIgnoreCase);
        return (text[..colon] + text[at..], isSecret ? Uri.UnescapeDataString(raw) : null);
    }
}

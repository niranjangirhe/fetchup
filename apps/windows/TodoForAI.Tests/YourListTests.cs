using System;
using System.Collections.Generic;
using System.Linq;
using System.Threading.Tasks;
using TodoForAI.Core;
using static TodoForAI.Tests.Program;

namespace TodoForAI.Tests;

/// <summary>`todo` with one or two lists, as Settings › Your list sees it.</summary>
sealed class FakeLists : IListWork
{
    public YourListModel Page = null!;
    public ListStatus Now = new(ListPlace.ThisPc, true);
    public readonly List<string> Calls = [];
    public readonly Dictionary<string, DatabaseAnswer> Answers = [];
    public string LastJson = "";
    public TaskCompletionSource? Gate;
    public bool IsEmpty;

    public YourListModel Open()
    {
        Page = new YourListModel(this, () => IsEmpty);
        Page.Opened();
        Page.SetStatus(Now, false);
        return Page;
    }

    async Task<DatabaseAnswer> Do(string call, DatabaseTarget? target)
    {
        Calls.Add(call);
        if (target != null) LastJson = target.Json;
        if (Gate != null) await Gate.Task;
        else await Task.Yield();
        return Answers.GetValueOrDefault(call) ?? new DatabaseAnswer(true);
    }

    async Task<DatabaseAnswer> Move(string call, DatabaseTarget? target, Func<ListStatus> then)
    {
        Page.SetStatus(Now, true);
        var a = await Do(call, target);
        if (a.Ok) Now = then();
        Page.SetStatus(Now, false);
        return a;
    }

    public Task<DatabaseAnswer> TestDatabase(ListPlace p, DatabaseTarget? t) => Do("test " + p, t);
    public Task<DatabaseAnswer> CountNew(ListPlace p, DatabaseTarget? t) => Do("count " + p, t);
    public Task<DatabaseAnswer> CopyFrom(ListPlace p, DatabaseTarget? t, bool dryRun) => Do((dryRun ? "look " : "copy ") + p, t);
    public Task<DatabaseAnswer> UseDatabase(ListPlace p, DatabaseTarget? t, bool leaveUnsent, bool upgrade) =>
        Move("use " + p + (leaveUnsent ? " anyway" : "") + (upgrade ? " upgrading" : ""), t, () => p == ListPlace.Online
        ? new ListStatus(p, true, "db.example.com", "Neon", t!.Address)
        : new ListStatus(p, true, OnlineAddress: Now.OnlineAddress));
    public Task StartServer() { Calls.Add("start"); return Task.CompletedTask; }
    public Task RestartServer() { Calls.Add("restart"); return Task.CompletedTask; }
    public string Take() { var s = string.Join(", ", Calls); Calls.Clear(); return s; }
}

static class YourListTests
{
    const string Address = "postgresql://me@db.example.com/x";

    public static async Task All()
    {
        Targets();
        Status();
        await SwitchAndBring();
        await SwitchOnly();
        await InSetup();
        await Failures();
        await CopyFailsAfterSwitch();
        await UnsentChanges();
        SyncCard();
        await ChangeSaved();
        await Offer();
        await CopySection();
        await WindowClosed();
        Questions();
        Pausing();
    }

    static void Targets()
    {
        var t = new DatabaseTarget();
        Check(t.IsEmpty && t.IsWhole && t.IsUnknown && !t.IsReady);
        var raised = 0;
        t.PropertyChanged += (_, e) => { if (e.PropertyName == nameof(t.Address)) raised++; };
        t.Address = "postgresql://me:p%40ss@db.example.com/x?sslmode=require";
        Same(t.Address, "postgresql://me@db.example.com/x?sslmode=require");
        Same(t.Password, "p@ss");
        Same(t.Json, """{"address":"postgresql://me@db.example.com/x?sslmode=require","password":"p@ss"}""");
        Check(!t.ToString().Contains("p@ss"));
        // Pasted again: the text box has the password until it is told.
        raised = 0;
        t.Address = "postgresql://me:other@db.example.com/x?sslmode=require";
        Same(raised, 1);
        Same(t.Password, "other");
        t = new DatabaseTarget { Address = "postgresql://me:[YOUR-PASSWORD]@db.example.com/x" };
        Same(t.Address, "postgresql://me@db.example.com/x");
        Same(t.Password, "");
        // Not a password: the port, and a colon after the @.
        t = new DatabaseTarget { Address = "postgresql://me@db.example.com:5432/x" };
        Same(t.Address, "postgresql://me@db.example.com:5432/x");
        t.Address = "me:x@y"; // no scheme yet
        Same(t.Address, "me:x@y");
        // A password with an @ that wasn't escaped.
        t = new DatabaseTarget { Address = "postgresql://me:a@b@db.example.com/x" };
        Same(t.Password, "a@b");
        Same(t.Address, "postgresql://me@db.example.com/x");
        t.Password = null!;
        Same(t.Password, "");

        t = new DatabaseTarget { UsesParts = true, Host = "h", User = "u", Database = "d" };
        Same(t.Json, """{"host":"h","user":"u","database":"d"}""");
        t.Port = " 6543 ";
        Check(t.Json.Contains("\"port\":6543"));
        t.Port = "abc";
        Check(t.Json.Contains("\"port\":-1"));
        t = new DatabaseTarget(Address);
        Same(t.PasswordHint, "Saved (leave empty to keep)");
        t.Address += "y";
        Same(t.PasswordHint, "");

        // What it is shows from the address: the same rules as in `todo`.
        foreach (var (address, kind) in new[]
                 {
                     ("https://list.onrender.com", TargetKind.WebServer), (" HTTPS://list.onrender.com/items/td_abc123 ", TargetKind.WebServer),
                     ("list.onrender.com", TargetKind.WebServer), ("list.onrender.com/mcp", TargetKind.WebServer),
                     ("postgresql://me:x@db.example.com/list", TargetKind.Database), ("psql 'postgresql://me@db.example.com/list'", TargetKind.Database),
                     ("https://", TargetKind.Unknown), ("list.", TargetKind.Unknown), ("me@db.example.com", TargetKind.Unknown), ("", TargetKind.Unknown),
                 })
            Same(DatabaseTarget.KindOf(address), kind, address);
        t = new DatabaseTarget { Address = "https://list.onrender.com" };
        Check(t.IsWebServer && t.IsKnown && !t.IsReady && t.HasSecretHelp);
        Same(t.SecretLabel, "Access key");
        t.Password = "key";
        Check(t.IsReady);
        Same(t.Json, """{"address":"https://list.onrender.com","password":"key"}""");
        t = new DatabaseTarget { Address = Address };
        Check(t.IsDatabaseAddress && !t.HasSecretHelp && !t.IsReady);
        Same(t.SecretLabel, "Password");
        t.Address = "postgresql://me:pw@db.example.com/x";
        Check(t.IsReady && t.SecretHelp.StartsWith("Taken out of the address"));
        t.UsesParts = true;
        Check(t.IsDatabase && !t.IsDatabaseAddress && !t.IsReady && !t.HasSecretHelp);
        t.Host = "h";
        Check(t.IsReady);
        Check(new DatabaseTarget(Address).IsReady, "a saved password is enough");
    }

    static void Status()
    {
        var f = new FakeLists();
        var m = new YourListModel(f, () => false);
        Same(m.StatusNotice.Text, "Checking…");
        Check(!m.IsFree && !m.ShowsThisPc && !m.ShowsOnline);
        Same(ListPlaces.From("local"), ListPlace.ThisPc);
        Same(ListPlaces.From(null), ListPlace.ThisPc);
        Same(ListPlaces.From("db.example.com"), ListPlace.Online);

        void Says(ListStatus s, bool good, string heading, string text, string button)
        {
            m.SetStatus(s, false);
            Same(m.StatusNotice.IsGood, good);
            Same(m.StatusNotice.Heading, heading);
            Same(m.StatusNotice.Text, text);
            Same(m.StatusNotice.Button, button);
        }
        var pc = new ListStatus(ListPlace.ThisPc, true);
        var online = pc with { Place = ListPlace.Online, Database = "db.example.com", Provider = "Neon" };
        Says(pc, true, "Your list is on this PC", "Only this computer can use it.", "");
        Says(pc with { Running = false }, false, "Your list is stopped", "Your AI apps can’t use it until you start it again. Nothing was lost.", "Start");
        _ = m.StatusNotice.Press();
        Same(f.Take(), "start");
        Says(online, true, "Your list is online", "In Neon, at db.example.com.", "");
        Says(online with { Provider = null }, true, "Your list is online", "At db.example.com.", "");
        Says(online with { Problem = "It doesn't answer.", ProblemDetail = "dial tcp" }, false, "Can’t open your online list",
            "It doesn't answer. It keeps trying, and nothing was lost.", "Try again");
        Check(m.StatusNotice.HasDetail && m.ShowsOnline && m.SwitchBackText.StartsWith("You can use it meanwhile"));
        // The same news again keeps the notice, with its open details.
        var notice = m.StatusNotice;
        notice.ShowsDetail = true;
        m.SetStatus(online with { Problem = "It doesn't answer.", ProblemDetail = "dial tcp" }, false);
        Check(ReferenceEquals(notice, m.StatusNotice));
        m.SetStatus(online with { Problem = "It doesn't answer.", ProblemDetail = "dial tcp" }, true);
        Check(!notice.CanPress);
        _ = notice.Press();
        Same(f.Take(), "");
        m.SetStatus(online with { Problem = "It doesn't answer.", ProblemDetail = "dial tcp" }, false);
        _ = notice.Press();
        Same(f.Take(), "restart");
    }

    static async Task SwitchAndBring()
    {
        var f = new FakeLists();
        var m = f.Open();
        Check(m.ShowsThisPc && !m.ShowsOnline && !m.IsConnecting);
        m.BeginConnect();
        Same(m.Choice, ListPlace.Online);
        Check(m.ShowsConnect && !m.CanConnect);
        m.Target.Address = "postgresql://me:secret@db.example.com/x";
        Check(m.CanConnect);
        f.Answers["count Online"] = new(true, Items: 3);
        await m.Connect();
        Same(f.Take(), "test Online, count Online");
        Check(f.LastJson.Contains("secret"));
        var q = m.Question!;
        Same(q.Heading, "Bring your 3 to-dos along?");
        Same(q.There, "The online list is empty.");
        Same((q.Button, q.OtherButton), ("Bring them along", "Start empty"));
        Check(q.CanBring && q.Bring && !m.ShowsConnect);
        // Nothing else can be begun under the question.
        await m.SwitchBack();
        Same(m.Choice, ListPlace.Online);
        m.Cancel();
        Check(!m.HasQuestion && f.Take() == "" && f.Now.Place == ListPlace.ThisPc && m.ShowsConnect, "back in the form");

        await m.Connect();
        f.Take();
        f.Answers["copy ThisPc"] = new(true, Items: 3);
        f.Gate = new();
        var go = m.Go();
        Same(m.Working, "Switching…");
        Check(!m.CanChoose && !m.IsFree && !m.HasQuestion && !m.ShowsWorking, "the form shows it");
        m.CancelConnect();
        Check(m.IsConnecting);
        f.Gate.SetResult(); f.Gate = null;
        await go;
        Same(f.Take(), "use Online, copy ThisPc");
        Same(m.Moved!.Text, "Switched, and copied 3 to-dos.");
        Check(m.HasMoved && m.ShowsOnline && !m.IsConnecting && m.IsFree && !m.HasResult);
        Same(m.Target.Password, "", "the password is forgotten");
        Same(m.Target.PasswordHint, "Saved (leave empty to keep)");
        Same(m.SavedTitle, "Address and password");
        m.BeginConnect();
        Check(!m.HasMoved && m.IsConnecting);
        m.CancelConnect();
        Same(m.Choice, ListPlace.Online);
    }

    static async Task SwitchOnly()
    {
        var f = new FakeLists { Now = new(ListPlace.Online, true, "db.example.com", null, Address) };
        var m = f.Open();
        f.Answers["test ThisPc"] = new(true, Items: 5);
        f.Answers["count ThisPc"] = new(true, Items: 2);
        await m.SwitchBack();
        Check(!m.HasResult, "nothing to say about this PC's own list");
        Check(!m.Question!.Bring, "not chosen beforehand for an unrelated list");
        Same((m.Question.Button, m.Question.OtherButton), ("Only switch", "Bring them along"));
        f.Take();
        await m.Go();
        Same(f.Take(), "use ThisPc");
        Same(m.Moved!.Text, "Switched. Nothing was copied.");
        Same(m.Current, ListPlace.ThisPc);

        // The other answer; and Cancel leaves all as it is.
        f = new FakeLists { Now = new(ListPlace.Online, true, "db.example.com", null, Address) };
        m = f.Open();
        f.Answers["count ThisPc"] = new(true, Items: 2);
        f.Answers["test ThisPc"] = new(true, Items: 5);
        await m.SwitchBack();
        m.Cancel();
        Check(m.Choice == ListPlace.Online && !m.HasQuestion);
        await m.SwitchBack();
        f.Take();
        await m.Go(other: true);
        Same(f.Take(), "use ThisPc, copy Online");
    }

    static async Task InSetup()
    {
        // Nothing to leave behind: switches without a question.
        var f = new FakeLists();
        var m = f.Open();
        m.BeginConnect();
        m.Target.Address = Address;
        m.Target.Password = "x";
        f.Answers["test Online"] = new(true, Items: 12);
        await m.Connect();
        Same(f.Take(), "test Online, count Online, use Online");
        Check(!m.HasQuestion && m.HasMoved && m.Current == ListPlace.Online);
        Same(m.Moved!.Text, "Connected. This list has 12 to-dos.");

        // A connection that fails keeps what was typed.
        f = new FakeLists();
        m = f.Open();
        m.BeginConnect();
        m.Target.Address = Address;
        m.Target.Password = "x";
        f.Answers["test Online"] = new(false, Message: "It doesn’t answer.");
        await m.Connect();
        Same(f.Take(), "test Online");
        Check(m.HasResult && m.Target.Address == Address && m.Target.Password == "x" && m.Current == ListPlace.ThisPc);
        f.Answers.Clear();
        f.Answers["use Online"] = new(false, Message: "It stopped.");
        await m.Connect();
        Check(m.Result!.Text == "It stopped." && !m.HasMoved && m.Current == ListPlace.ThisPc);
        f.Answers.Clear();
        await m.Connect();
        Same(m.Moved!.Text, "Connected. This list has no to-dos yet.");

        // To-dos here, all there already, or unreadable: asks.
        foreach (var count in new DatabaseAnswer[] { new(true, Items: 2), new(true, Skipped: 2), new(false, Message: "no") })
        {
            f = new FakeLists();
            m = f.Open();
            m.BeginConnect();
            m.Target.Address = Address;
        m.Target.Password = "x";
            f.Answers["count Online"] = count;
            await m.Connect();
            Check(m.HasQuestion && m.Current == ListPlace.ThisPc);
        }

        // An older version made the list: says so, also with nothing to
        // leave behind.
        f = new FakeLists();
        m = f.Open();
        m.BeginConnect();
        m.Target.Address = Address;
        m.Target.Password = "x";
        f.Answers["test Online"] = new(true, Items: 3, Upgrade: true);
        await m.Connect();
        Check(m.HasQuestion && m.Question!.Upgrades && m.Current == ListPlace.ThisPc);
        Check(m.Question!.UpgradeText.Contains("older versions can’t open it"));
        m.Cancel();
        f.Answers["count Online"] = new(false, Message: "older");
        await m.Connect();
        Check(m.Question!.Nothing.Contains("switch first") && !m.Question.CanBring);
        f.Take();
        await m.Go();
        Same(f.Take(), "use Online upgrading");
        f = new FakeLists();
        m = f.Open();
        m.BeginConnect();
        m.Target.Address = Address;
        m.Target.Password = "x";
        f.Answers["count Online"] = new(true, Items: 1);
        await m.Connect();
        Check(!m.Question!.Upgrades);

        // Settings and setup are both open: closing one keeps the other's.
        m.Cancel();
        m.Opened();
        m.Closed();
        Same(m.Target.Address, Address);
        m.Closed();
        Check(m.Target.IsEmpty);
    }

    static async Task Failures()
    {
        var f = new FakeLists();
        var m = f.Open();
        m.BeginConnect();
        await m.Connect(); // nothing typed
        Same(f.Take(), "");
        m.Target.Address = Address;
        m.Target.Password = "x";
        f.Answers["count Online"] = new(true, Items: 1);
        f.Answers["test Online"] = new(false, Code: "wrong_password", Message: "The password is wrong.", Detail: "FATAL: 28P01");
        await m.Connect();
        Same(f.Take(), "test Online");
        Check(!m.HasQuestion);
        Same(m.Result!.Text, "The password is wrong.");
        Same(m.Result.Then, "Nothing changed; you are still using the same list.");
        Same(m.Result.Detail, "FATAL: 28P01");
        m.Target.Password = "y";
        Check(!m.HasResult, "typing takes the result away");
        f.Answers["test Online"] = new(true, Items: 24);
        f.Answers["use Online"] = new(false, Message: "The database stopped answering.");
        await m.Connect();
        await m.Go();
        Same(m.Result!.Text, "The database stopped answering.");
        Check(m.Current == ListPlace.ThisPc && m.ShowsConnect && !m.ShowsResult && !m.HasMoved && m.IsFree);
        Same(m.Target.Address, Address, "what was typed stays");
        Same(m.Target.Password, "y");
        // The own to-dos can't be read: say so, and switch without them.
        f.Answers["count Online"] = new(false, Message: "no");
        await m.Connect();
        Check(!m.Question!.CanBring && m.Question.Nothing.StartsWith("Your to-dos in the list on this PC can’t be read right now"));
    }

    static async Task CopyFailsAfterSwitch()
    {
        var f = new FakeLists();
        var m = f.Open();
        m.BeginConnect();
        m.Target.Address = Address;
        m.Target.Password = "x";
        f.Answers["count Online"] = new(true, Items: 1);
        f.Answers["copy ThisPc"] = new(false, Message: "The database stopped answering.", Detail: "EOF");
        await m.Connect();
        Same((m.Question!.Heading, m.Question.Button), ("Bring your to-do along?", "Bring it along"));
        f.Take();
        await m.Go();
        Same(m.Moved!.Text, "The list was switched, but your to-dos weren’t copied. They are safe in the list on this PC. The database stopped answering.");
        Check(!m.Moved.IsGood && m.Moved.HasDetail && m.Moved.CanPress);
        f.Answers["copy ThisPc"] = new(true, Items: 1);
        await m.Moved.Press();
        Same(m.Moved!.Text, "Switched, and copied 1 to-do.");
        Same(f.Take(), "use Online, copy ThisPc, copy ThisPc");
    }

    static async Task ChangeSaved()
    {
        const string web = "https://list.example.com";
        var f = new FakeLists { Now = new(ListPlace.Online, true, "list.example.com", null, web) };
        var m = f.Open();
        Same(m.SavedTitle, "Address and access key");
        m.BeginConnect();
        Same(m.Target.Address, web);
        Check(m.CanConnect, "the saved key is enough");
        m.Target.Password = "new";
        m.SetStatus(f.Now, false); // the check every 15 seconds
        Same(m.Target.Password, "new");
        m.CancelConnect();
        Check(!m.IsConnecting);
        m.BeginConnect();
        Same(m.Target.Password, "");
        // The same list with a new key: nothing to ask.
        m.Target.Password = "new";
        f.Answers["test Online"] = new(true, Items: 4);
        f.Gate = new();
        var connecting = m.Connect();
        Check(m.HasWorkingThen && m.WorkingThen.Contains("asleep"));
        f.Gate.SetResult(); f.Gate = null;
        await connecting;
        Same(f.Take(), "test Online, use Online");
        Check(!m.HasQuestion && !m.IsConnecting && m.HasMoved);
        // Another online list: says what happens to this one.
        m.BeginConnect();
        m.Target.Address = Address;
        m.Target.Password = "x";
        await m.Connect();
        Same(f.Take(), "test Online");
        Same(m.Question!.Nothing, "Nothing is copied by switching. The list you use now stays as it is.");
        Same((m.Question.Heading, m.Question.Button), ("Use the online list?", "Switch"));
        await m.Go();
        Check(!m.IsConnecting && m.HasMoved);
    }

    static async Task Offer()
    {
        var f = new FakeLists { IsEmpty = true, Now = new(ListPlace.Online, true, "db.example.com", null, Address) };
        f.Answers["look ThisPc"] = new(true, Items: 3);
        var m = f.Open();
        await Until(() => m.HasOffer);
        Same(m.Offer!.Text, "This list is empty. The list on this PC has 3 to-dos.");
        await m.Offer.Press();
        Check(m.Copy.IsOpen && !m.HasOffer);
        f = new FakeLists { IsEmpty = true };
        m = f.Open();
        await Task.Delay(20);
        Same(f.Take(), "", "no other list to look in");
    }

    static async Task CopySection()
    {
        var f = new FakeLists { Now = new(ListPlace.Online, true, "db.example.com", null, Address) };
        f.Answers["look ThisPc"] = new(true, Items: 3, Skipped: 1, Projects: 2);
        f.Answers["copy ThisPc"] = new(true, Items: 3, Skipped: 1);
        var m = f.Open();
        var c = m.Copy;
        Check(c.HasOther && c.IsOther && c.OtherTitle == "The list on this PC");
        Same(f.Take(), "");
        c.IsOpen = true;
        await Until(() => c.HasNotice);
        Same(c.Notice!.Text, "3 to-dos in 2 projects will be added. 1 is already here and stays as it is.");
        Same(c.Button, "Copy 3 to-dos");
        await c.Press();
        Same(c.Notice!.Text, "Copied 3 to-dos. 1 is already here and stays as it is.");
        Check(!c.HasButton);
        Same(f.Take(), "look ThisPc, copy ThisPc");

        c.IsAnother = true;
        Check(!c.HasNotice && c.HasButton && !c.CanPress);
        Same(c.Button, "Check");
        c.Target.Address = "postgresql://me:pw@else.example.com/x";
        Check(c.CanPress);
        f.Answers["look Online"] = new(false, Message: "It doesn’t answer.", Detail: "tcp");
        await c.Press();
        Check(!c.Notice!.IsGood && c.HasButton && c.Notice.HasDetail);
        f.Answers["look Online"] = new(true, Items: 1);
        await c.Press();
        Same(c.Button, "Copy 1 to-do");
        c.Target.Address += "2";
        Check(!c.HasNotice && c.Button == "Check", "another address needs another check");
        await c.Press();
        f.Answers["copy Online"] = new(true, Items: 1);
        await c.Press();
        Same(c.Notice!.Text, "Copied 1 to-do.");
        Same(c.Target.Password, "", "the password is forgotten");

        // An answer that comes after another choice is ignored.
        f.Gate = new();
        c.IsOther = true;
        c.IsAnother = true;
        f.Gate.SetResult(); f.Gate = null;
        await Task.Delay(20);
        Check(!c.HasNotice && !c.IsChecking);

        // Without an online list before, only another database is left.
        m = new FakeLists().Open();
        Check(!m.Copy.HasOther && m.Copy.IsAnother);
        m.Copy.IsOther = true;
        Check(m.Copy.IsAnother);
    }

    static async Task WindowClosed()
    {
        var f = new FakeLists();
        var m = f.Open();
        m.BeginConnect();
        m.Target.Address = Address;
        m.Target.Password = "secret";
        m.Closed();
        Check(m.Choice == ListPlace.ThisPc && !m.IsConnecting && m.Target.Password == "" && m.Target.IsEmpty);
        // Closed while it switches: the result is there the next time.
        m.Opened();
        m.BeginConnect();
        m.Target.Address = Address;
        m.Target.Password = "x";
        f.Answers["count Online"] = new(true, Items: 2);
        f.Answers["copy ThisPc"] = new(false, Message: "It stopped.");
        await m.Connect();
        f.Gate = new();
        var go = m.Go();
        m.Closed();
        Check(m.IsWorking);
        f.Gate.SetResult(); f.Gate = null;
        await go;
        m.Opened();
        Check(m.HasMoved && m.Moved!.Text.Contains("They are safe in") && m.Current == ListPlace.Online);
    }

    /// <summary>Changes that aren't online: the switch waits for a yes.</summary>
    static async Task UnsentChanges()
    {
        var f = new FakeLists { Now = new ListStatus(ListPlace.Online, true, "db.example.com", "Neon", Address) };
        var m = f.Open();
        f.Answers["use ThisPc"] = new DatabaseAnswer(false, Code: "unsent", Message: "3 changes made on this computer aren’t online yet.");
        await m.SwitchBack();
        f.Take();
        await m.Go();
        Same(f.Take(), "use ThisPc");
        Same(m.Current, ListPlace.Online);
        Check(m.ShowsResult && m.Result is { IsGood: false, HasButton: true, CanPress: true, Button: "Switch anyway" } r && r.Text.StartsWith("3 changes"));
        await m.Result!.Press();
        Check(f.Take().StartsWith("use ThisPc anyway"));
        Same(m.Current, ListPlace.ThisPc);
        Check(!m.HasResult);
    }

    static void SyncCard()
    {
        static SyncState Read(string json) => System.Text.Json.JsonSerializer.Deserialize<SyncState>(json, Api.Json)!;
        var now = DateTimeOffset.Parse("2026-12-25T12:00:00Z");
        var s = new SyncModel(new TodoStore()) { Now = () => now };
        var m = new YourListModel(new FakeLists(), () => false, s);
        m.SetStatus(new ListStatus(ListPlace.Online, true, "db.example.com", "Neon", Address), false);
        Check(!m.ShowsSync && !s.HasLine && !s.IsOn && !s.CanSync);
        Same(m.StatusNotice.Text, "In Neon, at db.example.com.");

        s.Show(Read("""{"on":true,"state":"synced","waiting":0,"synced_at":"2026-12-25T11:59:50Z","needs_you":[]}"""));
        Check(m.ShowsSync && !s.HasLine && s.CanSync && s.CanDownload && !s.IsTrouble);
        Same(s.Heading, "Synced just now");

        s.Show(Read("""{"on":true,"state":"offline","waiting":3,"line":"Offline. 3 changes will sync later.","problem":"No answer.","needs_you":[]}"""));
        Same(s.Line, "Offline. 3 changes will sync later.");
        Same((s.Heading, s.Text), (s.Line, "No answer."));
        Check(s.CanSync && !s.CanDownload && !s.IsTrouble && s.LineIcon == Icon.Offline);
        s.Show(Read("""{"on":true,"state":"update","waiting":0,"line":"Update Fetchup to sync.","needs_you":[]}"""));
        Check(s.IsTrouble && !s.CanDownload && s.Tone == "NeedsYou");

        const string two = """
            {"on":true,"state":"synced","waiting":0,"needs_you":[
              {"id":"td_1","reason":"deleted","item_id":"td_1","title":"Book","message":"It was deleted.","can_restore":true,"can_try_again":false,
               "changes":[{"what":"Changed the title","text":"Book","author":{"type":"human","name":"sam"},"at":"2026-12-25T10:00:00.123456Z"},
                          {"what":"Started it","author":{"type":"agent","name":"codex"},"at":"2026-12-25T10:01:00Z"}]},
              {"id":"X","reason":"too_long","message":"Too long.","can_restore":false,"can_try_again":true,"changes":[]}]}
            """;
        s.Show(Read(two));
        Same(s.Line, "2 changes need you");
        Check(s.IsTrouble && s.HasChanges && s.Changes.Count == 2);
        var c = s.Changes[0];
        Same(c.Written, "Changed the title:\nBook\n\nStarted it");
        Check(c.CanRestore && !c.CanTryAgain && c.HasTitle && c.AsksNothing && !s.Changes[1].HasTitle && s.Changes[1].CanTryAgain);
        c.AskDiscard();
        Check(c.Asks && !c.CanRestore);
        s.Show(Read(two)); // the same again: the question stays
        Check(ReferenceEquals(s.Changes[0], c) && c.Asks);
        c.Keep();
        Check(c.CanRestore);
        m.SetStatus(new ListStatus(ListPlace.ThisPc, true), false);
        Check(!m.ShowsSync);
    }

    static void Questions()
    {
        MoveQuestion Q(int items, int fresh, int skipped) => new(ListPlace.Online, ListPlace.ThisPc, items, new DatabaseAnswer(true, fresh, skipped));
        var q = Q(4, 1, 3);
        Check(q.Bring);
        Same(q.Heading, "Bring your new to-do along?");
        Same(q.Text, "The list on this PC has 4 to-dos. It can be copied there, and also stays in your online list. 3 more are already there and aren’t copied again.");
        Same((q.Button, q.OtherButton), ("Bring it along", "Only switch"));
        q.Bring = false;
        Same(q.Button, "Only switch");
        Same(Q(4, 2, 1).Heading, "Bring your 2 new to-dos along?");
        Same(Q(4, 0, 4).Heading, "Use the list on this PC?");
        Same(Q(4, 0, 4).Nothing, "Everything in your online list is already there, so there is nothing to copy.");
        Same(Q(4, 0, 0).Nothing, "Your current list has no to-dos to bring along.");
        Same(Q(1, 0, 0).There, "The list on this PC has 1 to-do.");
        Same(Q(0, 2, 0).LeaveButton, "Start empty");
    }

    /// <summary>The list window during a switch.</summary>
    static void Pausing()
    {
        var store = new TodoStore();
        var m = new MainModel(store, new FakeShell());
        var here = new Endpoint("http://127.0.0.1:9", "x");
        store.ConnectTo(here);
        var first = store.Generation;
        store.Pause();
        Check(store.Client == null && !store.CanChange);
        store.Resume();
        Check(store.Client != null);
        store.ConnectTo(here);
        Same(store.Generation, first, "the same list goes on");
        m.NewItem();
        var form = (FormModel)m.Dialog!;
        form.Title = "Keep me";
        store.Pause();
        store.Resume();
        store.ConnectTo(here, "db.example.com");
        Same(store.Generation, first + 1, "the same server with another database is another list");
        Check(m.Dialog == form && form.Title == "Keep me", "a new to-do being typed stays");
        store.ConnectTo(null);
        store.Close();
    }
}

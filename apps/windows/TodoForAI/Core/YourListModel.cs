using System;
using System.Collections.Generic;
using System.Linq;
using System.Threading.Tasks;

namespace TodoForAI.Core;

/// <summary>The `todo` commands behind Settings › Your list.</summary>
public interface IListWork
{
    /// <summary>Opens a list without changing anything, and counts it.</summary>
    Task<DatabaseAnswer> TestDatabase(ListPlace place, DatabaseTarget? target);
    /// <summary>Moves to a list; the old one stays in use if that fails, or
    /// if it has changes that aren't online (IsUnsent), unless told to leave
    /// them: they are sent when that list is used again. A list that an older
    /// version made is only used with `upgrade`.</summary>
    Task<DatabaseAnswer> UseDatabase(ListPlace place, DatabaseTarget? target, bool leaveUnsent, bool upgrade);
    /// <summary>Counts the to-dos in the list in use that another one doesn't have.</summary>
    Task<DatabaseAnswer> CountNew(ListPlace place, DatabaseTarget? target);
    /// <summary>Copies to-dos into the list in use, or only counts them.</summary>
    Task<DatabaseAnswer> CopyFrom(ListPlace place, DatabaseTarget? target, bool dryRun);
    Task StartServer();
    Task RestartServer();
}

/// <summary>A sentence on how something is or went. The technical message
/// stays behind Details.</summary>
public sealed class Notice(bool good, string text, string heading = "", string? detail = null, string then = "",
    string button = "", Func<Task>? action = null, Icon? icon = null) : Observable
{
    bool showsDetail, canPress = true;

    public bool IsGood => good;
    public Icon Icon => icon ?? (good ? Icon.Check : Icon.Alert);
    /// <summary>Its colour, as for a group (Themes\Controls.xaml).</summary>
    public string Tone => Icon switch { Icon.Check => "Done", Icon.Alert => "NeedsYou", _ => "Ready" };
    public string Heading => heading;
    public bool HasHeading => heading.Length > 0;
    public string Text => text;
    /// <summary>A second, quieter sentence.</summary>
    public string Then => then;
    public bool HasThen => then.Length > 0;
    public string Detail => detail ?? "";
    public bool HasDetail => Detail.Length > 0;
    public bool ShowsDetail { get => showsDetail; set => Set(ref showsDetail, value); }
    public string Button => button;
    public bool HasButton => button.Length > 0;
    public bool CanPress { get => canPress; set => Set(ref canPress, value); }
    public Task Press() => canPress && action != null ? action() : Task.CompletedTask;

    /// <summary>What a screen reader says when it comes.</summary>
    public string ReadAs => string.Join(" ", new[] { heading, text, then }.Where(s => s.Length > 0));

    public bool SaysTheSame(Notice? o) =>
        o != null && (good, text, heading, Detail, then, button) == (o.IsGood, o.Text, o.Heading, o.Detail, o.Then, o.Button);
}

/// <summary>Says what a move does before it happens, and asks whether the
/// to-dos that the other list doesn't have should come along.</summary>
public sealed class MoveQuestion
{
    bool bring;
    readonly int items, count, skipped;

    /// <summary>`count` is null when it is the same place, with another
    /// address.</summary>
    public MoveQuestion(ListPlace from, ListPlace to, int items, DatabaseAnswer? count, bool upgrades = false)
    {
        Upgrades = upgrades;
        (From, To, this.items) = (from, to, items);
        this.count = count is { Ok: true } ? count.Items : 0;
        skipped = count is { Ok: true } ? count.Skipped : 0;
        LeavesNothing = count is { Ok: true, Items: 0, Skipped: 0 };
        // Chosen beforehand for a list that is new or already shares to-dos
        // with this one, but not for an unrelated one.
        bring = this.count > 0 && (items == 0 || skipped > 0);
        Nothing = count switch
        {
            null => "Nothing is copied by switching. The list you use now stays as it is.",
            // Lists can only be compared once both are up to date.
            { Ok: false } when upgrades => $"Your to-dos stay in {from.Phrase()}. To bring them along, switch first, then copy them in Settings, under Advanced.",
            { Ok: false } => $"Your to-dos in {from.Phrase()} can’t be read right now, so they can’t come along. They stay there, and you can copy them later.",
            { Skipped: > 0 } => $"Everything in {from.Phrase()} is already there, so there is nothing to copy.",
            _ => "Your current list has no to-dos to bring along.",
        };
    }

    public ListPlace From { get; }
    public ListPlace To { get; }
    public int Items => items;
    public bool ListWasEmpty => items == 0;
    /// <summary>An older version made the other list; using it here changes
    /// it.</summary>
    public bool Upgrades { get; }
    public string UpgradeText =>
        "An older version of Fetchup made this list. Using it here updates it, and older versions can’t open it after that: update the app on your other devices too. A backup is saved on this PC first.";
    /// <summary>The list in use was read, and has no to-dos at all.</summary>
    public bool LeavesNothing { get; }

    string New => skipped > 0 ? "new " : "";
    public string Heading =>
        !CanBring ? (To == ListPlace.ThisPc ? "Use the list on this PC?" : "Use the online list?")
        : count == 1 ? $"Bring your {New}to-do along?" : $"Bring your {count} {New}to-dos along?";

    public string There =>
        (To == ListPlace.ThisPc ? "The list on this PC " : "The online list ") + (items == 0 ? "is empty." : $"has {ListPlaces.ToDos(items)}.");

    public bool CanBring => count > 0;
    public string Nothing { get; }

    /// <summary>The to-dos come along: what the green button does. The user
    /// can still choose the other one.</summary>
    public bool Bring { get => bring; set => bring = value && CanBring; }

    public string BringText =>
        (count == 1 ? "It can be copied there, and also stays in " : "They can be copied there, and also stay in ") + From.Phrase() + "."
        + (skipped == 0 ? "" : skipped == 1 ? " 1 more is already there and isn’t copied again." : $" {skipped} more are already there and aren’t copied again.");
    public string Text => There + " " + (CanBring ? BringText : Nothing);
    public string Then => "Your AI apps follow by themselves, and you can switch back at any time.";

    public string BringButton => count == 1 ? "Bring it along" : "Bring them along";
    public string LeaveButton => !CanBring ? "Switch" : items == 0 ? "Start empty" : "Only switch";
    public string Button => bring ? BringButton : LeaveButton;
    /// <summary>The other answer; only when there is one.</summary>
    public string OtherButton => bring ? LeaveButton : BringButton;
}

/// <summary>
/// Settings › Your list: where the list is, moving it, and copying from
/// another one (docs/WINDOWS-YOUR-LIST.md). The same flow and words as the
/// Mac's YourListSettings.swift; `todo` does the work.
/// </summary>
public sealed class YourListModel : Observable
{
    readonly IListWork work;
    readonly Func<bool> listIsEmpty;
    ListStatus? status;
    bool busy, connecting;
    /// <summary>How many windows show this: Settings, and setup.</summary>
    int opened;
    string working = "";
    ListPlace choice;
    Notice? result, moved, offer;
    MoveQuestion? question;
    DatabaseTarget target = new();
    int offerAsked;

    public YourListModel(IListWork work, Func<bool> listIsEmpty, SyncModel? sync = null)
    {
        Sync = sync ?? new SyncModel(new TodoStore());
        Sync.PropertyChanged += (_, _) => { Raise(nameof(ShowsSync)); if (status != null) ShowStatus(); };
        this.work = work;
        this.listIsEmpty = listIsEmpty;
        Copy = new CopyModel(this);
        target.PropertyChanged += TargetChanged;
        StatusNotice = Describe(null);
        ShowAll();
    }

    public CopyModel Copy { get; }
    public SyncModel Sync { get; }
    public bool ShowsSync => Current == ListPlace.Online && Sync.IsOn;
    public ListStatus? Status => status;
    public ListPlace Current => status?.Place ?? ListPlace.ThisPc;
    public ListPlace Choice => choice;

    // What is on the page

    public Notice StatusNotice { get; private set; }
    /// <summary>How the last test or switch went.</summary>
    public Notice? Result { get => result; private set { if (Set(ref result, value)) { Raise(nameof(HasResult)); Raise(nameof(ShowsResult)); } } }
    public bool HasResult => result != null;
    /// <summary>How the last move went; stays until something else is chosen.</summary>
    public Notice? Moved { get => moved; private set { if (Set(ref moved, value)) Raise(nameof(HasMoved)); } }
    public bool HasMoved => moved != null;
    /// <summary>The list in use is empty, and the other one has to-dos.</summary>
    public Notice? Offer { get => offer; private set { if (Set(ref offer, value)) Raise(nameof(HasOffer)); } }
    public bool HasOffer => offer != null && !Copy.IsOpen;
    public MoveQuestion? Question { get => question; private set { if (Set(ref question, value)) { Raise(nameof(HasQuestion)); Raise(nameof(ShowsConnect)); } } }
    public bool HasQuestion => question != null;

    bool IsKnown => status != null;
    /// <summary>On this PC, and it works: it could go online.</summary>
    public bool ShowsThisPc => Current == ListPlace.ThisPc && status is { IsFine: true };
    public bool ShowsOnline => Current == ListPlace.Online && status is { Running: true };
    public string SavedTitle => status is { IsOnWebServer: true } ? "Address and access key" : "Address and password";
    public string SwitchBackText => status?.Problem == null ? "Your online list stays where it is."
        : "You can use it meanwhile. It is a separate list: new to-dos there won’t appear online.";
    /// <summary>The form for an online list is open. A question lies over
    /// it.</summary>
    public bool IsConnecting => connecting;
    public bool ShowsConnect => connecting && !HasQuestion;
    /// <summary>How a switch that wasn't begun in the form went.</summary>
    public bool ShowsResult => HasResult && !connecting;

    public DatabaseTarget Target
    {
        get => target;
        private set
        {
            target.PropertyChanged -= TargetChanged;
            target = value;
            target.PropertyChanged += TargetChanged;
            Raise(nameof(Target));
            RaiseReady();
        }
    }

    /// <summary>What is going on: "Testing…", or empty.</summary>
    public string Working
    {
        get => working;
        private set
        {
            if (!Set(ref working, value)) return;
            Raise(nameof(IsWorking)); Raise(nameof(WorkingThen)); Raise(nameof(HasWorkingThen));
            RaiseReady();
            RaiseWorking();
        }
    }
    public bool IsWorking => working.Length > 0;
    /// <summary>A free host stops a server that nobody uses.</summary>
    public string WorkingThen => connecting && target.IsWebServer && working == Connecting ? "If your server was asleep, this can take a minute." : "";
    public bool HasWorkingThen => WorkingThen.Length > 0;
    const string Connecting = "Connecting…";
    /// <summary>The form and the copy dialog show their own progress.</summary>
    public bool ShowsWorking => IsWorking && !Copy.IsOpen && !connecting;
    internal void RaiseWorking() => Raise(nameof(ShowsWorking));
    public bool IsFree => !IsWorking && !busy && IsKnown;
    public bool CanChoose => !IsWorking;
    public bool CanConnect => IsFree && target.IsReady;

    void RaiseReady()
    {
        Raise(nameof(IsFree)); Raise(nameof(CanChoose)); Raise(nameof(CanConnect));
        foreach (var n in new[] { StatusNotice, moved, offer, result })
            if (n != null) n.CanPress = IsFree;
        Copy.RaiseReady();
    }

    void TargetChanged(object? sender, System.ComponentModel.PropertyChangedEventArgs e) => InputChanged();

    void InputChanged()
    {
        if (!IsWorking) Result = null;
        RaiseReady();
    }

    void ShowAll()
    {
        foreach (var name in new[] { nameof(Choice), nameof(Current), nameof(HasMoved), nameof(HasOffer), nameof(ShowsThisPc), nameof(ShowsOnline),
                     nameof(SavedTitle), nameof(SwitchBackText), nameof(IsConnecting), nameof(ShowsConnect), nameof(ShowsResult), nameof(ShowsSync) })
            Raise(name);
        RaiseWorking();
    }

    // Following `todo status`

    /// <summary>After every status check, and when the app starts or ends
    /// something that may not run beside a switch.</summary>
    public void SetStatus(ListStatus? now, bool isBusy)
    {
        var before = status;
        status = now;
        busy = isBusy;
        ShowStatus();
        if (now != null && (before == null || before.Place != now.Place))
        {
            choice = now.Place;
            connecting = false;
            // Go() does this itself when it is done.
            if (!IsWorking)
            {
                Fill();
                Copy.PlaceChanged();
                _ = LookForOther(listIsEmpty());
            }
        }
        else if (now != null && now.OnlineAddress != before?.OnlineAddress)
        {
            // Changed with `todo config set` outside the app.
            if (!IsWorking && !connecting && target.Address == target.SavedAddress && target.Password.Length == 0) Fill();
            if (!IsWorking) Copy.PlaceChanged();
        }
        ShowAll();
        RaiseReady();
    }

    void ShowStatus()
    {
        var notice = Describe(status);
        if (notice.SaysTheSame(StatusNotice)) return;
        StatusNotice = notice;
        Raise(nameof(StatusNotice));
    }

    /// <summary>The fields as they are saved.</summary>
    void Fill()
    {
        Target = new DatabaseTarget(status?.OnlineAddress);
    }

    /// <summary>One sentence on where the list is now, and whether it works.</summary>
    Notice Describe(ListStatus? s)
    {
        if (s == null) return new Notice(true, "Checking…", icon: Icon.None);
        if (!s.Running)
            return new Notice(false, "Your AI apps can’t use it until you start it again. Nothing was lost.", "Your list is stopped",
                s.ProblemDetail, button: "Start", action: work.StartServer);
        var heading = (s.Place, s.IsFine) switch
        {
            (ListPlace.ThisPc, true) => "Your list is on this PC",
            (ListPlace.ThisPc, _) => "Can’t open the list on this PC",
            (ListPlace.Online, true) => "Your list is online",
            _ => "Can’t open your online list",
        };
        if (s.Problem is { } problem)
            return new Notice(false, FormModel.Sentence(problem) + (s.Place == ListPlace.Online ? " It keeps trying, and nothing was lost." : ""),
                heading, s.ProblemDetail, button: "Try again", action: work.RestartServer);
        return new Notice(true, s.Place switch
        {
            ListPlace.ThisPc => "Only this computer can use it.",
            _ => string.IsNullOrEmpty(s.Provider) ? $"At {s.Database}." : $"In {s.Provider}, at {s.Database}.",
        }, heading);
    }

    // The user's choices

    /// <summary>"Set up…" and "Change…": opens the form for an online list,
    /// with the address that is used or was used before.</summary>
    public void BeginConnect()
    {
        if (!CanChoose || HasQuestion || !IsKnown) return;
        Result = null;
        Moved = null;
        Fill();
        choice = ListPlace.Online;
        connecting = true;
        ShowAll();
        RaiseReady();
    }

    public void CancelConnect()
    {
        if (IsWorking) return;
        connecting = false;
        choice = Current;
        Result = null;
        Fill();
        ShowAll();
    }

    /// <summary>"Use the list on this PC instead": always asks.</summary>
    public async Task SwitchBack()
    {
        if (!IsFree || HasQuestion || Current == ListPlace.ThisPc) return;
        Result = null;
        choice = ListPlace.ThisPc;
        await Ask();
        if (!HasQuestion) choice = Current;
    }

    /// <summary>The window was closed: typed passwords don't stay around.</summary>
    public void Closed()
    {
        opened = Math.Max(0, opened - 1);
        if (opened > 0) return; // the other window goes on
        if (IsWorking) return; // Done() does it
        Moved = null;
        Reset();
    }

    /// <summary>A test or switch ended. The window may be closed by now.</summary>
    void Done()
    {
        Working = "";
        if (opened == 0) Reset();
    }

    void Reset()
    {
        Question = null;
        Result = null;
        connecting = false;
        choice = Current;
        Fill();
        Copy.Close();
        ShowAll();
    }

    /// <summary>The window was opened.</summary>
    public void Opened()
    {
        opened++;
        if (IsKnown && !IsWorking) _ = LookForOther(listIsEmpty());
    }

    // Testing and switching

    /// <summary>Tests a place; null, with the reason as the result, when it
    /// can't be used.</summary>
    async Task<DatabaseAnswer?> Test(ListPlace place)
    {
        Working = Connecting;
        Result = null;
        var a = await work.TestDatabase(place, TargetFor(place));
        if (!a.Ok)
        {
            Result = Unchanged(a);
            return null;
        }
        return a;
    }

    DatabaseTarget? TargetFor(ListPlace place) => place == ListPlace.Online ? target : null;

    static string Why(DatabaseAnswer a) => FormModel.Sentence(string.IsNullOrEmpty(a.Message) ? "Something went wrong." : a.Message);

    static Notice Unchanged(DatabaseAnswer a) => new(false, Why(a), detail: a.Detail, then: "Nothing changed; you are still using the same list.");

    /// <summary>Tests the list, counts what could come along, and asks.</summary>
    async Task Ask() => Question = await Prepare() ?? Question;

    /// <summary>The form's Connect. It asks only if the list in use has
    /// to-dos, or can't be read, so that none are left behind silently, or if
    /// other devices with an older version would lose the new list. The same
    /// list with a new key or password needs no question.</summary>
    public async Task Connect()
    {
        if (!connecting || !CanConnect) return;
        var same = Current == ListPlace.Online && target.Address == status?.OnlineAddress && !target.UsesParts;
        if (await Prepare() is not { } q) return;
        if ((!q.LeavesNothing && !same) || q.Upgrades)
        {
            Question = q;
            return;
        }
        await Go(q);
        if (Current == q.To && Moved is { IsGood: true })
            Moved = new Notice(true, "Connected. " + (q.ListWasEmpty ? "This list has no to-dos yet." : $"This list has {ListPlaces.ToDos(q.Items)}."));
    }

    async Task<MoveQuestion?> Prepare()
    {
        if (!IsFree || Question != null) return null;
        var (from, to) = (Current, choice);
        Moved = null;
        try
        {
            if (await Test(to) is not { } a) return null;
            DatabaseAnswer? count = null;
            // One after the other: both may start the database on this PC.
            if (to != from)
            {
                Working = "Counting your to-dos…";
                count = await work.CountNew(to, TargetFor(to));
            }
            // The list was changed elsewhere meanwhile: what the question
            // would say isn't true any more.
            return from == Current && to == choice ? new MoveQuestion(from, to, a.Items, count, a.Upgrade) : null;
        }
        finally { Done(); }
    }

    public void Cancel()
    {
        Question = null;
        if (!connecting) choice = Current;
    }

    /// <summary>Goes ahead, with the green button's answer or the other one.</summary>
    public async Task Go(bool other = false)
    {
        if (Question is not { } q || !IsFree) return;
        if (other) q.Bring = !q.Bring;
        Question = null;
        await Go(q);
    }

    async Task Go(MoveQuestion q, bool leaveUnsent = false)
    {
        if (!IsFree) return;
        Offer = null;
        Working = "Switching…";
        try
        {
            var a = await work.UseDatabase(q.To, TargetFor(q.To), leaveUnsent, q.Upgrades);
            if (a.IsUnsent)
            {
                Result = new Notice(false, Why(a), "Your list isn’t switched yet.", button: "Switch anyway", action: () => Go(q, leaveUnsent: true));
                return;
            }
            if (!a.Ok)
            {
                Result = Unchanged(a);
                return;
            }
            Result = null;
            connecting = false;
            Fill();
            ShowAll();
            if (q.Bring) await CopyAlong(q.From);
            else Moved = new Notice(true, "Switched. Nothing was copied.");
        }
        finally
        {
            if (!connecting) choice = Current;
            Done();
            Copy.PlaceChanged();
        }
        if (!q.Bring && q.To == Current) await LookForOther(q.ListWasEmpty);
    }

    /// <summary>After a move: brings the to-dos that the list in use doesn't
    /// have yet.</summary>
    async Task CopyAlong(ListPlace from)
    {
        Moved = null;
        Working = "Copying your to-dos…";
        try
        {
            var a = await work.CopyFrom(from, null, dryRun: false);
            Moved = a.Ok
                ? new Notice(true, $"Switched, and copied {ListPlaces.ToDos(a.Items)}.")
                : new Notice(false, $"The list was switched, but your to-dos weren’t copied. They are safe in {from.Phrase()}. {Why(a)}",
                    detail: a.Detail, button: "Try again", action: () => CopyAlong(from));
            if (a.Ok) Copy.PlaceChanged();
        }
        finally { Working = ""; }
    }

    /// <summary>Is the list in use empty while the other one has to-dos?</summary>
    async Task LookForOther(bool isEmpty)
    {
        var asked = ++offerAsked;
        Offer = null;
        if (!isEmpty || status?.Other is not { } from) return;
        var place = Current;
        var a = await work.CopyFrom(from, null, dryRun: true);
        if (asked != offerAsked || place != Current || IsWorking || !a.Ok || a.Items == 0) return;
        Offer = new Notice(true, $"This list is empty. {from.PhraseStart()} has {ListPlaces.ToDos(a.Items)}.", button: "Copy them…", icon: Icon.Info,
            action: () => { Copy.IsOpen = true; return Task.CompletedTask; });
        RaiseReady();
    }

    internal void CopyOpened() { Raise(nameof(HasOffer)); RaiseWorking(); }

    internal async Task<DatabaseAnswer> RunCopy(ListPlace from, DatabaseTarget? target, bool dryRun)
    {
        if (dryRun) return await work.CopyFrom(from, target, dryRun: true);
        Working = "Copying…";
        try
        {
            var a = await work.CopyFrom(from, target, dryRun: false);
            if (a.Ok) { offerAsked++; Offer = null; }
            return a;
        }
        finally { Working = ""; }
    }
}

/// <summary>Settings › Advanced: a one-time copy into the list in use, in a
/// dialog of its own.</summary>
public sealed class CopyModel : Observable
{
    readonly YourListModel page;
    bool isOpen, another, checking;
    DatabaseTarget target = new();
    Notice? notice;
    int count, run;
    bool counted, done, failed;

    public CopyModel(YourListModel page)
    {
        this.page = page;
        target.PropertyChanged += TargetChanged;
    }

    public bool IsOpen
    {
        get => isOpen;
        set
        {
            if (!Set(ref isOpen, value)) return;
            page.CopyOpened();
            Start();
        }
    }

    ListPlace? Other => page.Status?.Other;
    public bool HasOther => Other != null;
    public string OtherTitle => Other?.PhraseStart() ?? "";
    public bool IsOther { get => !another; set => IsAnother = !value; }
    public bool IsAnother
    {
        get => another;
        set
        {
            if (!value && Other == null) return;
            if (!Set(ref another, value)) return;
            Raise(nameof(IsOther));
            Start();
        }
    }
    public DatabaseTarget Target => target;

    public string Intro => $"They are added to the list you use now, {(page.Current == ListPlace.Online ? "your online list" : "the one on this PC")}. The other list isn’t changed.";
    public string CloseButton => done ? "Done" : "Cancel";

    public Notice? Notice { get => notice; private set { if (Set(ref notice, value)) Raise(nameof(HasNotice)); } }
    public bool HasNotice => notice != null;
    public bool IsChecking => checking;
    public bool HasButton => !done && !checking && (counted ? count > 0 || another : another || failed);
    public string Button => counted && count > 0 ? $"Copy {ListPlaces.ToDos(count)}" : "Check";
    public bool CanPress => page.IsFree && !checking && !(another && !target.IsReady);

    internal void RaiseReady() => Raise(nameof(CanPress));

    void ShowAll()
    {
        foreach (var n in new[] { nameof(HasOther), nameof(OtherTitle), nameof(IsOther), nameof(IsAnother), nameof(Intro), nameof(CloseButton), nameof(IsChecking), nameof(HasButton), nameof(Button), nameof(CanPress) })
            Raise(n);
        page.RaiseWorking();
    }

    internal void PlaceChanged()
    {
        another = Other == null;
        Start();
    }

    /// <summary>Closes the dialog and forgets what was typed.</summary>
    public void Close()
    {
        if (checking && page.IsWorking) return; // it is copying
        NewTarget();
        another = Other == null;
        IsOpen = false;
        Clear();
    }

    void NewTarget()
    {
        target.PropertyChanged -= TargetChanged;
        target = new DatabaseTarget();
        target.PropertyChanged += TargetChanged;
        Raise(nameof(Target));
    }

    void TargetChanged(object? sender, System.ComponentModel.PropertyChangedEventArgs e) => Clear();

    void Clear()
    {
        run++;
        counted = done = failed = checking = false;
        count = 0;
        Notice = null;
        ShowAll();
    }

    /// <summary>The user's own other list is counted at once; another
    /// database needs its address first.</summary>
    void Start()
    {
        Clear();
        if (isOpen && !another && HasOther) _ = Run(dryRun: true);
    }

    public Task Press() => CanPress && HasButton ? Run(dryRun: !(counted && count > 0)) : Task.CompletedTask;

    async Task Run(bool dryRun)
    {
        var from = another ? ListPlace.Online : Other ?? ListPlace.Online;
        var mine = ++run;
        checking = true;
        ShowAll();
        var a = await page.RunCopy(from, another ? target : null, dryRun);
        if (mine != run) return;
        checking = false;
        failed = !a.Ok;
        if (!a.Ok)
        {
            counted = false;
            Notice = new Notice(false, FormModel.Sentence(a.Message ?? "Something went wrong."), detail: a.Detail);
        }
        else if (dryRun)
        {
            (counted, count) = (true, a.Items);
            var projects = a.Projects == 0 ? "" : a.Projects == 1 ? " in 1 project" : $" in {a.Projects} projects";
            Notice = a.Items == 0
                ? new Notice(true, a.Skipped == 0 ? "That list has no to-dos." : "There is nothing new to copy." + Skipped(a), icon: Icon.Info)
                : new Notice(true, $"{ListPlaces.ToDos(a.Items)}{projects} will be added.{Skipped(a)}", icon: Icon.Info);
        }
        else
        {
            if (another) NewTarget(); // the password isn't needed any more
            done = true;
            Notice = new Notice(true, $"Copied {ListPlaces.ToDos(a.Items)}.{Skipped(a)}");
        }
        ShowAll();
    }

    static string Skipped(DatabaseAnswer a) =>
        a.Skipped == 0 ? "" : a.Skipped == 1 ? " 1 is already here and stays as it is." : $" {a.Skipped} are already here and stay as they are.";
}

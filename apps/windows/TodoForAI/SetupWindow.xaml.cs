using System;
using System.Collections.Generic;
using System.ComponentModel;
using System.Linq;
using System.Threading.Tasks;
using System.Windows;
using System.Windows.Input;
using System.Windows.Threading;
using TodoForAI.Core;
using static TodoForAI.SetupPicture;

namespace TodoForAI;

/// <summary>
/// First run, in two pages: which AI apps to connect, then trying it. The
/// list is kept on this PC without asking; who has one online connects it on
/// a page of its own. The server starts by itself; what changes other
/// programs (agent configs, the user PATH) waits for "Continue".
/// </summary>
public partial class SetupWindow : Window
{
    enum Step { Welcome, Apps, Connect, Try }

    readonly AppState state = AppState.Shared;
    readonly YourListModel list = Hub.Shared.YourList;
    /// <summary>The agents that "Continue" connects.</summary>
    readonly AgentChoice agents = new();
    /// <summary>The names of the apps that it connected.</summary>
    List<string> connected = [];
    Step step = Step.Apps;
    /// <summary>What a button here ran into.</summary>
    string problem = "";
    bool failed;

    public SetupWindow()
    {
        InitializeComponent();
        AgentBoxes.Choice = agents;
        agents.Changed += Update;
        Theme.Dress(this);
        Height = Math.Min(Height, SystemParameters.WorkArea.Height);
        PromptText.Text = Wording.FirstPrompt;
        ReopenHow.Text = Wording.ReopenHow;
        NotifyBox.IsChecked = AppSettings.Notifications;
        list.Opened();
        Loaded += (_, _) => { state.Changed += Update; list.PropertyChanged += ListChanged; Go(step); };
        Closed += (_, _) =>
        {
            state.Changed -= Update;
            list.PropertyChanged -= ListChanged;
            list.Closed();
            state.ClearMessage();
            AppSettings.SetupShown = true;
        };
    }

    /// <summary>The first question after a reinstall: use the list that is
    /// still here, or start over. Nothing is deleted unless the user says so.</summary>
    public void WelcomeBack()
    {
        Hub.Shared.Store.Changed += Update;
        Closed += (_, _) => Hub.Shared.Store.Changed -= Update;
        Go(Step.Welcome);
    }

    void Go(Step to)
    {
        step = to;
        problem = "";
        failed = false;
        switch (to)
        {
            case Step.Welcome:
                Picture.Show("Your list", new Line("Slides for Monday’s client meeting", "Ready to start", Tone.Ready),
                    new Line("Compare the three supplier quotes", "Ready to start", Tone.Ready), new Line("And everything else", "Still here", Tone.Done));
                break;
            case Step.Apps:
                Picture.Show("Your list", new Line("Slides for Monday’s client meeting", "Claude is working on it", Tone.Running),
                    new Line("Which logo goes on the cover?", "Claude is asking you", Tone.NeedsYou), new Line("Compare the three supplier quotes", "Ready to start", Tone.Ready));
                break;
            case Step.Connect:
                Picture.Show("One list, everywhere", new Line("This PC", "Your list", Tone.Done), new Line("Your phone", "The same list", Tone.Done),
                    new Line("Your other computer", "The same list", Tone.Done));
                break;
            case Step.Try:
                Picture.Show("Your list", new Line("Plan a weekend trip", "Just added by your AI", Tone.Done),
                    new Line("Slides for Monday’s client meeting", "Ready to start", Tone.Ready));
                break;
        }
        Update();
        Scroller.ScrollToTop();
        Dispatcher.BeginInvoke(DispatcherPriority.Input, () => { if (step == Step.Connect) Form.FocusFirst(); else NextButton.Focus(); });
    }

    void ListChanged(object? sender, PropertyChangedEventArgs e)
    {
        // Connected, or given up: back to the apps.
        if (step == Step.Connect && !list.IsConnecting && !list.IsWorking) Go(Step.Apps);
        else if (e.PropertyName is nameof(YourListModel.CanConnect) or nameof(YourListModel.IsWorking) or nameof(YourListModel.HasQuestion)
                 or nameof(YourListModel.HasMoved)) Update();
    }

    static Visibility Seen(bool yes) => yes ? Visibility.Visible : Visibility.Collapsed;

    void Update()
    {
        var s = state.Status;
        var busy = state.Busy || list.IsWorking;
        var here = AgentGroup.From(s?.Agents);
        AgentBoxes.Visibility = PlaceNote.Visibility = Seen(step == Step.Apps);
        Form.Visibility = Seen(step == Step.Connect);
        TryStep.Visibility = NotifyBox.Visibility = Seen(step == Step.Try);
        FreshButton.Visibility = Seen(step == Step.Welcome);
        BackButton.Visibility = Seen(step is Step.Connect or Step.Try);
        SkipButton.Visibility = Seen(step == Step.Apps && failed);
        Working.Visibility = Seen(busy && step != Step.Connect); // the form shows it itself
        BackButton.IsEnabled = FreshButton.IsEnabled = SkipButton.IsEnabled = OnlineLink.IsEnabled = !busy && s != null;
        NextButton.IsEnabled = !busy && s != null;
        NextButton.IsDefault = !list.HasQuestion;
        ProblemText.Text = problem;

        switch (step)
        {
            case Step.Welcome:
                UpdateWelcome(s);
                break;
            case Step.Apps when s != null && here.Count == 0:
                Heading.Text = "No AI apps found yet";
                Intro.Text = $"Fetchup is one to-do list for you and your AI. It works with {AgentGroup.NotHere(s.Agents)}.\n\n"
                    + "Install one of them, then connect it in Settings, under AI apps. You can use your list by yourself until then.";
                NextButton.Content = "Open my list";
                break;
            case Step.Apps:
                Heading.Text = "Connect your AI apps";
                Intro.Text = "Fetchup is one to-do list for you and your AI." + (s == null ? "" : "\nWe found these apps on your PC.");
                NextButton.Content = failed ? "Try again" : "Continue";
                break;
            case Step.Connect:
                Heading.Text = "Connect your online list";
                Intro.Text = "See the same list on every computer and on your phone.";
                NextButton.Content = "Connect";
                NextButton.IsEnabled = list.CanConnect;
                break;
            case Step.Try:
                Heading.Text = connected.Count > 0 ? "Two steps to try it" : "Try it";
                Intro.Text = "";
                ReopenStep.Visibility = PasteNumber.Visibility = Seen(connected.Count > 0);
                if (connected.Count > 0) ReopenText.Text = Wording.Reopen(connected);
                NextButton.Content = "Open my list";
                break;
        }
        Intro.Visibility = Seen(Intro.Text.Length > 0);
        if (step == Step.Apps) ShowPlace(s);
    }

    /// <summary>Where the list is, or what keeps it from opening.</summary>
    void ShowPlace(InstallStatus? s)
    {
        var online = s?.Place == ListPlace.Online;
        OnlineLink.Visibility = Seen(!online);
        PlaceText.Text = s?.Problem is { } p ? FormModel.Sentence(p)
            : online ? $"✓ Your list is online, at {s!.Database}." : "Your list stays on this PC. No account needed.";
        PlaceText.SetResourceReference(System.Windows.Controls.TextBlock.ForegroundProperty, s?.Problem != null ? "NeedsBrush" : online ? "DoneBrush" : "SecondaryTextBrush");
    }

    void UpdateWelcome(InstallStatus? s)
    {
        var store = Hub.Shared.Store;
        var loaded = store.State == StoreState.Ready;
        // An empty list on this PC and no other: there is nothing to ask.
        if (s is { Place: ListPlace.ThisPc } && string.IsNullOrEmpty(s.OnlineAddress) && !state.Busy && loaded
            && store.OpenItems.Count == 0 && store.Projects.Count == 0)
        {
            Go(Step.Apps);
            return;
        }
        Heading.Text = "Welcome back";
        var n = store.OpenItems.Count;
        Intro.Text = "Fetchup was on this PC before. " + (s == null ? "Looking for your list…"
            : (s.Place == ListPlace.Online ? $"Your list is online, at {s.Provider ?? s.Database}" : "Your list is still here")
              + (loaded ? $", with {Wording.Count(n)} open." : "."));
        NextButton.Content = "Use my list";
    }

    async void Fresh_Click(object sender, RoutedEventArgs e)
    {
        const string local = "The list on this PC is deleted, with all backups. This can't be undone.";
        const string online = "This PC forgets the address of your online list. That list is not deleted: it stays online.";
        var s = state.Status;
        var text = string.IsNullOrEmpty(s?.OnlineAddress) ? local
            : s.Place == ListPlace.Online ? online + " A list on this PC from before is deleted, with all backups, which can't be undone."
            : local + " " + online;
        if (!AppDialog.Ask(this, "Start with an empty list?", text, "Start fresh", enterConfirms: false)) return;
        var a = await state.StartFresh();
        if (a.IsUnsent)
        {
            if (!AppDialog.Ask(this, "Delete changes that aren’t online?", a.Message + " This can’t be undone.", "Delete them and start fresh", enterConfirms: false)) return;
            a = await state.StartFresh(discardUnsent: true);
        }
        if (a.Ok) { Go(Step.Apps); return; }
        problem = a.Message ?? "Something went wrong.";
        Update();
    }

    void Online_Click(object sender, RoutedEventArgs e)
    {
        list.BeginConnect();
        if (list.IsConnecting) Go(Step.Connect);
    }

    async void Next_Click(object sender, RoutedEventArgs e)
    {
        try
        {
            switch (step)
            {
                case Step.Welcome: Go(Step.Apps); break;
                case Step.Connect: await list.Connect(); break;
                case Step.Try: Finish(); break;
                default: await Continue(); break;
            }
        }
        catch (Exception x) { Updater.Log("setup: " + x); }
    }

    /// <summary>Agents first, so the todo command points them at the copy it
    /// makes. They run that copy, so the app can be updated while they are
    /// open.</summary>
    async Task Continue()
    {
        var toSetUp = agents.ToSetUp(state.Status?.Agents);
        problem = "";
        failed = false;
        await state.SetAgents(toSetUp, true);
        if (state.LastError == null && toSetUp.Count > 0)
            connected = AgentGroup.From(toSetUp).Select(g => g.Name).ToList();
        if (state.LastError == null && state.Status?.Cli == null && !AppState.SideBySide) await state.InstallCommandLineTool();
        if (state.LastError is { } error)
        {
            (failed, problem) = (true, error);
            Update();
            return;
        }
        After();
    }

    void After()
    {
        // Without an app there is nothing to try it with.
        if (state.Status?.Agents?.Any(a => a.Configured) == true) Go(Step.Try);
        else Finish();
    }

    void Skip_Click(object sender, RoutedEventArgs e) => After();

    void Back_Click(object sender, RoutedEventArgs e)
    {
        if (step == Step.Connect) list.CancelConnect(); // ListChanged goes back
        else Go(Step.Apps);
    }

    void Notify_Click(object sender, RoutedEventArgs e) => AppSettings.Notifications = NotifyBox.IsChecked == true;

    void Copy_Click(object sender, RoutedEventArgs e) =>
        CopyButton.Content = Hub.Shared.Copy(Wording.FirstPrompt) ? "Copied" : "Copy";

    void Finish()
    {
        AppWindows.ShowList();
        Close();
    }

    void Window_PreviewKeyDown(object sender, KeyEventArgs e)
    {
        if (Question.HandleKey(e)) { e.Handled = true; return; }
        if (e.Key != Key.Escape || step != Step.Connect) return;
        list.CancelConnect();
        e.Handled = true;
    }
}

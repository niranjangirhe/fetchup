using System;
using System.Diagnostics;
using System.IO;
using System.Windows;
using System.Windows.Input;

namespace TodoForAI;

public enum SettingsTab { General, Agents, YourList, Advanced }

/// <summary>Settings: General, AI apps, Your list, and Advanced for what
/// nobody needs every day (Mac SettingsView).</summary>
public partial class SettingsWindow : Window
{
    readonly AppState state = AppState.Shared;

    public SettingsWindow()
    {
        InitializeComponent();
        Theme.Dress(this);
        DownloadRow.DataContext = Hub.Shared.YourList;
        // At 150% and more a small screen is lower than this; its title bar
        // would open above the edge.
        Height = Math.Min(Height, SystemParameters.WorkArea.Height);
        NotificationsBox.IsChecked = AppSettings.Notifications;
        QuickAddKeyBox.IsChecked = AppSettings.QuickAddKey;
        ShowQuickAddKey();
        ShowSignIn();
        // The build script adds these files; a build from the IDE has none.
        LicensesRow.Visibility = File.Exists(LicenseFile) && File.Exists(NoticesFile) ? Visibility.Visible : Visibility.Collapsed;
        Loaded += (_, _) =>
        {
            state.Changed += Update;
            Hub.Shared.YourList.Opened();
            Update();
        };
        // It can be switched in Task Manager while this window is open.
        Activated += (_, _) => ShowSignIn();
        // The server doesn't ask an online database by itself whether it is
        // still there (one that sleeps when unused stays asleep), so ask when
        // the user looks.
        Activated += (_, _) => { if (state.Status?.Place == Core.ListPlace.Online) Hub.Shared.WindowActivated(); };
        Closed += (_, _) =>
        {
            state.Changed -= Update;
            Hub.Shared.YourList.Closed();
            state.ClearMessage();
        };
    }

    public void Select(SettingsTab tab) => Tabs.SelectedIndex = (int)tab;

    void Update()
    {
        var s = state.Status;
        VersionRow.Text = "Fetchup " + (Version ?? "?");
        CopyVersionButton.IsEnabled = Version != null;
        ServerRow.Text = state.StatusLine + (s?.Running == true ? ". It connects your AI apps to your list." : "");
        StartsRow.Text = state.StartsAtLogOn;
        ServerButtons.Visibility = s != null ? Visibility.Visible : Visibility.Collapsed;
        StartButton.Visibility = s?.Running == true ? Visibility.Collapsed : Visibility.Visible;
        StopButton.Visibility = RestartButton.Visibility = s?.Running == true ? Visibility.Visible : Visibility.Collapsed;
        ServerButtons.IsEnabled = !state.Busy;

        CliRow.Text = s?.Cli is { } cli ? "Installed at " + cli : "Use todo in a terminal. Installing adds it to your PATH; no admin needed.";
        InstallCliButton.Visibility = s?.Cli == null ? Visibility.Visible : Visibility.Collapsed;
        InstallCliButton.IsEnabled = !state.Busy && s != null;
        DataRow.Text = s?.DataFolder ?? "";
        UpdateRow.Text = Updater.InstalledVersion is { } v
            ? $"You have version {v}. Fetchup checks every day."
            : $"Version {s?.Version ?? "?"} (a build folder: no updates).";
        UpdateButton.IsEnabled = Updater.IsInstalled;
        UninstallButton.IsEnabled = !state.Busy && s != null;
    }

    void Notifications_Click(object sender, RoutedEventArgs e) => AppSettings.Notifications = NotificationsBox.IsChecked == true;

    void SignIn_Click(object sender, RoutedEventArgs e)
    {
        try { StartupEntry.Set(SignInBox.IsChecked == true); }
        catch (Exception ex)
        {
            Updater.Log("startup entry: " + ex);
            AppDialog.Tell(this, "Couldn’t change this", Core.FormModel.Sentence(ex.Message));
        }
        ShowSignIn();
        Update();
    }

    void ShowSignIn()
    {
        SignInBox.IsEnabled = StartupEntry.Available;
        SignInBox.IsChecked = StartupEntry.IsOn;
        SignInRow.IsWarning = StartupEntry.Available && StartupEntry.IsBlocked;
        SignInRow.Text = !StartupEntry.Available ? "Only in the installed app."
            : StartupEntry.IsBlocked ? "Turned off in Windows, under Startup apps. Turn it on here again."
            : "It waits next to the clock. No window opens.";
    }

    void QuickAddKey_Click(object sender, RoutedEventArgs e)
    {
        Hub.Shared.SetQuickAddKey(QuickAddKeyBox.IsChecked == true);
        ShowQuickAddKey();
    }

    void ShowQuickAddKey()
    {
        QuickAddKeyRow.IsWarning = QuickAddKeyBox.IsChecked == true && !Hub.Shared.QuickAddKeyWorks;
        QuickAddKeyRow.Text = QuickAddKeyRow.IsWarning
            ? "Another app already uses Win Alt N. Close that app, then turn this off and on again." : "Press Win Alt N in any app.";
    }

    /// <summary>The app's; in a build folder, that of its todo.exe.</summary>
    string? Version => Updater.InstalledVersion ?? state.Status?.Version;

    void CopyVersion_Click(object sender, RoutedEventArgs e) =>
        CopyVersionButton.Content = Hub.Shared.Copy("Fetchup " + Version + " for Windows") ? "Copied" : "Copy";

    // Server

    async void Start_Click(object sender, RoutedEventArgs e) => await state.StartServer();
    async void Stop_Click(object sender, RoutedEventArgs e) => await state.StopServer();
    async void Restart_Click(object sender, RoutedEventArgs e) => await state.RestartServer();
    async void InstallCli_Click(object sender, RoutedEventArgs e) => await state.InstallCommandLineTool();

    void CopyList_Click(object sender, RoutedEventArgs e) => Hub.Shared.YourList.Copy.IsOpen = true;

    async void Download_Click(object sender, RoutedEventArgs e)
    {
        try { await Hub.Shared.YourList.Sync.DownloadAgain(); }
        catch (Exception x) { Updater.Log("download again: " + x); }
    }

    void ShowData_Click(object sender, RoutedEventArgs e)
    {
        var folder = state.Status?.DataFolder;
        if (folder == null || !Directory.Exists(folder)) return;
        Process.Start(new ProcessStartInfo("explorer.exe") { ArgumentList = { folder }, UseShellExecute = false });
    }

    static readonly string LicenseFile = Path.Combine(AppContext.BaseDirectory, "LICENSE.txt");
    static readonly string NoticesFile = Path.Combine(AppContext.BaseDirectory, "THIRD-PARTY-NOTICES.txt");

    void License_Click(object sender, RoutedEventArgs e) => OpenText(LicenseFile);
    void Notices_Click(object sender, RoutedEventArgs e) => OpenText(NoticesFile);

    // Notepad, not the .txt default: it is always there.
    static void OpenText(string file) =>
        Process.Start(new ProcessStartInfo("notepad.exe") { ArgumentList = { file }, UseShellExecute = false });

    async void CheckUpdates_Click(object sender, RoutedEventArgs e) => await Updater.Check(userAsked: true);

    void AskUninstall_Click(object sender, RoutedEventArgs e)
    {
        KeepDataBox.IsChecked = true; // never what was chosen before
        UninstallLayer.Visibility = Visibility.Visible;
        KeepDataBox.Focus();
    }

    void CancelUninstall_Click(object sender, RoutedEventArgs e) => CloseUninstall();

    void CloseUninstall()
    {
        UninstallLayer.Visibility = Visibility.Collapsed;
        UninstallButton.Focus();
    }

    async void Uninstall_Click(object sender, RoutedEventArgs e)
    {
        var deleteData = DeleteDataBox.IsChecked == true;
        CloseUninstall();
        while (await state.AgentsToClose() is { } inUse)
            if (!AppDialog.Ask(this, "Close your AI apps first", inUse, "Try again")) return;
        // Deleting a list takes a second yes.
        if (deleteData && !AppDialog.Ask(this, "Uninstall and delete everything?",
                "This removes Fetchup and deletes the list on this PC, settings and logs. It can’t be undone."
                + (string.IsNullOrEmpty(state.Status?.OnlineAddress) ? "" : "\n\nYour online list is not deleted: it stays online."),
                "Uninstall and delete", enterConfirms: false))
            return;
        var unsent = deleteData ? await state.UnsentWarning() : null;
        if (unsent != null && !AppDialog.Ask(this, "Delete changes that aren’t online?", unsent + " This can’t be undone.",
                "Delete everything anyway", enterConfirms: false))
            return;
        var problems = await state.Uninstall(deleteData, discardUnsent: unsent != null);
        if (problems.Count > 0) AppDialog.Tell(this, "Uninstall didn’t finish", string.Join("\n", problems));
    }

    void Window_PreviewKeyDown(object sender, KeyEventArgs e)
    {
        if (UninstallLayer.Visibility == Visibility.Visible)
        {
            if (e.Key == Key.Escape) CloseUninstall();
            e.Handled = e.Key == Key.Escape || (Keyboard.Modifiers.HasFlag(ModifierKeys.Control) && e.Key is (Key.Tab or Key.PageUp or Key.PageDown));
            return;
        }
        e.Handled = Question.HandleKey(e);
    }
}

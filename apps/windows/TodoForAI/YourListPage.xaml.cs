using System;
using System.ComponentModel;
using System.Threading.Tasks;
using System.Windows;
using System.Windows.Controls;
using System.Windows.Threading;
using TodoForAI.Core;

namespace TodoForAI;

/// <summary>Settings › Your list. What it says and does is in
/// Core\YourListModel.cs; this passes the clicks on.</summary>
public partial class YourListPage : UserControl
{
    readonly YourListModel model = Hub.Shared.YourList;

    public YourListPage()
    {
        InitializeComponent();
        DataContext = model;
        Loaded += (_, _) => { model.PropertyChanged -= Changed; model.PropertyChanged += Changed; Show(); };
        Unloaded += (_, _) => model.PropertyChanged -= Changed;
    }

    void Show()
    {
        SyncLine.Visibility = SyncChanges.Visibility = model.ShowsSync ? Visibility.Visible : Visibility.Collapsed;
        var trouble = !model.StatusNotice.IsGood;
        StatusCard.SetResourceReference(Border.BackgroundProperty, trouble ? "AskBackBrush" : "CardBrush");
        StatusCard.SetResourceReference(Border.BorderBrushProperty, trouble ? "AskLineBrush" : "LineBrush");
    }

    void Changed(object? sender, PropertyChangedEventArgs e)
    {
        if (e.PropertyName is nameof(YourListModel.ShowsSync) or nameof(YourListModel.StatusNotice)) Show();
        // A result can come below the edge of a small window.
        if (e.PropertyName == nameof(YourListModel.ShowsResult) && model.ShowsResult)
            Dispatcher.BeginInvoke(DispatcherPriority.Loaded, () => ResultCard.BringIntoView());
        // Where the list is now, is said at the top.
        if (e.PropertyName == nameof(YourListModel.HasMoved) && model.HasMoved) Scroller.ScrollToTop();
    }

    static async void Do(Func<Task> work)
    {
        try { await work(); }
        catch (Exception e) { Updater.Log("your list: " + e); }
    }

    void Connect_Click(object sender, RoutedEventArgs e) => model.BeginConnect();
    void Switch_Click(object sender, RoutedEventArgs e) => Do(model.SwitchBack);
    void SyncNow_Click(object sender, RoutedEventArgs e) => Do(model.Sync.SyncNow);

    static SyncChangeModel? ChangeOf(object sender) => ((FrameworkElement)sender).DataContext as SyncChangeModel;
    void AskDiscard_Click(object sender, RoutedEventArgs e) => ChangeOf(sender)?.AskDiscard();
    void KeepChange_Click(object sender, RoutedEventArgs e) => ChangeOf(sender)?.Keep();
    void Discard_Click(object sender, RoutedEventArgs e) { if (ChangeOf(sender) is { } c) Do(c.Discard); }
    void TryChange_Click(object sender, RoutedEventArgs e) { if (ChangeOf(sender) is { } c) Do(c.TryAgain); }
    void Restore_Click(object sender, RoutedEventArgs e) { if (ChangeOf(sender) is { } c) Do(c.Restore); }
}

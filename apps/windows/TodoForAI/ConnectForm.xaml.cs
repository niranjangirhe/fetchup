using System.ComponentModel;
using System.Windows;
using System.Windows.Controls;
using System.Windows.Threading;
using TodoForAI.Core;

namespace TodoForAI;

/// <summary>"Connect your online list". What it says and does is in
/// Core\YourListModel.cs.</summary>
public partial class ConnectForm : UserControl
{
    readonly YourListModel model = Hub.Shared.YourList;

    public ConnectForm()
    {
        InitializeComponent();
        DataContext = model;
        Loaded += (_, _) => { model.PropertyChanged -= Changed; model.PropertyChanged += Changed; Show(); };
        Unloaded += (_, _) => model.PropertyChanged -= Changed;
    }

    public void FocusFirst() => Fields.FocusFirst();

    void Changed(object? sender, PropertyChangedEventArgs e)
    {
        if (e.PropertyName is nameof(YourListModel.IsWorking) or nameof(YourListModel.HasResult)) Show();
    }

    void Show()
    {
        Fields.IsEnabled = model.CanChoose;
        Outcome.Visibility = model.HasResult ? Visibility.Visible : Visibility.Collapsed;
        // It can come below the edge of a small window.
        if (model.HasResult) Dispatcher.BeginInvoke(DispatcherPriority.Loaded, () => Outcome.BringIntoView());
    }
}

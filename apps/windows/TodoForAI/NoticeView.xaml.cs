using System.Windows;
using System.Windows.Controls;
using System.Windows.Threading;
using TodoForAI.Core;

namespace TodoForAI;

/// <summary>Shows a Notice, with its details and its button.</summary>
public partial class NoticeView : UserControl
{
    public NoticeView() => InitializeComponent();

    void Details_Click(object sender, RoutedEventArgs e)
    {
        if (DataContext is not Notice n) return;
        n.ShowsDetail = !n.ShowsDetail;
        if (n.ShowsDetail) Dispatcher.BeginInvoke(DispatcherPriority.Loaded, () => BringIntoView());
    }

    async void Notice_Click(object sender, RoutedEventArgs e)
    {
        try { if (DataContext is Notice n) await n.Press(); }
        catch (System.Exception x) { Updater.Log("your list: " + x); }
    }
}

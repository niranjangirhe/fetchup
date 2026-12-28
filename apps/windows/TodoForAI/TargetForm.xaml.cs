using System;
using System.Windows;
using System.Windows.Controls;
using System.Windows.Threading;
using TodoForAI.Core;

namespace TodoForAI;

/// <summary>The fields for an online list (DatabaseTarget).</summary>
public partial class TargetForm : UserControl
{
    const string Guide = "https://fetchup.dev/guides/host-it-yourself/";

    public TargetForm() => InitializeComponent();

    /// <summary>To the first field.</summary>
    public void FocusFirst() => Dispatcher.BeginInvoke(DispatcherPriority.Input, () =>
    {
        var box = DataContext is DatabaseTarget { UsesParts: true } ? HostBox : AddressBox;
        box.Focus();
        box.SelectAll();
    });

    void Guide_Click(object sender, RoutedEventArgs e) => Ui.OpenInBrowser(Guide);
    void Parts_Click(object sender, RoutedEventArgs e) => Use(parts: true);
    void Whole_Click(object sender, RoutedEventArgs e) => Use(parts: false);

    void Use(bool parts)
    {
        if (DataContext is not DatabaseTarget t) return;
        t.UsesParts = parts;
        FocusFirst();
    }
}

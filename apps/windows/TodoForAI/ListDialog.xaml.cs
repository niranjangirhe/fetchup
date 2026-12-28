using System;
using System.ComponentModel;
using System.Threading.Tasks;
using System.Windows;
using System.Windows.Controls;
using System.Windows.Input;
using System.Windows.Threading;
using TodoForAI.Core;

namespace TodoForAI;

/// <summary>What lies over the settings or setup window about the list:
/// connecting an online one, the question before a switch, and copying from
/// another list. One at a time.</summary>
public partial class ListDialog : UserControl
{
    readonly YourListModel model = Hub.Shared.YourList;
    /// <summary>What had the focus before.</summary>
    IInputElement? before;

    public ListDialog()
    {
        InitializeComponent();
        DataContext = model;
        Loaded += (_, _) =>
        {
            model.PropertyChanged -= Changed; model.PropertyChanged += Changed;
            model.Copy.PropertyChanged -= Changed; model.Copy.PropertyChanged += Changed;
            Update();
        };
        Unloaded += (_, _) => { model.PropertyChanged -= Changed; model.Copy.PropertyChanged -= Changed; };
    }

    /// <summary>In setup the form is a page of the window itself.</summary>
    public bool InSetup { get; set; }

    void Changed(object? sender, PropertyChangedEventArgs e)
    {
        if (e.PropertyName is nameof(YourListModel.ShowsConnect) or nameof(YourListModel.HasQuestion) or nameof(CopyModel.IsOpen)
            or nameof(CopyModel.IsAnother) or nameof(CopyModel.HasNotice)) Update();
    }

    void Update()
    {
        var question = model.HasQuestion;
        var connect = model.ShowsConnect && !InSetup;
        var copy = model.Copy.IsOpen && !question && !connect && !InSetup;
        CopyFields.Visibility = Seen(model.Copy.IsAnother);
        CopyNotice.Visibility = Seen(model.Copy.HasNotice);

        var card = question ? QuestionCard : connect ? ConnectCard : copy ? CopyCard : null;
        if (card is { Visibility: Visibility.Visible } && Visibility == Visibility.Visible) return;
        if (card == null && Visibility != Visibility.Visible) return;
        if (Visibility != Visibility.Visible) before = Keyboard.FocusedElement;
        foreach (var c in new[] { QuestionCard, ConnectCard, CopyCard }) c.Visibility = Seen(c == card);
        Visibility = Seen(card != null);
        if (card == null)
        {
            Dispatcher.BeginInvoke(DispatcherPriority.Input, () => { if (before is UIElement { IsVisible: true, IsEnabled: true } b) b.Focus(); before = null; });
            return;
        }
        Dispatcher.BeginInvoke(DispatcherPriority.Input, () =>
        {
            if (question) GoButton.Focus();
            else if (connect) Form.FocusFirst();
            else if (model.Copy.IsAnother) CopyFields.FocusFirst();
            else CloseCopy.Focus();
        });
    }

    static Visibility Seen(bool yes) => yes ? Visibility.Visible : Visibility.Collapsed;

    /// <summary>Esc cancels and Enter goes ahead, wherever the focus is.</summary>
    public bool HandleKey(KeyEventArgs e)
    {
        if (Visibility != Visibility.Visible) return false;
        var question = model.HasQuestion;
        var connect = ConnectCard.Visibility == Visibility.Visible;
        if (e.Key == Key.Escape)
        {
            if (question) model.Cancel();
            else if (connect) model.CancelConnect();
            else model.Copy.Close();
            return true;
        }
        if (e.Key == Key.Enter && Keyboard.FocusedElement is not Button)
        {
            if (question) Do(() => model.Go());
            else if (connect) Do(model.Connect);
            else Do(model.Copy.Press);
            return true;
        }
        // The pages behind don't change.
        return Keyboard.Modifiers.HasFlag(ModifierKeys.Control) && e.Key is (Key.Tab or Key.PageUp or Key.PageDown);
    }

    static async void Do(Func<Task> work)
    {
        try { await work(); }
        catch (Exception e) { Updater.Log("your list: " + e); }
    }

    void Connect_Click(object sender, RoutedEventArgs e) => Do(model.Connect);
    void CancelConnect_Click(object sender, RoutedEventArgs e) => model.CancelConnect();
    void Go_Click(object sender, RoutedEventArgs e) => Do(() => model.Go());
    void Other_Click(object sender, RoutedEventArgs e) => Do(() => model.Go(other: true));
    void Cancel_Click(object sender, RoutedEventArgs e) => model.Cancel();
    void Copy_Click(object sender, RoutedEventArgs e) => Do(model.Copy.Press);
    void CopyOther_Click(object sender, RoutedEventArgs e) => model.Copy.IsOther = true;
    void CopyAnother_Click(object sender, RoutedEventArgs e) => model.Copy.IsAnother = true;
    void CloseCopy_Click(object sender, RoutedEventArgs e) => model.Copy.Close();
}

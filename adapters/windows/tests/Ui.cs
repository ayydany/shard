using System.Windows;
using System.Windows.Automation;
using System.Windows.Controls;
using System.Windows.Controls.Primitives;
using System.Windows.Media;
using System.Windows.Media.Imaging;
using System.Windows.Threading;
using System.IO;

namespace Shard.Tests;

/// <summary>Stands in for shard.exe, and remembers what it was asked.</summary>
public class FakeHelper(string content) : IHelper
{
    public string Content { get; set; } = content;
    public string Alarms { get; set; } = "[]";
    public List<string> Calls { get; } = [];

    public Task<Answer> Run(params string[] args)
    {
        if (args[0] == "list")
        {
            return Task.FromResult(new Answer(0, Content, ""));
        }
        Calls.Add(string.Join(" ", args));
        return Task.FromResult(new Answer(0, args[0] == "alarms" ? Alarms : "Undo with: shard undo tok1\n", ""));
    }
}

/// <summary>WPF wants one application, on one thread of its own kind.</summary>
public static class Ui
{
    private static readonly Dispatcher Dispatcher = Start();

    private static Dispatcher Start()
    {
        var ready = new TaskCompletionSource<Dispatcher>();
        var thread = new Thread(() =>
        {
            _ = new Application { ShutdownMode = ShutdownMode.OnExplicitShutdown, ThemeMode = ThemeMode.Light };
            ready.SetResult(Dispatcher.CurrentDispatcher);
            Dispatcher.Run();
        }) { IsBackground = true };
        thread.SetApartmentState(ApartmentState.STA);
        thread.Start();
        return ready.Task.Result;
    }

    public static void Run(Action action) => Dispatcher.Invoke(action);

    public static void Settle() => Dispatcher.Invoke(() => { }, DispatcherPriority.ApplicationIdle);

    public static IEnumerable<T> All<T>(DependencyObject root, string id) where T : FrameworkElement
    {
        for (var i = 0; i < VisualTreeHelper.GetChildrenCount(root); i++)
        {
            var child = VisualTreeHelper.GetChild(root, i);
            if (child is T found && found.IsVisible && AutomationProperties.GetAutomationId(found) == id)
            {
                yield return found;
            }
            foreach (var deeper in All<T>(child, id))
            {
                yield return deeper;
            }
        }
    }

    public static void Click(DependencyObject root, string id, int nth = 0)
    {
        var button = All<ButtonBase>(root, id).ElementAt(nth);
        if (button is ToggleButton toggle)
        {
            toggle.IsChecked = toggle is RadioButton || toggle.IsChecked != true;
        }
        button.RaiseEvent(new RoutedEventArgs(ButtonBase.ClickEvent));
        Settle();
    }

    public static void Choose(ContextMenu menu, string label)
    {
        menu.Items.OfType<MenuItem>().Single(item => (string)item.Header == label).RaiseEvent(new RoutedEventArgs(MenuItem.ClickEvent));
        menu.IsOpen = false;
        Settle();
    }

    /// <summary>Saves a picture when SHARD_PICTURES names a folder for them.</summary>
    public static void Picture(FrameworkElement view, string name)
    {
        if (Environment.GetEnvironmentVariable("SHARD_PICTURES") is not { Length: > 0 } folder)
        {
            return;
        }
        Settle();
        const int scale = 2;
        var picture = new RenderTargetBitmap((int)view.ActualWidth * scale, (int)view.ActualHeight * scale, 96 * scale, 96 * scale, PixelFormats.Pbgra32);
        picture.Render(view);
        var png = new PngBitmapEncoder { Frames = { BitmapFrame.Create(picture) } };
        Directory.CreateDirectory(folder);
        using var file = File.Create(Path.Combine(folder, name + ".png"));
        png.Save(file);
    }
}

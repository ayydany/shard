using System.Runtime.InteropServices;
using System.Windows;
using System.Windows.Input;
using System.Windows.Interop;

namespace Shard;

/// <summary>Opens the panel above the tray, and closes it on a click elsewhere.</summary>
public partial class PanelWindow : Window
{
    private const int Gap = 12;
    private readonly Backend backend;
    private readonly PanelView view;
    private DateTime closed;

    public PanelWindow(Backend backend)
    {
        this.backend = backend;
        Content = view = new PanelView(backend);
        Title = "Shard";
        Width = 440;
        Height = 600;
        ResizeMode = ResizeMode.NoResize;
        ShowInTaskbar = false;
        Topmost = true;
        WindowStyle = WindowStyle.None;
        Deactivated += (_, _) => PutAway();
        PreviewKeyDown += (_, e) =>
        {
            if (e.Key == Key.Escape && !view.Escape())
            {
                PutAway();
            }
        };
        SourceInitialized += (_, _) =>
        {
            const int cornerPreference = 33;
            var round = 2;
            _ = DwmSetWindowAttribute(new WindowInteropHelper(this).Handle, cornerPreference, ref round, sizeof(int));
        };
    }

    public void Toggle()
    {
        // The click on the tray icon has just closed it, and must not open it again.
        if (DateTime.UtcNow - closed > TimeSpan.FromMilliseconds(300))
        {
            Open();
        }
    }

    public void Open()
    {
        var area = SystemParameters.WorkArea;
        Height = Math.Min(600, area.Height - 2 * Gap);
        Left = area.Right - Width - Gap;
        Top = area.Bottom - Height - Gap;
        Show();
        Activate();
        view.FocusField();
        _ = backend.Reload();
    }

    private void PutAway()
    {
        if (IsVisible)
        {
            closed = DateTime.UtcNow;
            Hide();
        }
    }

    [LibraryImport("dwmapi.dll")]
    private static partial int DwmSetWindowAttribute(nint window, int attribute, ref int value, int size);
}

using System.Windows;
using System.Windows.Threading;

namespace Shard;

/// <summary>Lives in the tray, and looks for changes and alarms by itself.</summary>
public partial class App : Application
{
    private const string Name = "ayydany.Shard";
    private Mutex? only;
    private EventWaitHandle? open;
    private Tray? tray;

    protected override void OnStartup(StartupEventArgs e)
    {
        base.OnStartup(e);
        // Starting Shard again opens the panel of the one that runs.
        open = new EventWaitHandle(false, EventResetMode.AutoReset, Name + ".open");
        only = new Mutex(true, Name, out var first);
        if (!first)
        {
            open.Set();
            Shutdown();
            return;
        }

        var backend = new Backend(new Helper());
        var panel = new PanelWindow(backend);
        tray = new Tray(backend, panel.Toggle, Shutdown);
        var alarms = new Alarms(backend, Name);
        ThreadPool.RegisterWaitForSingleObject(open, (_, _) => Dispatcher.BeginInvoke(panel.Open), null, -1, false);

        var refresh = Every(30, () => backend.Reload());
        panel.IsVisibleChanged += (_, _) => refresh.Interval = TimeSpan.FromSeconds(panel.IsVisible ? 5 : 30);
        Every(10, alarms.Look);
        if (!e.Args.Contains("--hidden"))
        {
            panel.Open();
        }
    }

    protected override void OnExit(ExitEventArgs e)
    {
        tray?.Dispose();
        base.OnExit(e);
    }

    private static DispatcherTimer Every(int seconds, Func<Task> action)
    {
        var timer = new DispatcherTimer { Interval = TimeSpan.FromSeconds(seconds) };
        var busy = false;
        async void Tick(object? sender, EventArgs e)
        {
            if (busy)
            {
                return;
            }
            busy = true;
            try
            {
                await action();
            }
            finally
            {
                busy = false;
            }
        }
        timer.Tick += Tick;
        timer.Start();
        Tick(null, EventArgs.Empty);
        return timer;
    }
}

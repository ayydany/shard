using System.IO;
using System.Runtime.InteropServices;
using System.Windows;
using System.Windows.Threading;
using Microsoft.Win32;
using Windows.Data.Xml.Dom;
using Windows.UI.Notifications;

namespace Shard;

/// <summary>Shows an alarm as a notification that stays until someone answers it.</summary>
public class Alarms
{
    private readonly Backend backend;
    private readonly string name;
    private readonly Dispatcher dispatcher = Dispatcher.CurrentDispatcher;
    // Windows only reports clicks on notifications that are still in memory.
    private readonly List<ToastNotification> shown = [];

    public Alarms(Backend backend, string name)
    {
        this.backend = backend;
        this.name = name;
        // Without a package, this is how Windows learns whose notifications they are.
        using var key = Registry.CurrentUser.CreateSubKey(@"Software\Classes\AppUserModelId\" + name);
        key.SetValue("DisplayName", "Shard");
        key.SetValue("IconUri", SaveIcon());
    }

    private static string SaveIcon()
    {
        var folder = Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData), "Shard");
        var path = Path.Combine(folder, "shard.ico");
        Directory.CreateDirectory(folder);
        using var from = Application.GetResourceStream(new Uri("pack://application:,,,/ShardApp;component/shard.ico")).Stream;
        using var to = File.Create(path);
        from.CopyTo(to);
        return path;
    }

    public async Task Look()
    {
        foreach (var alarm in await backend.TakeAlarms())
        {
            try
            {
                Show(alarm);
            }
            catch (COMException error)
            {
                backend.Fail($"The alarm for “{alarm.Text}” could not show: {error.Message}");
            }
        }
    }

    private void Show(Alarm alarm)
    {
        var toast = new ToastNotification(Describe(alarm));
        toast.Activated += (_, e) => dispatcher.BeginInvoke(async () =>
        {
            shown.Remove(toast);
            switch ((e as ToastActivatedEventArgs)?.Arguments)
            {
                case "done":
                    await backend.SetDone(alarm.Inbox, alarm.Id, true);
                    break;
                case "snooze":
                    await backend.Snooze(alarm);
                    break;
            }
        });
        toast.Dismissed += (_, _) => dispatcher.BeginInvoke(() => shown.Remove(toast));
        // Windows only knows the setting of an app that has shown something, so this
        // does not ask first. A blocked notification ends up here.
        toast.Failed += (_, e) => dispatcher.BeginInvoke(() =>
        {
            shown.Remove(toast);
            backend.Fail($"Windows did not show the alarm for “{alarm.Text}”. Check that Shard's notifications are on. ({e.ErrorCode.Message})");
        });
        shown.Add(toast);
        ToastNotificationManager.CreateToastNotifier(name).Show(toast);
    }

    public static XmlDocument Describe(Alarm alarm)
    {
        var xml = new XmlDocument();
        xml.LoadXml("""
            <toast scenario="reminder">
              <visual><binding template="ToastGeneric"><text/><text/></binding></visual>
              <audio src="ms-winsoundevent:Notification.Looping.Alarm" loop="false"/>
              <actions>
                <action content="Done" arguments="done"/>
                <action content="Snooze 10 min" arguments="snooze"/>
              </actions>
            </toast>
            """);
        var texts = xml.GetElementsByTagName("text");
        texts[0].InnerText = alarm.Title;
        texts[1].InnerText = alarm.Text;
        return xml;
    }
}

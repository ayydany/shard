using System.IO;
using System.Runtime.InteropServices;
using System.Windows;
using Drawing = System.Drawing;
using Forms = System.Windows.Forms;

namespace Shard;

/// <summary>The icon in the taskbar. A dot says that something is due or wrong.</summary>
public sealed partial class Tray : IDisposable
{
    private static readonly Dictionary<string, Drawing.Color> Dots = new()
    {
        ["due"] = Drawing.Color.FromArgb(0x4c, 0xa0, 0xff),
        ["warning"] = Drawing.Color.FromArgb(0xf7, 0xa8, 0x1b),
        ["danger"] = Drawing.Color.FromArgb(0xe8, 0x3b, 0x3b),
    };

    private readonly Backend backend;
    private readonly Forms.NotifyIcon icon;
    private string level = "";

    public Tray(Backend backend, Action toggle, Action quit)
    {
        this.backend = backend;
        var menu = new Forms.ContextMenuStrip();
        menu.Items.Add("Open Shard", null, (_, _) => toggle());
        menu.Items.Add("Quit", null, (_, _) => quit());
        icon = new() { ContextMenuStrip = menu, Icon = Draw(""), Text = "Shard", Visible = true };
        icon.MouseClick += (_, e) =>
        {
            if (e.Button == Forms.MouseButtons.Left)
            {
                toggle();
            }
        };
        backend.Changed += Update;
    }

    private void Update()
    {
        var bar = backend.Content?.Bar;
        icon.Text = Tip(backend.Error != "" ? [backend.Error] : bar?.Summary ?? []);
        var now = backend.Error != "" ? "warning" : bar?.Level ?? "";
        if (now != level)
        {
            level = now;
            var old = icon.Icon;
            icon.Icon = Draw(level);
            old?.Dispose();
        }
    }

    /// <summary>Windows allows 127 characters, so this keeps the lines that fit.</summary>
    public static string Tip(string[] lines)
    {
        const int most = 127;
        if (lines.Length == 0)
        {
            return "Nothing needs you right now";
        }
        var text = lines[0];
        foreach (var line in lines.Skip(1).TakeWhile(line => text.Length + line.Length + 1 <= most - 2))
        {
            text += "\n" + line;
        }
        return text.Length <= most ? text : text[..(most - 1)] + "…";
    }

    private static Drawing.Icon Draw(string level)
    {
        using var file = Application.GetResourceStream(new Uri("pack://application:,,,/ShardApp;component/shard.ico")).Stream;
        var plain = new Drawing.Icon(file, Forms.SystemInformation.SmallIconSize);
        if (!Dots.TryGetValue(level, out var colour))
        {
            return plain;
        }
        using (plain)
        using (var picture = plain.ToBitmap())
        {
            using (var canvas = Drawing.Graphics.FromImage(picture))
            using (var brush = new Drawing.SolidBrush(colour))
            {
                canvas.SmoothingMode = Drawing.Drawing2D.SmoothingMode.AntiAlias;
                var size = picture.Width * 0.45f;
                canvas.FillEllipse(brush, picture.Width - size - 0.5f, picture.Height - size - 0.5f, size, size);
            }
            var handle = picture.GetHicon();
            try
            {
                // Icon.Clone would still need the handle, so this copies the picture.
                using var borrowed = Drawing.Icon.FromHandle(handle);
                using var memory = new MemoryStream();
                borrowed.Save(memory);
                memory.Position = 0;
                return new Drawing.Icon(memory);
            }
            finally
            {
                DestroyIcon(handle);
            }
        }
    }

    public void Dispose()
    {
        backend.Changed -= Update;
        icon.Visible = false;
        icon.Dispose();
    }

    [LibraryImport("user32.dll")]
    [return: MarshalAs(UnmanagedType.Bool)]
    private static partial bool DestroyIcon(nint handle);
}

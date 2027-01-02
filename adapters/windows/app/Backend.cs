using System.Diagnostics;
using System.Text.RegularExpressions;

namespace Shard;

/// <summary>Everything the panel knows and can do. Only this class knows how the
/// helper spells it. It belongs to the thread of the panel.</summary>
public partial class Backend(IHelper helper)
{
    private string lastList = "";

    public Shown? Content { get; private set; }
    public string Error { get; private set; } = "";
    /// <summary>What the last change was, while it can still be taken back.</summary>
    public string UndoText { get; private set; } = "";
    public string UndoToken { get; private set; } = "";
    public bool Updating { get; private set; }

    public event Action? Changed;

    public async Task Reload(bool keepError = false)
    {
        var answer = await helper.Run("list", "--max-age", "60");
        var error = answer.Code == 0 ? keepError ? Error : "" : answer.Error;
        // Nothing moves on the screen when nothing changed.
        if (error == Error && (answer.Code != 0 || answer.Out == lastList))
        {
            return;
        }
        Error = error;
        if (answer.Code == 0)
        {
            lastList = answer.Out;
            Content = Shown.Parse<Shown>(answer.Out);
        }
        Changed?.Invoke();
    }

    private async Task<Answer> Send(params string[] args)
    {
        var answer = await helper.Run(args);
        Fail(answer.Code == 0 ? "" : answer.Error);
        return answer;
    }

    public void Fail(string error)
    {
        if (error != Error)
        {
            Error = error;
            Changed?.Invoke();
        }
    }

    // Any new change makes the previous undo useless, so it goes first.
    private async Task<bool> Change(string undoText, params string[] args)
    {
        ForgetUndo();
        var answer = await Send(args);
        var token = Token().Match(answer.Out);
        if (undoText != "" && token.Success)
        {
            (UndoText, UndoToken) = (undoText, token.Groups[1].Value);
            Changed?.Invoke();
        }
        await Reload(answer.Code != 0);
        return answer.Code == 0;
    }

    private void ForgetUndo()
    {
        if (UndoToken != "")
        {
            UndoToken = "";
            Changed?.Invoke();
        }
    }

    public Task Undo() => Change("", "undo", UndoToken);

    public Task<bool> Add(string inbox, string text, string day) => Change("", "add", "--profile", inbox, "--date", day, "--", text);

    public Task SetDone(string inbox, string task, bool done) => Change("", done ? "done" : "undone", "--profile", inbox, task);

    public Task Edit(string inbox, string task, string text) => Change("Task changed", "edit", "--profile", inbox, "--", task, text);

    public Task Delete(string inbox, TaskItem task) => Change($"Deleted “{task.Plain}”", "delete", "--profile", inbox, task.Id);

    public Task Move(string inbox, string task, string day) => Change("Task moved", "move", "--profile", inbox, task, day);

    public Task Clear(string inbox, string tag) => tag == ""
        ? Change("Completed tasks cleared", "clear", "--profile", inbox)
        : Change($"Completed #{tag} tasks cleared", "clear", "--profile", inbox, "--tag", tag);

    public Task Dismiss(string reminder) => Change("", "dismiss", "--", reminder);

    public Task<bool> WriteJournal(string date, string text) => Change("", "journal", "--date", date, "--", text);

    public Task ChooseProfile(string name) => Change("", "profile", name);

    /// <summary>When it works, the installer soon ends this program and starts the new one.</summary>
    public async Task Update()
    {
        Updating = true;
        Changed?.Invoke();
        if ((await Send("update")).Code != 0)
        {
            Updating = false;
            Changed?.Invoke();
        }
    }

    public async Task<Alarm[]> TakeAlarms()
    {
        // A failure here is one that the next Reload shows too.
        var answer = await helper.Run("alarms", "--as", "json");
        return answer.Code == 0 ? Shown.Parse<Alarm[]>(answer.Out) : [];
    }

    public Task Snooze(Alarm alarm) => Send("snooze", "--profile", alarm.Inbox, alarm.Id);

    public static void Open(string url)
    {
        if (Uri.TryCreate(url, UriKind.Absolute, out var found) && found.Scheme is ("https" or "http" or "obsidian"))
        {
            Process.Start(new ProcessStartInfo(url) { UseShellExecute = true })?.Dispose();
        }
    }

    [GeneratedRegex(@"undo (\w+)")]
    private static partial Regex Token();
}

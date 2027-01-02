using System.ComponentModel;
using System.Diagnostics;
using System.IO;
using System.Text;

namespace Shard;

public record Answer(int Code, string Out, string Error);

public interface IHelper
{
    Task<Answer> Run(params string[] args);
}

/// <summary>Runs the shard.exe beside this program, which has all the logic.</summary>
public class Helper : IHelper
{
    public async Task<Answer> Run(params string[] args)
    {
        var start = new ProcessStartInfo(Path.Combine(AppContext.BaseDirectory, "shard.exe"), args)
        {
            CreateNoWindow = true,
            RedirectStandardError = true,
            RedirectStandardOutput = true,
            StandardErrorEncoding = Encoding.UTF8,
            StandardOutputEncoding = Encoding.UTF8,
        };
        try
        {
            using var process = Process.Start(start)!;
            var output = process.StandardOutput.ReadToEndAsync();
            var error = process.StandardError.ReadToEndAsync();
            await process.WaitForExitAsync();
            return new(process.ExitCode, await output, (await error).Trim());
        }
        catch (Win32Exception)
        {
            return new(1, "", "The shard helper did not run. Install Shard again.");
        }
    }
}

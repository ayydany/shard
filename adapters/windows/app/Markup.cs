using System.Net;
using System.Text.RegularExpressions;
using System.Windows;
using System.Windows.Documents;
using System.Windows.Media;

namespace Shard;

/// <summary>Shows the little HTML that the helper makes: links, bold and code.</summary>
public static partial class Markup
{
    public static IEnumerable<Inline> Read(string html)
    {
        string tag = "", url = "";
        foreach (Match part in Part().Matches(html))
        {
            if (part.Groups["open"].Success)
            {
                (tag, url) = (part.Groups["open"].Value, WebUtility.HtmlDecode(part.Groups["url"].Value));
            }
            else if (part.Groups["close"].Success)
            {
                tag = "";
            }
            else
            {
                var run = new Run(WebUtility.HtmlDecode(part.Value));
                yield return tag switch
                {
                    "a" => Link(run, url),
                    "b" => new Bold(run),
                    "code" => new Span(run) { FontFamily = new FontFamily("Cascadia Mono, Consolas") },
                    _ => run,
                };
            }
        }
    }

    private static Hyperlink Link(Run text, string url)
    {
        var link = new Hyperlink(text) { ToolTip = url };
        link.Click += (_, _) => Backend.Open(url);
        return link;
    }

    [GeneratedRegex("""<(?<open>a|b|code)(?: href="(?<url>[^"]*)")?>|<(?<close>/\w+)>|[^<]+""")]
    private static partial Regex Part();
}

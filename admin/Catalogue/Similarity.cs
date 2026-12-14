using System.Text.RegularExpressions;

namespace Alongside.Admin.Catalogue;

public static partial class Similarity
{
    public static string NormalizeTitle(string title)
    {
        var lower = title.ToLowerInvariant();
        var stripped = Punctuation().Replace(lower, " ");
        var stopped = StopWords().Replace(stripped, " ");
        return Whitespace().Replace(stopped, " ").Trim();
    }

    public static double TitleSimilarity(string a, string b)
    {
        var left = Tokens(a);
        var right = Tokens(b);
        if (left.Count == 0 || right.Count == 0)
        {
            return 0;
        }

        var overlap = 0;
        foreach (var token in left)
        {
            if (right.Contains(token))
            {
                overlap++;
            }
        }

        return (double)overlap / (left.Count + right.Count - overlap);
    }

    public static bool IsSimilarToExisting(string title, IEnumerable<string> existingTitles, double threshold = 0.72)
    {
        var normalized = NormalizeTitle(title);
        foreach (var other in existingTitles)
        {
            if (NormalizeTitle(other) == normalized)
            {
                return true;
            }

            if (TitleSimilarity(title, other) >= threshold)
            {
                return true;
            }
        }

        return false;
    }

    public static string Slugify(string title, string ageWindow)
    {
        var slug = NonSlug().Replace(title.ToLowerInvariant(), "-").Trim('-');
        if (slug.Length > 140)
        {
            slug = slug[..140];
        }

        return $"{slug}-{ageWindow}";
    }

    private static HashSet<string> Tokens(string title)
    {
        var set = new HashSet<string>(StringComparer.Ordinal);
        foreach (var part in NormalizeTitle(title).Split(' ', StringSplitOptions.RemoveEmptyEntries))
        {
            if (part.Length >= 3)
            {
                set.Add(part);
            }
        }

        return set;
    }

    [GeneratedRegex(@"[^\p{L}\p{N}\s]", RegexOptions.CultureInvariant)]
    private static partial Regex Punctuation();

    [GeneratedRegex(
        @"\b(why|what|how|do|does|did|is|are|the|a|an|our|we|to|of|in|on|for|with)\b",
        RegexOptions.IgnoreCase | RegexOptions.CultureInvariant)]
    private static partial Regex StopWords();

    [GeneratedRegex(@"\s+", RegexOptions.CultureInvariant)]
    private static partial Regex Whitespace();

    [GeneratedRegex("[^a-z0-9]+", RegexOptions.CultureInvariant)]
    private static partial Regex NonSlug();
}

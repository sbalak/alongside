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

        return Jaccard(left, right);
    }

    public static bool IsSimilarToExisting(string title, IEnumerable<string> existingTitles)
    {
        foreach (var other in existingTitles)
        {
            if (IsSamePhenomenon(title, other))
            {
                return true;
            }
        }

        return false;
    }

    public static bool IsSamePhenomenon(string title, string other)
    {
        if (string.IsNullOrWhiteSpace(title) || string.IsNullOrWhiteSpace(other))
        {
            return false;
        }

        if (NormalizeTitle(title) == NormalizeTitle(other))
        {
            return true;
        }

        if (TitleSimilarity(title, other) >= 0.72)
        {
            return true;
        }

        var left = Tokens(title);
        var right = Tokens(other);
        if (left.Count == 0 || right.Count == 0)
        {
            return false;
        }

        var shorter = left.Count <= right.Count ? left : right;
        var longer = left.Count <= right.Count ? right : left;
        foreach (var token in shorter)
        {
            if (!longer.Contains(token))
            {
                return false;
            }
        }

        return longer.Count - shorter.Count <= 2;
    }

    public static bool IsDuplicate(TopicContent candidate, IEnumerable<TopicContent> existing)
    {
        foreach (var other in existing)
        {
            if (IsSamePhenomenon(candidate.Title, other.Title) || ExplanationsMatch(candidate, other))
            {
                return true;
            }
        }

        return false;
    }

    public static bool ExplanationsMatch(TopicContent candidate, TopicContent other)
    {
        var left = Tokens(Explanation(candidate));
        var right = Tokens(Explanation(other));
        if (left.Count < 8 || right.Count < 8)
        {
            return false;
        }

        return Jaccard(left, right) >= 0.6;
    }

    public static string PhenomenonKey(string title)
    {
        var tokens = Tokens(title).OrderBy(token => token, StringComparer.Ordinal).ToArray();
        if (tokens.Length == 0)
        {
            return NormalizeTitle(title);
        }

        return string.Join(' ', tokens);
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

    private static string Explanation(TopicContent topic) =>
        string.Join(' ', new[] { topic.Summary, topic.WhyReal, topic.WhatToNotice }.Where(part => !string.IsNullOrWhiteSpace(part)));

    private static double Jaccard(HashSet<string> left, HashSet<string> right)
    {
        var overlap = 0;
        foreach (var token in left)
        {
            if (right.Contains(token))
            {
                overlap++;
            }
        }

        var union = left.Count + right.Count - overlap;
        return union == 0 ? 0 : (double)overlap / union;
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

public readonly record struct TopicContent(string Title, string Subject, string Summary, string WhyReal, string WhatToNotice);

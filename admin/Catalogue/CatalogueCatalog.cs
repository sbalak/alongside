namespace Alongside.Admin.Catalogue;

public static class CatalogueCatalog
{
    public const int TargetPerAge = 365;

    public static readonly string[] LearningWorlds =
    [
        "the-human-world",
        "the-world-of-machines",
        "the-world-of-stories-and-history",
        "the-world-of-numbers",
        "the-world-around-us",
        "the-human-society",
    ];

    public static readonly IReadOnlyDictionary<string, string> WorldLabels =
        new Dictionary<string, string>(StringComparer.Ordinal)
        {
            ["the-human-world"] = "The Human World",
            ["the-world-of-machines"] = "The World of Machines",
            ["the-world-of-stories-and-history"] = "Stories & History",
            ["the-world-of-numbers"] = "The World of Numbers",
            ["the-world-around-us"] = "The World Around Us",
            ["the-human-society"] = "The Human Society",
        };

    public static readonly string[] Ages3To10 =
    [
        "3-4", "4-5", "5-6", "6-7", "7-8", "8-9", "9-10", "10-11",
    ];

    public static readonly string[] AllAges =
    [
        "3-4", "4-5", "5-6", "6-7", "7-8", "8-9", "9-10", "10-11",
        "11-12", "12-13", "13-14", "14-15", "15-16", "16-17", "17-18",
    ];

    public static readonly string[] Statuses = ["draft", "approved", "rejected"];

    private static readonly HashSet<string> WorldSet = new(LearningWorlds, StringComparer.Ordinal);

    public static bool IsLearningWorld(string? value) =>
        value is not null && WorldSet.Contains(value);

    public static bool IsStatus(string? value) =>
        value is "draft" or "approved" or "rejected";

    public static string WorldLabel(string slug) =>
        WorldLabels.TryGetValue(slug, out var label) ? label : slug;
}

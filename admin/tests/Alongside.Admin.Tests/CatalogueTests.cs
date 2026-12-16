using Alongside.Admin.Catalogue;

using Xunit;

namespace Alongside.Admin.Tests;

public sealed class CatalogueTests
{
    [Fact]
    public void PunctuationAndStopWordsCollapseToTheSameTitle()
    {
        Assert.Equal(
            Similarity.NormalizeTitle("Why do birds fly home?"),
            Similarity.NormalizeTitle("How do birds fly home"));
        Assert.True(Similarity.IsSimilarToExisting("Why do birds fly home?", ["How do birds fly home"]));
    }

    [Fact]
    public void DifferentSubjectsAreNotSimilar()
    {
        Assert.False(Similarity.IsSimilarToExisting(
            "Why is the sky blue",
            ["What is a volcano"]));
    }

    [Fact]
    public void PartialTokenOverlapStaysUnderTheThreshold()
    {
        Assert.True(Similarity.TitleSimilarity("birds flying south", "birds flying north") < 0.72);
        Assert.False(Similarity.IsSimilarToExisting("birds flying south", ["birds flying north"]));
    }

    [Fact]
    public void RewordedTitleIsTheSamePhenomenon()
    {
        Assert.True(Similarity.IsSamePhenomenon("Why is the sky blue?", "What makes the sky look blue?"));
        Assert.True(Similarity.IsSamePhenomenon("Why does it rain?", "What makes the rain fall?"));
    }

    [Fact]
    public void CopiedExplanationIsADuplicateAcrossAges()
    {
        const string shared = "Raindrops form when water vapor in a cloud cools and gathers into drops heavy enough to fall.";
        var younger = new TopicContent(
            "Why does rain fall?",
            "Rain",
            shared,
            "Clouds hold water until the drops get heavy.",
            "Watch the darkest part of a cloud.");
        var older = new TopicContent(
            "How do raindrops leave a cloud?",
            "Weather",
            shared,
            "Clouds hold water until the drops get heavy.",
            "Watch the darkest part of a cloud.");

        Assert.True(Similarity.ExplanationsMatch(younger, older));
        Assert.True(Similarity.IsDuplicate(older, [younger]));
    }

    [Fact]
    public void DifferentPhenomenaStayDistinct()
    {
        var puddle = new TopicContent(
            "Why do puddles disappear?",
            "Puddles",
            "Sun and moving air lift the water out of a puddle.",
            "The water turns into vapor and mixes with the air.",
            "A puddle is smaller by the afternoon.");
        var river = new TopicContent(
            "How does a river reach the sea?",
            "Rivers",
            "A river runs downhill and joins bigger water until it meets the ocean.",
            "Gravity keeps pulling the water along the lowest path.",
            "Find the place where two streams meet.");

        Assert.False(Similarity.IsDuplicate(puddle, [river]));
    }

    [Fact]
    public void DuplicateIndexesComeFromTheJudgeArray()
    {
        var matches = TopicGenerator.ReadDuplicateIndexes("""{"duplicateNewIndexes":[0, 2, 9]}""", 3);

        Assert.Contains(0, matches);
        Assert.Contains(2, matches);
        Assert.DoesNotContain(9, matches);
    }

    [Fact]
    public void MissingDuplicateIndexesAreRejected()
    {
        Assert.Throws<InvalidOperationException>(() =>
            TopicGenerator.ReadDuplicateIndexes("""{"topics":[]}""", 1));
    }

    [Fact]
    public void SlugUsesTheTitleAndAgeWindow()
    {
        Assert.Equal("why-is-the-sky-blue-4-5", Similarity.Slugify("Why is the Sky Blue?", "4-5"));
    }

    [Fact]
    public void LocalWritesAreAllowedAndProdWritesAreBlocked()
    {
        CatalogueOptions.EnsureWritesAllowed(new CatalogueOptions { Environment = "Local" });

        var ex = Assert.Throws<InvalidOperationException>(() =>
            CatalogueOptions.EnsureWritesAllowed(new CatalogueOptions
            {
                Environment = "Prod",
                AllowProdWrite = false,
            }));
        Assert.Contains("PROD", ex.Message, StringComparison.Ordinal);
    }

    [Fact]
    public void ProdWritesOpenWhenTheFlagIsSet()
    {
        CatalogueOptions.EnsureWritesAllowed(new CatalogueOptions
        {
            Environment = "production",
            AllowProdWrite = true,
            Prod = new SqlTargetOptions { ConnectionString = "Server=prod.database.windows.net;Database=alongside-data" },
        });
    }

    [Fact]
    public void UnknownEnvironmentIsRejected()
    {
        var options = new CatalogueOptions { Environment = "staging" };
        Assert.Throws<InvalidOperationException>(() => options.IsProd());
    }

    [Fact]
    public void ActiveConnectionFollowsTheSwitch()
    {
        var options = new CatalogueOptions
        {
            Environment = "LOCAL",
            Local = new SqlTargetOptions { ConnectionString = "Server=(localdb)\\MSSQLLocalDB;Database=alongside-db;Integrated Security=True" },
            Prod = new SqlTargetOptions { ConnectionString = "Server=prod.database.windows.net;Database=alongside-data" },
        };

        Assert.Contains("localdb", options.ActiveConnectionString(), StringComparison.OrdinalIgnoreCase);

        options.Environment = "Prod";
        Assert.Contains("prod.database.windows.net", options.ActiveConnectionString(), StringComparison.OrdinalIgnoreCase);
    }

    [Fact]
    public void BannerHidesThePassword()
    {
        var banner = CatalogueOptions.Describe(new CatalogueOptions
        {
            Environment = "Prod",
            Prod = new SqlTargetOptions
            {
                ConnectionString = "Server=tcp:alongside.database.windows.net,1433;Database=alongside-data;User ID=admin;Password=super-secret;Encrypt=True",
            },
        });

        Assert.Equal("PROD", banner.Label);
        Assert.Equal("alongside-data", banner.Database);
        Assert.DoesNotContain("super-secret", banner.Server, StringComparison.Ordinal);
        Assert.DoesNotContain("super-secret", banner.Database, StringComparison.Ordinal);
    }

    [Fact]
    public void ListenUrlMustStayOnLocalhost()
    {
        CatalogueOptions.EnsureLoopbackUrls("http://127.0.0.1:5080");
        CatalogueOptions.EnsureLoopbackUrls("http://localhost:5080");

        Assert.Throws<InvalidOperationException>(() =>
            CatalogueOptions.EnsureLoopbackUrls("http://0.0.0.0:5080"));
    }
}

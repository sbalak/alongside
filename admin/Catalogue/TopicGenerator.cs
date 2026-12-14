using System.Net.Http.Headers;
using System.Text;
using System.Text.Json;

using Microsoft.Data.SqlClient;
using Microsoft.Extensions.Options;

namespace Alongside.Admin.Catalogue;

public sealed class TopicGenerator(
    HttpClient http,
    CatalogueStore store,
    IOptionsMonitor<CatalogueOptions> options,
    ILogger<TopicGenerator> logger)
{
    private const int BatchSize = 25;

    public GenerationEstimate Estimate(string ageWindow, int requestedCount, TopicStats stats)
    {
        var count = Math.Clamp(requestedCount, 1, CatalogueCatalog.TargetPerAge);
        var existing = stats.ByAge.GetValueOrDefault(ageWindow);
        var remaining = Math.Max(CatalogueCatalog.TargetPerAge - existing, 0);
        var willGenerate = Math.Min(count, remaining);
        var ai = options.CurrentValue.Ai;
        var tokenEstimate = EstimateTokens(willGenerate == 0 ? count : willGenerate, stats.Total, ai);
        return new GenerationEstimate
        {
            AgeWindow = ageWindow,
            ExistingInWindow = existing,
            RemainingToCatalogue = remaining,
            CatalogueTarget = CatalogueCatalog.TargetPerAge,
            RequestCount = count,
            WillGenerate = willGenerate,
            Estimate = tokenEstimate,
        };
    }

    public async Task<GenerationOutcome> GenerateAsync(string ageWindow, int requestedCount, CancellationToken cancellationToken)
    {
        if (!CatalogueCatalog.Ages3To10.Contains(ageWindow, StringComparer.Ordinal))
        {
            throw new ArgumentException("Choose an age window from 3-4 through 10-11.");
        }

        var current = options.CurrentValue;
        var requested = Math.Clamp(requestedCount, 1, CatalogueCatalog.TargetPerAge);
        var existingTitles = await store.ListTitlesAsync(cancellationToken);
        var worldCounts = await store.CountByWorldAsync(ageWindow, cancellationToken);
        foreach (var world in CatalogueCatalog.LearningWorlds)
        {
            worldCounts.TryAdd(world, 0);
        }

        var alreadyInWindow = worldCounts.Values.Sum();
        var roomLeft = Math.Max(CatalogueCatalog.TargetPerAge - alreadyInWindow, 0);
        var need = Math.Min(requested, roomLeft);
        if (need == 0)
        {
            var message = roomLeft == 0
                ? $"{ageWindow} already has {alreadyInWindow} topics (catalogue full at {CatalogueCatalog.TargetPerAge})."
                : $"{ageWindow} has {alreadyInWindow} topics; nothing to create for the requested {requested}.";
            return GenerationOutcome.Empty(ageWindow, message, alreadyInWindow, roomLeft);
        }

        var provider = string.IsNullOrWhiteSpace(current.Ai.Provider) ? "azure_openai" : current.Ai.Provider.Trim();
        var model = current.Ai.Model?.Trim() ?? "";
        var runId = await store.CreateRunAsync(ageWindow, need, provider, model, cancellationToken);
        var created = 0;
        var skipped = 0;
        var promptTokens = 0;
        var completionTokens = 0;
        var workingTitles = existingTitles.ToList();
        var samples = new List<TopicSample>();

        try
        {
            var guard = 0;
            while (created < need && guard < 40)
            {
                guard++;
                var remaining = need - created;
                var ask = Math.Min(BatchSize, remaining + 5);
                var batch = await GenerateBatchAsync(ageWindow, ask, workingTitles, worldCounts, cancellationToken);
                promptTokens += batch.Usage.PromptTokens;
                completionTokens += batch.Usage.CompletionTokens;
                provider = batch.Provider;
                model = batch.Model;

                foreach (var draft in batch.Topics)
                {
                    if (created >= need)
                    {
                        break;
                    }

                    var title = draft.Title?.Trim() ?? "";
                    var world = draft.LearningWorld?.Trim() ?? "";
                    if (title.Length == 0 || !CatalogueCatalog.IsLearningWorld(world))
                    {
                        skipped++;
                        continue;
                    }

                    if (Similarity.IsSimilarToExisting(title, workingTitles))
                    {
                        skipped++;
                        continue;
                    }

                    try
                    {
                        await store.InsertDraftAsync(new DraftTopic
                        {
                            AgeWindow = ageWindow,
                            LearningWorld = world,
                            Subject = string.IsNullOrWhiteSpace(draft.Subject) ? "Curiosity" : draft.Subject.Trim(),
                            Title = title,
                            Summary = string.IsNullOrWhiteSpace(draft.Summary) ? title : draft.Summary.Trim(),
                            WhyReal = draft.WhyReal?.Trim() ?? "",
                            WhatToNotice = draft.WhatToNotice?.Trim() ?? "",
                            Provider = provider,
                            Model = model,
                        }, cancellationToken);
                    }
                    catch (SqlException ex) when (ex.Number is 2601 or 2627)
                    {
                        skipped++;
                        continue;
                    }

                    workingTitles.Add(title);
                    worldCounts[world] = worldCounts.GetValueOrDefault(world) + 1;
                    created++;
                    if (samples.Count < 8)
                    {
                        samples.Add(new TopicSample(title, world));
                    }
                }
            }

            await store.FinishRunAsync(new FinishRun
            {
                Id = runId,
                CreatedCount = created,
                SkippedSimilar = skipped,
                PromptTokens = promptTokens,
                CompletionTokens = completionTokens,
                TotalTokens = promptTokens + completionTokens,
                Status = "completed",
            }, CancellationToken.None);

            return new GenerationOutcome
            {
                Ok = true,
                RunId = runId,
                AgeWindow = ageWindow,
                Created = created,
                SkippedSimilar = skipped,
                Need = need,
                Model = model,
                Provider = provider,
                PromptTokens = promptTokens,
                CompletionTokens = completionTokens,
                Samples = samples,
                Note = "Drafts are saved with Status=draft and IsActive=0. Approve them on Topics before they go live.",
            };
        }
        catch (Exception ex)
        {
            logger.LogError(ex, "Catalogue generation failed for {AgeWindow}", ageWindow);
            try
            {
                await store.FinishRunAsync(new FinishRun
                {
                    Id = runId,
                    CreatedCount = created,
                    SkippedSimilar = skipped,
                    PromptTokens = promptTokens,
                    CompletionTokens = completionTokens,
                    TotalTokens = promptTokens + completionTokens,
                    Status = "failed",
                    ErrorMessage = ex.Message,
                }, CancellationToken.None);
            }
            catch (Exception finishEx)
            {
                logger.LogError(finishEx, "Failed to record generation run {RunId}", runId);
            }

            throw;
        }
    }

    private async Task<GeneratedBatch> GenerateBatchAsync(
        string ageWindow,
        int count,
        IReadOnlyList<string> avoidTitles,
        IReadOnlyDictionary<string, int> worldCounts,
        CancellationToken cancellationToken)
    {
        var ai = options.CurrentValue.Ai;
        var apiKey = ai.ApiKey?.Trim() ?? "";
        var model = ai.Model?.Trim() ?? "";
        var baseUrl = ai.BaseUrl?.Trim().TrimEnd('/') ?? "";
        var provider = string.IsNullOrWhiteSpace(ai.Provider) ? "azure_openai" : ai.Provider.Trim();
        if (apiKey.Length == 0 || model.Length == 0 || baseUrl.Length == 0)
        {
            throw new InvalidOperationException(
                "Azure OpenAI is not configured. Set Catalogue:Ai:ApiKey, Catalogue:Ai:Model, and Catalogue:Ai:BaseUrl in appsettings.overrides.json.");
        }

        var avoid = avoidTitles.Take(350).ToArray();
        var balance = string.Join(", ", worldCounts.Select(pair => $"{pair.Key}: {pair.Value}"));
        var userPrompt = $"""
            Create {count} new unique topics for age window {ageWindow}.

            Current world counts in this window (prefer worlds with fewer): {(balance.Length == 0 ? "none yet" : balance)}

            Avoid these existing titles (do not rewrite them):
            {(avoid.Length == 0 ? "(none)" : string.Join("\n", avoid.Select(title => "- " + title)))}

            Return JSON with a "topics" array of exactly {count} items when possible.
            """;

        var payload = JsonSerializer.Serialize(new Dictionary<string, object?>
        {
            ["model"] = model,
            ["instructions"] = SystemPrompt(ageWindow),
            ["input"] = userPrompt,
            ["max_output_tokens"] = 8000,
            ["text"] = new Dictionary<string, object?>
            {
                ["format"] = new Dictionary<string, object?> { ["type"] = "json_object" },
            },
        });

        using var request = new HttpRequestMessage(HttpMethod.Post, baseUrl + "/responses");
        request.Headers.TryAddWithoutValidation("api-key", apiKey);
        request.Content = new StringContent(payload, Encoding.UTF8);
        request.Content.Headers.ContentType = new MediaTypeHeaderValue("application/json");

        using var response = await http.SendAsync(request, cancellationToken);
        var rawText = await response.Content.ReadAsStringAsync(cancellationToken);
        if (!response.IsSuccessStatusCode)
        {
            var detail = rawText.Length <= 400 ? rawText : rawText[..400];
            throw new InvalidOperationException($"Azure OpenAI status {(int)response.StatusCode}: {detail}");
        }

        using var document = JsonDocument.Parse(rawText);
        var usage = ReadUsage(document.RootElement);
        var jsonText = ExtractOutputText(document.RootElement);
        var topics = ReadTopics(jsonText);
        return new GeneratedBatch(topics, usage, model, provider);
    }

    private static TokenEstimate EstimateTokens(int targetCount, int existingTitleCount, AiOptions ai)
    {
        var batches = (int)Math.Ceiling(targetCount / (double)BatchSize);
        if (batches < 1)
        {
            batches = 1;
        }

        var promptPerBatch = 1800 + Math.Min(existingTitleCount, 400) * 12 + 400;
        var completionPerBatch = BatchSize * 140;
        var promptTokens = batches * promptPerBatch;
        var completionTokens = batches * completionPerBatch;
        var inputRate = ai.EstimateInputPerMillion <= 0 ? 2.50m : ai.EstimateInputPerMillion;
        var outputRate = ai.EstimateOutputPerMillion <= 0 ? 10.00m : ai.EstimateOutputPerMillion;
        var usd = (promptTokens / 1_000_000m) * inputRate + (completionTokens / 1_000_000m) * outputRate;
        return new TokenEstimate
        {
            Batches = batches,
            BatchSize = BatchSize,
            PromptTokens = promptTokens,
            CompletionTokens = completionTokens,
            TotalTokens = promptTokens + completionTokens,
            EstimatedUsd = decimal.Round(usd, 2, MidpointRounding.AwayFromZero),
            Model = string.IsNullOrWhiteSpace(ai.Model) ? "(set Catalogue:Ai:Model)" : ai.Model.Trim(),
            Provider = string.IsNullOrWhiteSpace(ai.Provider) ? "azure_openai" : ai.Provider.Trim(),
            Note = "Estimate only. Actual usage depends on how many similar drafts are skipped and retried.",
        };
    }

    private static string SystemPrompt(string ageWindow) =>
        $"""
        You write unique discovery topics for The World with Me (With Me), a parent–child curiosity catalogue.

        Rules:
        - Age window {ageWindow}: topics must fit that year of life (birthday year band).
        - Each topic is one real thing a parent and child can wonder about together.
        - Spread across six learning worlds evenly when possible.
        - Worlds (use these exact slugs): the-human-world, the-world-of-machines, the-world-of-stories-and-history, the-world-of-numbers, the-world-around-us, the-human-society.
        - Titles are short curiosity questions (Why / How / What…).
        - Summary ≤ 280 chars. whyReal and whatToNotice ≤ 400 chars each.
        - No medical diagnosis, unsafe activities, or fantasy stated as fact.
        - Do NOT repeat or paraphrase any title in the avoid list — same idea in different words counts as a duplicate.
        - Return JSON only: {JsonShape}
        """;

    private const string JsonShape = """{ "topics": [ { "learningWorld", "subject", "title", "summary", "whyReal", "whatToNotice" } ] }""";

    private static AiUsage ReadUsage(JsonElement root)
    {
        if (!root.TryGetProperty("usage", out var usage) || usage.ValueKind != JsonValueKind.Object)
        {
            return new AiUsage(0, 0, 0);
        }

        var prompt = ReadInt(usage, "input_tokens", "prompt_tokens");
        var completion = ReadInt(usage, "output_tokens", "completion_tokens");
        var total = ReadInt(usage, "total_tokens");
        if (total == 0)
        {
            total = prompt + completion;
        }

        return new AiUsage(prompt, completion, total);
    }

    private static int ReadInt(JsonElement usage, params string[] names)
    {
        foreach (var name in names)
        {
            if (usage.TryGetProperty(name, out var value) && value.TryGetInt32(out var number))
            {
                return number;
            }
        }

        return 0;
    }

    private static string ExtractOutputText(JsonElement root)
    {
        if (root.TryGetProperty("output_text", out var direct)
            && direct.ValueKind == JsonValueKind.String
            && !string.IsNullOrWhiteSpace(direct.GetString()))
        {
            return direct.GetString()!.Trim();
        }

        var parts = new StringBuilder();
        if (root.TryGetProperty("output", out var output) && output.ValueKind == JsonValueKind.Array)
        {
            foreach (var item in output.EnumerateArray())
            {
                if (!item.TryGetProperty("content", out var content) || content.ValueKind != JsonValueKind.Array)
                {
                    continue;
                }

                foreach (var block in content.EnumerateArray())
                {
                    var type = block.TryGetProperty("type", out var typeElement) ? typeElement.GetString() : null;
                    if (type == "output_text"
                        && block.TryGetProperty("text", out var textElement)
                        && textElement.ValueKind == JsonValueKind.String)
                    {
                        parts.AppendLine(textElement.GetString());
                    }
                }
            }
        }

        var text = parts.ToString().Trim();
        if (text.Length == 0)
        {
            throw new InvalidOperationException("Azure response had no output text.");
        }

        return text;
    }

    private static IReadOnlyList<GeneratedTopic> ReadTopics(string jsonText)
    {
        using var document = JsonDocument.Parse(jsonText);
        if (!document.RootElement.TryGetProperty("topics", out var topics) || topics.ValueKind != JsonValueKind.Array)
        {
            return [];
        }

        var list = new List<GeneratedTopic>();
        foreach (var item in topics.EnumerateArray())
        {
            list.Add(new GeneratedTopic
            {
                LearningWorld = ReadString(item, "learningWorld"),
                Subject = ReadString(item, "subject"),
                Title = ReadString(item, "title"),
                Summary = ReadString(item, "summary"),
                WhyReal = ReadString(item, "whyReal"),
                WhatToNotice = ReadString(item, "whatToNotice"),
            });
        }

        return list;
    }

    private static string ReadString(JsonElement item, string name) =>
        item.TryGetProperty(name, out var value) && value.ValueKind == JsonValueKind.String
            ? value.GetString() ?? ""
            : "";

    private sealed record GeneratedBatch(
        IReadOnlyList<GeneratedTopic> Topics,
        AiUsage Usage,
        string Model,
        string Provider);
}

public sealed class GeneratedTopic
{
    public string? LearningWorld { get; init; }

    public string? Subject { get; init; }

    public string? Title { get; init; }

    public string? Summary { get; init; }

    public string? WhyReal { get; init; }

    public string? WhatToNotice { get; init; }
}

public readonly record struct AiUsage(int PromptTokens, int CompletionTokens, int TotalTokens);

public sealed class TokenEstimate
{
    public int Batches { get; init; }

    public int BatchSize { get; init; }

    public int PromptTokens { get; init; }

    public int CompletionTokens { get; init; }

    public int TotalTokens { get; init; }

    public decimal EstimatedUsd { get; init; }

    public string Model { get; init; } = "";

    public string Provider { get; init; } = "";

    public string Note { get; init; } = "";
}

public sealed class GenerationEstimate
{
    public string AgeWindow { get; init; } = "";

    public int ExistingInWindow { get; init; }

    public int RemainingToCatalogue { get; init; }

    public int CatalogueTarget { get; init; }

    public int RequestCount { get; init; }

    public int WillGenerate { get; init; }

    public TokenEstimate Estimate { get; init; } = new();
}

public sealed class GenerationOutcome
{
    public bool Ok { get; init; }

    public string? Message { get; init; }

    public Guid? RunId { get; init; }

    public string AgeWindow { get; init; } = "";

    public int Created { get; init; }

    public int SkippedSimilar { get; init; }

    public int Need { get; init; }

    public string Model { get; init; } = "";

    public string Provider { get; init; } = "";

    public int PromptTokens { get; init; }

    public int CompletionTokens { get; init; }

    public IReadOnlyList<TopicSample> Samples { get; init; } = [];

    public string? Note { get; init; }

    public static GenerationOutcome Empty(string ageWindow, string message, int alreadyInWindow, int roomLeft) =>
        new()
        {
            Ok = true,
            Message = message,
            AgeWindow = ageWindow,
            Need = 0,
            Note = $"Already in window: {alreadyInWindow}. Room left: {roomLeft}.",
        };
}

public sealed record TopicSample(string Title, string LearningWorld);

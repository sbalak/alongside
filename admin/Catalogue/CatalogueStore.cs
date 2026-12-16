using System.Data;
using System.Globalization;

using Microsoft.Data.SqlClient;
using Microsoft.Extensions.Options;

namespace Alongside.Admin.Catalogue;

public sealed class CatalogueStore(IOptionsMonitor<CatalogueOptions> options)
{
    public async Task<TopicStats> GetStatsAsync(CancellationToken cancellationToken)
    {
        await using var connection = await OpenAsync(write: false, cancellationToken);
        await using var summary = new SqlCommand(
            """
            SELECT
              COUNT(*),
              COALESCE(SUM(CASE WHEN Status = N'approved' AND IsActive = 1 THEN 1 ELSE 0 END), 0),
              COALESCE(SUM(CASE WHEN Status = N'draft' THEN 1 ELSE 0 END), 0),
              COALESCE(SUM(CASE WHEN GenerationModel IS NOT NULL AND GenerationModel <> N'' THEN 1 ELSE 0 END), 0)
            FROM Topics
            """,
            connection);
        await using var summaryReader = await summary.ExecuteReaderAsync(cancellationToken);
        if (!await summaryReader.ReadAsync(cancellationToken))
        {
            throw new InvalidOperationException("Catalogue stats query returned no row.");
        }

        var stats = new TopicStats
        {
            Total = ReadCount(summaryReader, 0),
            LiveApproved = ReadCount(summaryReader, 1),
            Draft = ReadCount(summaryReader, 2),
            WithModel = ReadCount(summaryReader, 3),
        };
        await summaryReader.DisposeAsync();

        stats.ByAge = await CountMapAsync(connection, "SELECT AgeWindow, COUNT(*) FROM Topics GROUP BY AgeWindow", cancellationToken);
        stats.ByStatus = await CountMapAsync(connection, "SELECT Status, COUNT(*) FROM Topics GROUP BY Status", cancellationToken);
        stats.ByWorld = await CountMapAsync(connection, "SELECT LearningWorld, COUNT(*) FROM Topics GROUP BY LearningWorld", cancellationToken);
        return stats;
    }

    public async Task<IReadOnlyList<TopicRow>> ListTopicsAsync(TopicFilter filter, CancellationToken cancellationToken)
    {
        var where = new List<string> { "1=1" };
        await using var connection = await OpenAsync(write: false, cancellationToken);
        await using var command = connection.CreateCommand();

        if (!string.IsNullOrWhiteSpace(filter.AgeWindow))
        {
            where.Add("AgeWindow = @age");
            command.Parameters.Add("@age", SqlDbType.NVarChar, 20).Value = filter.AgeWindow.Trim();
        }

        if (!string.IsNullOrWhiteSpace(filter.Status))
        {
            where.Add("Status = @status");
            command.Parameters.Add("@status", SqlDbType.NVarChar, 20).Value = filter.Status.Trim();
        }

        if (!string.IsNullOrWhiteSpace(filter.LearningWorld))
        {
            where.Add("LearningWorld = @world");
            command.Parameters.Add("@world", SqlDbType.NVarChar, 50).Value = filter.LearningWorld.Trim();
        }

        if (!string.IsNullOrWhiteSpace(filter.Query))
        {
            where.Add("(Title LIKE @q OR Subject LIKE @q OR Summary LIKE @q)");
            command.Parameters.Add("@q", SqlDbType.NVarChar, 220).Value = "%" + EscapeLike(Trim(filter.Query, 200)) + "%";
        }

        var limit = Math.Clamp(filter.Limit ?? 200, 1, 1000);
        command.Parameters.Add("@limit", SqlDbType.Int).Value = limit;
        command.CommandText = $"""
            SELECT TOP (@limit)
              Id, Slug, AgeWindow, LearningWorld, Subject, Title, Summary,
              WhyReal, WhatToNotice, IsActive, Status, GenerationProvider, GenerationModel,
              GeneratedAtUtc, CreatedAtUtc, UpdatedAtUtc
            FROM Topics
            WHERE {string.Join(" AND ", where)}
            ORDER BY UpdatedAtUtc DESC
            """;

        var rows = new List<TopicRow>();
        await using var reader = await command.ExecuteReaderAsync(cancellationToken);
        while (await reader.ReadAsync(cancellationToken))
        {
            rows.Add(ReadTopic(reader));
        }

        return rows;
    }

    public async Task<IReadOnlyList<TopicContent>> ListTopicContentAsync(CancellationToken cancellationToken)
    {
        await using var connection = await OpenAsync(write: false, cancellationToken);
        await using var command = new SqlCommand(
            """
            SELECT Title, Subject, Summary, WhyReal, WhatToNotice
            FROM Topics
            ORDER BY Title
            """,
            connection);
        var topics = new List<TopicContent>();
        await using var reader = await command.ExecuteReaderAsync(cancellationToken);
        while (await reader.ReadAsync(cancellationToken))
        {
            topics.Add(new TopicContent(
                reader.GetString(0),
                reader.GetString(1),
                reader.GetString(2),
                reader.IsDBNull(3) ? "" : reader.GetString(3),
                reader.IsDBNull(4) ? "" : reader.GetString(4)));
        }

        return topics;
    }

    public async Task<Dictionary<string, int>> CountByWorldAsync(string ageWindow, CancellationToken cancellationToken)
    {
        await using var connection = await OpenAsync(write: false, cancellationToken);
        await using var command = new SqlCommand(
            """
            SELECT LearningWorld, COUNT(*)
            FROM Topics
            WHERE AgeWindow = @age AND Status <> N'rejected'
            GROUP BY LearningWorld
            """,
            connection);
        command.Parameters.Add("@age", SqlDbType.NVarChar, 20).Value = ageWindow;
        var counts = new Dictionary<string, int>(StringComparer.Ordinal);
        await using var reader = await command.ExecuteReaderAsync(cancellationToken);
        while (await reader.ReadAsync(cancellationToken))
        {
            counts[reader.GetString(0)] = ReadCount(reader, 1);
        }

        return counts;
    }

    public async Task<(Guid Id, string Slug)> InsertDraftAsync(DraftTopic topic, CancellationToken cancellationToken)
    {
        if (!CatalogueCatalog.IsLearningWorld(topic.LearningWorld))
        {
            throw new ArgumentException("Unknown learning world.");
        }

        var title = RequiredClip(topic.Title, 200, "Title");
        var slug = Similarity.Slugify(title, RequiredClip(topic.AgeWindow, 20, "Age window"));
        var id = Guid.NewGuid();
        var now = DateTime.UtcNow;

        await using var connection = await OpenAsync(write: true, cancellationToken);
        await using var command = new SqlCommand(
            """
            INSERT INTO Topics (
              Id, Slug, AgeWindow, LearningWorld, Subject, Title, Summary, WhyReal, WhatToNotice,
              IsActive, Status, GenerationProvider, GenerationModel, GeneratedAtUtc, CreatedAtUtc, UpdatedAtUtc
            ) VALUES (
              @id, @slug, @window, @world, @subject, @title, @summary, @whyReal, @whatToNotice,
              0, N'draft', @provider, @model, @generatedAt, @now, @now
            )
            """,
            connection);
        command.Parameters.Add("@id", SqlDbType.UniqueIdentifier).Value = id;
        command.Parameters.Add("@slug", SqlDbType.NVarChar, 200).Value = slug;
        command.Parameters.Add("@window", SqlDbType.NVarChar, 20).Value = topic.AgeWindow.Trim();
        command.Parameters.Add("@world", SqlDbType.NVarChar, 50).Value = topic.LearningWorld.Trim();
        command.Parameters.Add("@subject", SqlDbType.NVarChar, 100).Value = Clip(string.IsNullOrWhiteSpace(topic.Subject) ? "Curiosity" : topic.Subject, 100);
        command.Parameters.Add("@title", SqlDbType.NVarChar, 200).Value = title;
        command.Parameters.Add("@summary", SqlDbType.NVarChar, 500).Value = Clip(string.IsNullOrWhiteSpace(topic.Summary) ? title : topic.Summary, 500);
        command.Parameters.Add("@whyReal", SqlDbType.NVarChar, 500).Value = DbNullIfEmpty(Clip(topic.WhyReal, 500));
        command.Parameters.Add("@whatToNotice", SqlDbType.NVarChar, 500).Value = DbNullIfEmpty(Clip(topic.WhatToNotice, 500));
        command.Parameters.Add("@provider", SqlDbType.NVarChar, 50).Value = Clip(topic.Provider, 50);
        command.Parameters.Add("@model", SqlDbType.NVarChar, 100).Value = Clip(topic.Model, 100);
        command.Parameters.Add("@generatedAt", SqlDbType.DateTime2).Value = now;
        command.Parameters.Add("@now", SqlDbType.DateTime2).Value = now;
        await command.ExecuteNonQueryAsync(cancellationToken);
        return (id, slug);
    }

    public async Task SetStatusAsync(Guid id, string status, CancellationToken cancellationToken)
    {
        if (!CatalogueCatalog.IsStatus(status))
        {
            throw new ArgumentException("Status must be draft, approved, or rejected.");
        }

        await using var connection = await OpenAsync(write: true, cancellationToken);
        await using var command = new SqlCommand(
            """
            UPDATE Topics
            SET Status = @status, IsActive = @active, UpdatedAtUtc = @now
            WHERE Id = @id
            """,
            connection);
        command.Parameters.Add("@status", SqlDbType.NVarChar, 20).Value = status;
        command.Parameters.Add("@active", SqlDbType.Bit).Value = status == "approved";
        command.Parameters.Add("@now", SqlDbType.DateTime2).Value = DateTime.UtcNow;
        command.Parameters.Add("@id", SqlDbType.UniqueIdentifier).Value = id;
        var updated = await command.ExecuteNonQueryAsync(cancellationToken);
        if (updated == 0)
        {
            throw new InvalidOperationException("Topic was not found.");
        }
    }

    public async Task<Guid> CreateRunAsync(string ageWindow, int targetCount, string provider, string model, CancellationToken cancellationToken)
    {
        var id = Guid.NewGuid();
        await using var connection = await OpenAsync(write: true, cancellationToken);
        await using var command = new SqlCommand(
            """
            INSERT INTO TopicGenerationRuns (
              Id, AgeWindow, TargetCount, CreatedCount, SkippedSimilar, Provider, Model,
              PromptTokens, CompletionTokens, TotalTokens, Status, CreatedAtUtc
            ) VALUES (
              @id, @age, @target, 0, 0, @provider, @model, 0, 0, 0, N'running', @now
            )
            """,
            connection);
        command.Parameters.Add("@id", SqlDbType.UniqueIdentifier).Value = id;
        command.Parameters.Add("@age", SqlDbType.NVarChar, 20).Value = RequiredClip(ageWindow, 20, "Age window");
        command.Parameters.Add("@target", SqlDbType.Int).Value = targetCount;
        command.Parameters.Add("@provider", SqlDbType.NVarChar, 50).Value = Clip(provider, 50);
        command.Parameters.Add("@model", SqlDbType.NVarChar, 100).Value = Clip(model, 100);
        command.Parameters.Add("@now", SqlDbType.DateTime2).Value = DateTime.UtcNow;
        await command.ExecuteNonQueryAsync(cancellationToken);
        return id;
    }

    public async Task FinishRunAsync(FinishRun update, CancellationToken cancellationToken)
    {
        if (update.Status is not ("completed" or "failed"))
        {
            throw new ArgumentException("Run status must be completed or failed.");
        }

        await using var connection = await OpenAsync(write: true, cancellationToken);
        await using var command = new SqlCommand(
            """
            UPDATE TopicGenerationRuns
            SET CreatedCount = @created,
                SkippedSimilar = @skipped,
                PromptTokens = @prompt,
                CompletionTokens = @completion,
                TotalTokens = @total,
                Status = @status,
                ErrorMessage = @error,
                CompletedAtUtc = @now
            WHERE Id = @id
            """,
            connection);
        command.Parameters.Add("@created", SqlDbType.Int).Value = update.CreatedCount;
        command.Parameters.Add("@skipped", SqlDbType.Int).Value = update.SkippedSimilar;
        command.Parameters.Add("@prompt", SqlDbType.Int).Value = update.PromptTokens;
        command.Parameters.Add("@completion", SqlDbType.Int).Value = update.CompletionTokens;
        command.Parameters.Add("@total", SqlDbType.Int).Value = update.TotalTokens;
        command.Parameters.Add("@status", SqlDbType.NVarChar, 20).Value = update.Status;
        command.Parameters.Add("@error", SqlDbType.NVarChar, 1000).Value = DbNullIfEmpty(Clip(update.ErrorMessage, 1000));
        command.Parameters.Add("@now", SqlDbType.DateTime2).Value = DateTime.UtcNow;
        command.Parameters.Add("@id", SqlDbType.UniqueIdentifier).Value = update.Id;
        await command.ExecuteNonQueryAsync(cancellationToken);
    }

    public async Task<IReadOnlyList<GenerationRun>> ListRunsAsync(int limit, CancellationToken cancellationToken)
    {
        await using var connection = await OpenAsync(write: false, cancellationToken);
        await using var command = new SqlCommand(
            """
            SELECT TOP (@limit)
              Id, AgeWindow, TargetCount, CreatedCount, SkippedSimilar,
              Provider, Model, PromptTokens, CompletionTokens, TotalTokens, Status, ErrorMessage,
              CreatedAtUtc, CompletedAtUtc
            FROM TopicGenerationRuns
            ORDER BY CreatedAtUtc DESC
            """,
            connection);
        command.Parameters.Add("@limit", SqlDbType.Int).Value = Math.Clamp(limit, 1, 200);
        var runs = new List<GenerationRun>();
        await using var reader = await command.ExecuteReaderAsync(cancellationToken);
        while (await reader.ReadAsync(cancellationToken))
        {
            runs.Add(new GenerationRun
            {
                Id = reader.GetGuid(0),
                AgeWindow = reader.GetString(1),
                TargetCount = reader.GetInt32(2),
                CreatedCount = reader.GetInt32(3),
                SkippedSimilar = reader.GetInt32(4),
                Provider = reader.GetString(5),
                Model = reader.GetString(6),
                PromptTokens = reader.GetInt32(7),
                CompletionTokens = reader.GetInt32(8),
                TotalTokens = reader.GetInt32(9),
                Status = reader.GetString(10),
                ErrorMessage = reader.IsDBNull(11) ? null : reader.GetString(11),
                CreatedAtUtc = FormatTimestamp(reader.GetDateTime(12)),
                CompletedAtUtc = reader.IsDBNull(13) ? null : FormatTimestamp(reader.GetDateTime(13)),
            });
        }

        return runs;
    }

    private async Task<SqlConnection> OpenAsync(bool write, CancellationToken cancellationToken)
    {
        var current = options.CurrentValue;
        if (write)
        {
            CatalogueOptions.EnsureWritesAllowed(current);
        }

        var connection = new SqlConnection(current.ActiveConnectionString());
        await connection.OpenAsync(cancellationToken);
        return connection;
    }

    private static async Task<Dictionary<string, int>> CountMapAsync(SqlConnection connection, string sql, CancellationToken cancellationToken)
    {
        await using var command = new SqlCommand(sql, connection);
        var map = new Dictionary<string, int>(StringComparer.Ordinal);
        await using var reader = await command.ExecuteReaderAsync(cancellationToken);
        while (await reader.ReadAsync(cancellationToken))
        {
            map[reader.GetString(0)] = ReadCount(reader, 1);
        }

        return map;
    }

    private static TopicRow ReadTopic(SqlDataReader reader) => new()
    {
        Id = reader.GetGuid(0),
        Slug = reader.GetString(1),
        AgeWindow = reader.GetString(2),
        LearningWorld = reader.GetString(3),
        Subject = reader.GetString(4),
        Title = reader.GetString(5),
        Summary = reader.GetString(6),
        WhyReal = reader.IsDBNull(7) ? null : reader.GetString(7),
        WhatToNotice = reader.IsDBNull(8) ? null : reader.GetString(8),
        IsActive = reader.GetBoolean(9),
        Status = reader.GetString(10),
        GenerationProvider = reader.IsDBNull(11) ? null : reader.GetString(11),
        GenerationModel = reader.IsDBNull(12) ? null : reader.GetString(12),
        GeneratedAtUtc = reader.IsDBNull(13) ? null : FormatTimestamp(reader.GetDateTime(13)),
        CreatedAtUtc = FormatTimestamp(reader.GetDateTime(14)),
        UpdatedAtUtc = FormatTimestamp(reader.GetDateTime(15)),
    };

    private static int ReadCount(SqlDataReader reader, int ordinal)
    {
        var value = reader.GetValue(ordinal);
        return value switch
        {
            int number => number,
            long number => checked((int)number),
            decimal number => (int)number,
            _ => Convert.ToInt32(value, CultureInfo.InvariantCulture),
        };
    }

    private static string FormatTimestamp(DateTime value) =>
        value.ToString("yyyy-MM-ddTHH:mm:ss.fff", CultureInfo.InvariantCulture);

    private static string Clip(string? value, int max)
    {
        var text = (value ?? "").Trim();
        return text.Length <= max ? text : text[..max];
    }

    private static string RequiredClip(string? value, int max, string name)
    {
        var text = Clip(value, max);
        if (text.Length == 0)
        {
            throw new ArgumentException($"{name} is required.");
        }

        return text;
    }

    private static string Trim(string value, int max)
    {
        var text = value.Trim();
        return text.Length <= max ? text : text[..max];
    }

    private static string EscapeLike(string value) =>
        value.Replace("[", "[[]", StringComparison.Ordinal)
            .Replace("%", "[%]", StringComparison.Ordinal)
            .Replace("_", "[_]", StringComparison.Ordinal);

    private static object DbNullIfEmpty(string value) =>
        value.Length == 0 ? DBNull.Value : value;
}

public sealed class TopicFilter
{
    public string? AgeWindow { get; init; }

    public string? Status { get; init; }

    public string? LearningWorld { get; init; }

    public string? Query { get; init; }

    public int? Limit { get; init; }
}

public sealed class TopicRow
{
    public Guid Id { get; init; }

    public string Slug { get; init; } = "";

    public string AgeWindow { get; init; } = "";

    public string LearningWorld { get; init; } = "";

    public string Subject { get; init; } = "";

    public string Title { get; init; } = "";

    public string Summary { get; init; } = "";

    public string? WhyReal { get; init; }

    public string? WhatToNotice { get; init; }

    public bool IsActive { get; init; }

    public string Status { get; init; } = "";

    public string? GenerationProvider { get; init; }

    public string? GenerationModel { get; init; }

    public string? GeneratedAtUtc { get; init; }

    public string CreatedAtUtc { get; init; } = "";

    public string UpdatedAtUtc { get; init; } = "";
}

public sealed class TopicStats
{
    public int Total { get; init; }

    public int LiveApproved { get; init; }

    public int Draft { get; init; }

    public int WithModel { get; init; }

    public Dictionary<string, int> ByAge { get; set; } = new(StringComparer.Ordinal);

    public Dictionary<string, int> ByStatus { get; set; } = new(StringComparer.Ordinal);

    public Dictionary<string, int> ByWorld { get; set; } = new(StringComparer.Ordinal);
}

public sealed class DraftTopic
{
    public required string AgeWindow { get; init; }

    public required string LearningWorld { get; init; }

    public required string Subject { get; init; }

    public required string Title { get; init; }

    public required string Summary { get; init; }

    public required string WhyReal { get; init; }

    public required string WhatToNotice { get; init; }

    public required string Provider { get; init; }

    public required string Model { get; init; }
}

public sealed class FinishRun
{
    public required Guid Id { get; init; }

    public required int CreatedCount { get; init; }

    public required int SkippedSimilar { get; init; }

    public required int PromptTokens { get; init; }

    public required int CompletionTokens { get; init; }

    public required int TotalTokens { get; init; }

    public required string Status { get; init; }

    public string? ErrorMessage { get; init; }
}

public sealed class GenerationRun
{
    public Guid Id { get; init; }

    public string AgeWindow { get; init; } = "";

    public int TargetCount { get; init; }

    public int CreatedCount { get; init; }

    public int SkippedSimilar { get; init; }

    public string Provider { get; init; } = "";

    public string Model { get; init; } = "";

    public int PromptTokens { get; init; }

    public int CompletionTokens { get; init; }

    public int TotalTokens { get; init; }

    public string Status { get; init; } = "";

    public string? ErrorMessage { get; init; }

    public string CreatedAtUtc { get; init; } = "";

    public string? CompletedAtUtc { get; init; }
}

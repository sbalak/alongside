using System.Net;

using Microsoft.Data.SqlClient;

namespace Alongside.Admin.Catalogue;

public sealed class CatalogueOptions
{
    public string Environment { get; set; } = "Local";

    public bool AllowProdWrite { get; set; }

    public string ListenUrl { get; set; } = "http://127.0.0.1:5080";

    public SqlTargetOptions Local { get; set; } = new();

    public SqlTargetOptions Prod { get; set; } = new();

    public AiOptions Ai { get; set; } = new();

    public bool IsProd()
    {
        var value = (Environment ?? "").Trim();
        if (value.Equals("Local", StringComparison.OrdinalIgnoreCase))
        {
            return false;
        }

        if (value.Equals("Prod", StringComparison.OrdinalIgnoreCase)
            || value.Equals("Production", StringComparison.OrdinalIgnoreCase))
        {
            return true;
        }

        throw new InvalidOperationException(
            $"Catalogue:Environment must be Local or Prod. Current value is '{Environment}'.");
    }

    public string ActiveConnectionString()
    {
        var prod = IsProd();
        var value = prod ? Prod.ConnectionString : Local.ConnectionString;
        if (string.IsNullOrWhiteSpace(value))
        {
            var name = prod ? "Prod" : "Local";
            throw new InvalidOperationException($"Catalogue:{name}:ConnectionString is empty.");
        }

        return value;
    }

    public static void EnsureWritesAllowed(CatalogueOptions options)
    {
        if (options.IsProd() && !options.AllowProdWrite)
        {
            throw new InvalidOperationException(
                "PROD writes are blocked. Set Catalogue:AllowProdWrite to true for a controlled production change, or switch Catalogue:Environment to Local.");
        }
    }

    public static CatalogueBanner Describe(CatalogueOptions options)
    {
        try
        {
            var prod = options.IsProd();
            var connectionString = prod ? options.Prod.ConnectionString : options.Local.ConnectionString;
            var (server, database) = ReadConnection(connectionString);
            return new CatalogueBanner(
                prod ? "PROD" : "LOCAL",
                prod ? "prod" : "local",
                server,
                database);
        }
        catch (Exception ex)
        {
            return new CatalogueBanner("INVALID", "prod", ex.Message, "");
        }
    }

    public static (string Server, string Database) ReadConnection(string? connectionString)
    {
        if (string.IsNullOrWhiteSpace(connectionString))
        {
            return ("(unset)", "(unset)");
        }

        try
        {
            var builder = new SqlConnectionStringBuilder(connectionString);
            var server = string.IsNullOrWhiteSpace(builder.DataSource) ? "(unset)" : builder.DataSource;
            var database = string.IsNullOrWhiteSpace(builder.InitialCatalog) ? "(unset)" : builder.InitialCatalog;
            return (server, database);
        }
        catch (ArgumentException)
        {
            return ("(invalid connection string)", "(unset)");
        }
    }

    public static void EnsureLoopbackUrls(string listenUrl)
    {
        var parts = (listenUrl ?? "").Split(';', StringSplitOptions.RemoveEmptyEntries | StringSplitOptions.TrimEntries);
        if (parts.Length == 0)
        {
            throw new InvalidOperationException("Catalogue:ListenUrl is empty. This admin only listens on localhost.");
        }

        foreach (var part in parts)
        {
            if (!Uri.TryCreate(part, UriKind.Absolute, out var uri)
                || !IsLoopbackHost(uri.Host)
                || uri.Scheme is not ("http" or "https"))
            {
                throw new InvalidOperationException(
                    $"Catalogue:ListenUrl must be an http(s) localhost address. Refusing '{part}'.");
            }
        }
    }

    public static bool IsLoopbackAddress(IPAddress? address)
    {
        if (address is null)
        {
            return false;
        }

        if (address.IsIPv4MappedToIPv6)
        {
            address = address.MapToIPv4();
        }

        return IPAddress.IsLoopback(address);
    }

    private static bool IsLoopbackHost(string host) =>
        host.Equals("localhost", StringComparison.OrdinalIgnoreCase)
        || host.Equals("127.0.0.1", StringComparison.OrdinalIgnoreCase)
        || host.Equals("[::1]", StringComparison.OrdinalIgnoreCase)
        || host.Equals("::1", StringComparison.OrdinalIgnoreCase);
}

public sealed class SqlTargetOptions
{
    public string? ConnectionString { get; set; }
}

public sealed class AiOptions
{
    public string Provider { get; set; } = "azure_openai";

    public string? ApiKey { get; set; }

    public string? Model { get; set; }

    public string? BaseUrl { get; set; }

    public decimal EstimateInputPerMillion { get; set; } = 2.50m;

    public decimal EstimateOutputPerMillion { get; set; } = 10.00m;
}

public sealed record CatalogueBanner(string Label, string Css, string Server, string Database);

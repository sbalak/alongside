using Alongside.Admin.Catalogue;

using Microsoft.AspNetCore.Mvc.RazorPages;

namespace Alongside.Admin.Pages;

public sealed class IndexModel(CatalogueStore store) : PageModel
{
    public TopicStats? Stats { get; private set; }

    public IReadOnlyList<CoverageRow> Coverage { get; private set; } = [];

    public string? Error { get; private set; }

    public async Task OnGetAsync(CancellationToken cancellationToken)
    {
        try
        {
            Stats = await store.GetStatsAsync(cancellationToken);
            Coverage = CatalogueCatalog.Ages3To10
                .Select(age =>
                {
                    var count = Stats.ByAge.GetValueOrDefault(age);
                    return new CoverageRow(age, count, CatalogueCatalog.TargetPerAge, Math.Max(CatalogueCatalog.TargetPerAge - count, 0));
                })
                .ToArray();
        }
        catch (Exception ex)
        {
            Error = ex.Message;
        }
    }
}

public sealed record CoverageRow(string AgeWindow, int Count, int Target, int Remaining);

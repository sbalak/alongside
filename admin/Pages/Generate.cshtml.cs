using Alongside.Admin.Catalogue;

using Microsoft.AspNetCore.Http.Timeouts;
using Microsoft.AspNetCore.Mvc;
using Microsoft.AspNetCore.Mvc.RazorPages;

namespace Alongside.Admin.Pages;

[RequestTimeout("Generation")]
public sealed class GenerateModel(CatalogueStore store, TopicGenerator generator) : PageModel
{
    [BindProperty(SupportsGet = true)]
    public string AgeWindow { get; set; } = CatalogueCatalog.Ages3To10[0];

    [BindProperty(SupportsGet = true)]
    public int Count { get; set; } = 25;

    public GenerationEstimate? Estimate { get; private set; }

    public GenerationOutcome? Outcome { get; private set; }

    public string? Error { get; private set; }

    public async Task OnGetAsync(CancellationToken cancellationToken)
    {
        Count = Math.Clamp(Count, 1, CatalogueCatalog.TargetPerAge);
        await LoadEstimateAsync(cancellationToken);
    }

    public async Task<IActionResult> OnPostAsync(CancellationToken cancellationToken)
    {
        Count = Math.Clamp(Count, 1, CatalogueCatalog.TargetPerAge);
        try
        {
            Outcome = await generator.GenerateAsync(AgeWindow, Count, cancellationToken);
        }
        catch (Exception ex)
        {
            Error = ex.Message;
        }

        await LoadEstimateAsync(CancellationToken.None);
        return Page();
    }

    private async Task LoadEstimateAsync(CancellationToken cancellationToken)
    {
        try
        {
            var stats = await store.GetStatsAsync(cancellationToken);
            Estimate = generator.Estimate(AgeWindow, Count, stats);
        }
        catch (Exception ex)
        {
            Error ??= ex.Message;
        }
    }
}

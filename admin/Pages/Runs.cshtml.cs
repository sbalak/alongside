using Alongside.Admin.Catalogue;

using Microsoft.AspNetCore.Mvc.RazorPages;

namespace Alongside.Admin.Pages;

public sealed class RunsModel(CatalogueStore store) : PageModel
{
    public IReadOnlyList<GenerationRun> Runs { get; private set; } = [];

    public string? Error { get; private set; }

    public async Task OnGetAsync(CancellationToken cancellationToken)
    {
        try
        {
            Runs = await store.ListRunsAsync(20, cancellationToken);
        }
        catch (Exception ex)
        {
            Error = ex.Message;
        }
    }
}

using Alongside.Admin.Catalogue;

using Microsoft.AspNetCore.Mvc;
using Microsoft.AspNetCore.Mvc.RazorPages;

namespace Alongside.Admin.Pages;

public sealed class TopicsModel(CatalogueStore store) : PageModel
{
    [BindProperty(SupportsGet = true)]
    public string AgeWindow { get; set; } = "";

    [BindProperty(SupportsGet = true)]
    public string Status { get; set; } = "draft";

    [BindProperty(SupportsGet = true)]
    public string LearningWorld { get; set; } = "";

    [BindProperty(SupportsGet = true)]
    public string Q { get; set; } = "";

    public IReadOnlyList<TopicRow> Topics { get; private set; } = [];

    public string? Error { get; private set; }

    public async Task OnGetAsync(CancellationToken cancellationToken) =>
        await LoadAsync(cancellationToken);

    public async Task<IActionResult> OnPostStatusAsync(Guid id, string nextStatus, CancellationToken cancellationToken)
    {
        try
        {
            await store.SetStatusAsync(id, nextStatus, cancellationToken);
            return RedirectToPage(new { AgeWindow, Status, LearningWorld, Q });
        }
        catch (Exception ex)
        {
            Error = ex.Message;
            await LoadAsync(cancellationToken);
            return Page();
        }
    }

    private async Task LoadAsync(CancellationToken cancellationToken)
    {
        try
        {
            Topics = await store.ListTopicsAsync(new TopicFilter
            {
                AgeWindow = AgeWindow,
                Status = Status,
                LearningWorld = LearningWorld,
                Query = Q,
                Limit = 300,
            }, cancellationToken);
        }
        catch (Exception ex)
        {
            Error = ex.Message;
        }
    }
}

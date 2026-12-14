using Alongside.Admin.Catalogue;

using Microsoft.AspNetCore.Http.Timeouts;

var builder = WebApplication.CreateBuilder(args);
builder.Configuration.AddJsonFile("appsettings.overrides.json", optional: true, reloadOnChange: true);

var listenUrl = builder.Configuration["Catalogue:ListenUrl"];
if (string.IsNullOrWhiteSpace(listenUrl))
{
    listenUrl = "http://127.0.0.1:5080";
}

CatalogueOptions.EnsureLoopbackUrls(listenUrl);
builder.WebHost.UseUrls(listenUrl);

builder.Services.Configure<CatalogueOptions>(builder.Configuration.GetSection("Catalogue"));
builder.Services.AddSingleton<CatalogueStore>();
builder.Services.AddHttpClient<TopicGenerator>(client =>
{
    client.Timeout = TimeSpan.FromMinutes(3);
});
builder.Services.AddRequestTimeouts(options =>
{
    options.AddPolicy("Generation", TimeSpan.FromMinutes(10));
});
builder.Services.AddRazorPages();

var app = builder.Build();

app.Use(async (context, next) =>
{
    if (!CatalogueOptions.IsLoopbackAddress(context.Connection.RemoteIpAddress))
    {
        context.Response.StatusCode = StatusCodes.Status403Forbidden;
        return;
    }

    await next(context);
});

if (!app.Environment.IsDevelopment())
{
    app.UseExceptionHandler("/Error");
}
else
{
    app.UseDeveloperExceptionPage();
}

app.UseRequestTimeouts();
app.UseStaticFiles();
app.UseRouting();
app.MapRazorPages();
app.Run();

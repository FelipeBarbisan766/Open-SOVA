using OpenSova.Api.Repositories;

namespace OpenSova.Api.Services;

// Deletes data older than the retention period, at startup and then every hour.
public class RetentionCleanupService(
    IServiceScopeFactory scopeFactory,
    ILogger<RetentionCleanupService> logger) : BackgroundService
{
    private static readonly TimeSpan Retention = TimeSpan.FromHours(24);
    private static readonly TimeSpan Interval = TimeSpan.FromHours(1);

    protected override async Task ExecuteAsync(CancellationToken stoppingToken)
    {
        using var timer = new PeriodicTimer(Interval);

        do
        {
            try
            {
                await CleanupAsync(stoppingToken);
            }
            catch (Exception exception) when (exception is not OperationCanceledException)
            {
                logger.LogError(exception, "Retention cleanup failed");
            }
        }
        while (await timer.WaitForNextTickAsync(stoppingToken));
    }

    private async Task CleanupAsync(CancellationToken cancellationToken)
    {
        // Repositories are scoped and this service is a singleton, so a scope is needed.
        using var scope = scopeFactory.CreateScope();
        var metrics = scope.ServiceProvider.GetRequiredService<IMetricRepository>();
        var loginEvents = scope.ServiceProvider.GetRequiredService<ILoginEventRepository>();
        var cutoff = DateTime.UtcNow - Retention;

        await metrics.DeleteOlderThanAsync(cutoff, cancellationToken);
        await loginEvents.DeleteOlderThanAsync(cutoff, cancellationToken);
    }
}

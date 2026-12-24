using Microsoft.EntityFrameworkCore;
using OpenSova.Api.Data;
using OpenSova.Api.Models;

namespace OpenSova.Api.Repositories;

public class MetricRepository(AppDbContext context) : IMetricRepository
{
    public async Task AddAsync(Metric metric, CancellationToken cancellationToken)
    {
        context.Metrics.Add(metric);
        await context.SaveChangesAsync(cancellationToken);
    }

    public Task<Metric?> GetLatestAsync(CancellationToken cancellationToken) =>
        context.Metrics
            .AsNoTracking()
            .OrderByDescending(metric => metric.CollectedAtUtc)
            .FirstOrDefaultAsync(cancellationToken);
}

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
    public async Task<List<MetricHistoryPoint>> GetHistoryAsync(string hostname, DateTime since)
    {
        var buckets = await context.Metrics
            .Where(m => m.Hostname == hostname && m.CollectedAtUtc >= since)
            .GroupBy(m => new { m.CollectedAtUtc.Date, m.CollectedAtUtc.Hour, m.CollectedAtUtc.Minute })
            .Select(g => new
            {
                g.Key,
                AverageCpu = g.Average(m => m.CpuUsagePercent),
                MaxCpu = g.Max(m => m.CpuUsagePercent),
                AverageMemory = g.Average(m => m.MemoryUsedPercent),
                MaxMemory = g.Max(m => m.MemoryUsedPercent)
            })
            .ToListAsync();

        return buckets
            .Select(b => new MetricHistoryPoint(
                DateTime.SpecifyKind(b.Key.Date.AddHours(b.Key.Hour).AddMinutes(b.Key.Minute), DateTimeKind.Utc),
                b.AverageCpu, b.MaxCpu, b.AverageMemory, b.MaxMemory))
            .OrderBy(p => p.Timestamp)
            .ToList();
    }

    public Task<int> DeleteOlderThanAsync(DateTime cutoff, CancellationToken cancellationToken) =>
        context.Metrics
            .Where(m => m.CollectedAtUtc < cutoff)
            .ExecuteDeleteAsync(cancellationToken);
}

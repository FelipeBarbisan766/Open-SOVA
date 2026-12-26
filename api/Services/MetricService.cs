using OpenSova.Api.Models;
using OpenSova.Api.Repositories;

namespace OpenSova.Api.Services;

public class MetricService(IMetricRepository repository) : IMetricService
{
    public async Task<Metric> CreateAsync(CreateMetricRequest request, CancellationToken cancellationToken)
    {
        var metric = ToEntity(request);
        await repository.AddAsync(metric, cancellationToken);
        return metric;
    }

    public Task<Metric?> GetLatestAsync(CancellationToken cancellationToken) =>
        repository.GetLatestAsync(cancellationToken);

    private static Metric ToEntity(CreateMetricRequest request) => new()
    {
        Hostname = request.Hostname,
        CollectedAtUtc = request.CollectedAt.UtcDateTime,
        CpuUsagePercent = request.Cpu.UsagePercent,
        CpuAveragePercent = request.Cpu.AveragePercent,
        MemoryTotalBytes = request.Memory.TotalBytes,
        MemoryUsedBytes = request.Memory.UsedBytes,
        MemoryUsedPercent = request.Memory.UsedPercent
    };
    public Task<List<MetricHistoryPoint>> GetHistoryAsync(string hostname, int hours) =>
        repository.GetHistoryAsync(hostname, DateTime.UtcNow.AddHours(-hours));
}

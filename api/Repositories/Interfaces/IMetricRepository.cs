using OpenSova.Api.Models;

namespace OpenSova.Api.Repositories;

public interface IMetricRepository
{
    Task AddAsync(Metric metric, CancellationToken cancellationToken);
    Task<Metric?> GetLatestAsync(CancellationToken cancellationToken);
    Task<List<MetricHistoryPoint>> GetHistoryAsync(string hostname, DateTime since);
    Task<int> DeleteOlderThanAsync(DateTime cutoff, CancellationToken cancellationToken);
}

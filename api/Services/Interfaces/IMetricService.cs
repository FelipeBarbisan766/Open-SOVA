using OpenSova.Api.Models;

namespace OpenSova.Api.Services;

public interface IMetricService
{
    Task<Metric> CreateAsync(CreateMetricRequest request, CancellationToken cancellationToken);
    Task<Metric?> GetLatestAsync(CancellationToken cancellationToken);
    Task<List<MetricHistoryPoint>> GetHistoryAsync(string hostname, int hours);
}

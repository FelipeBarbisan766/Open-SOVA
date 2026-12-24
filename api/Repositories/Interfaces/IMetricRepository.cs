using OpenSova.Api.Models;

namespace OpenSova.Api.Repositories;

public interface IMetricRepository
{
    Task AddAsync(Metric metric, CancellationToken cancellationToken);
    Task<Metric?> GetLatestAsync(CancellationToken cancellationToken);
}

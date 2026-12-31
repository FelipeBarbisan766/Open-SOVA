using OpenSova.Api.Models;

namespace OpenSova.Api.Repositories;

public interface ILoginEventRepository
{
    Task<bool> ExistsAsync(string eventId, CancellationToken cancellationToken);
    Task AddAsync(LoginEvent loginEvent, CancellationToken cancellationToken);
    Task<List<LoginEvent>> GetRecentAsync(DateTime since, int limit, CancellationToken cancellationToken);
    Task<int> DeleteOlderThanAsync(DateTime cutoff, CancellationToken cancellationToken);
}

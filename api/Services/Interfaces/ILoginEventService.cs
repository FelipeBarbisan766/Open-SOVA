using OpenSova.Api.Models;

namespace OpenSova.Api.Services;

public interface ILoginEventService
{
    Task RegisterAsync(CreateLoginEventRequest request, CancellationToken cancellationToken);
    Task<List<LoginEvent>> GetRecentAsync(int limit, CancellationToken cancellationToken);
}

using OpenSova.Api.Models;
using OpenSova.Api.Repositories;

namespace OpenSova.Api.Services;

public class LoginEventService(ILoginEventRepository repository) : ILoginEventService
{
    private static readonly TimeSpan VisibleWindow = TimeSpan.FromHours(24);

    public async Task RegisterAsync(CreateLoginEventRequest request, CancellationToken cancellationToken)
    {
        // The agent may resend an event if it did not receive the response.
        if (await repository.ExistsAsync(request.EventId, cancellationToken))
        {
            return;
        }

        await repository.AddAsync(ToEntity(request), cancellationToken);
    }

    public Task<List<LoginEvent>> GetRecentAsync(int limit, CancellationToken cancellationToken) =>
        repository.GetRecentAsync(DateTime.UtcNow - VisibleWindow, limit, cancellationToken);

    private static LoginEvent ToEntity(CreateLoginEventRequest request) => new()
    {
        EventId = request.EventId,
        Hostname = request.Hostname,
        OccurredAtUtc = request.OccurredAtUtc.UtcDateTime,
        Service = request.Service,
        Username = request.Username ?? string.Empty,
        TargetUser = request.TargetUser ?? string.Empty,
        SourceIp = request.SourceIp ?? string.Empty,
        SourcePort = request.SourcePort,
        AuthMethod = request.AuthMethod ?? string.Empty,
        IsSuccess = request.IsSuccess
    };
}

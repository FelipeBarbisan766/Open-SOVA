using Microsoft.EntityFrameworkCore;
using OpenSova.Api.Data;
using OpenSova.Api.Models;

namespace OpenSova.Api.Repositories;

public class LoginEventRepository(AppDbContext context) : ILoginEventRepository
{
    public Task<bool> ExistsAsync(string eventId, CancellationToken cancellationToken) =>
        context.LoginEvents.AnyAsync(login => login.EventId == eventId, cancellationToken);

    public async Task AddAsync(LoginEvent loginEvent, CancellationToken cancellationToken)
    {
        context.LoginEvents.Add(loginEvent);
        await context.SaveChangesAsync(cancellationToken);
    }

    public Task<List<LoginEvent>> GetRecentAsync(DateTime since, int limit, CancellationToken cancellationToken) =>
        context.LoginEvents
            .AsNoTracking()
            .Where(login => login.OccurredAtUtc >= since)
            .OrderByDescending(login => login.OccurredAtUtc)
            .Take(limit)
            .ToListAsync(cancellationToken);

    public Task<int> DeleteOlderThanAsync(DateTime cutoff, CancellationToken cancellationToken) =>
        context.LoginEvents
            .Where(login => login.OccurredAtUtc < cutoff)
            .ExecuteDeleteAsync(cancellationToken);
}

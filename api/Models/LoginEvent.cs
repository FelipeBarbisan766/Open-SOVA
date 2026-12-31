namespace OpenSova.Api.Models;

// Database entity: one row per authentication attempt.
public class LoginEvent
{
    public long Id { get; set; }
    public required string EventId { get; set; }
    public required string Hostname { get; set; }
    public DateTime OccurredAtUtc { get; set; }
    public required string Service { get; set; }
    public required string Username { get; set; }
    public required string TargetUser { get; set; }
    public required string SourceIp { get; set; }
    public int SourcePort { get; set; }
    public required string AuthMethod { get; set; }
    public bool IsSuccess { get; set; }
}

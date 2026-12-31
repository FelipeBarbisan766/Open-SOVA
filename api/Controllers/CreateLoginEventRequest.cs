using System.ComponentModel.DataAnnotations;

namespace OpenSova.Api.Models;

// Mirrors the JSON sent by the agent (logs/event.go).
public record CreateLoginEventRequest
{
    [Required]
    public required string EventId { get; init; }

    [Required]
    public required string Hostname { get; init; }

    public required DateTimeOffset OccurredAtUtc { get; init; }

    [Required]
    public required string Service { get; init; }

    // Nullable on purpose: these can be empty (e.g. sudo has no source IP),
    // and a 400 response makes the agent drop the event.
    public string? Username { get; init; }
    public string? TargetUser { get; init; }
    public string? SourceIp { get; init; }
    public string? AuthMethod { get; init; }

    [Range(0, 65535)]
    public int SourcePort { get; init; }

    public required bool IsSuccess { get; init; }
}

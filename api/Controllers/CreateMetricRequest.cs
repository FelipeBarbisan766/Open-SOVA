using System.ComponentModel.DataAnnotations;

namespace OpenSova.Api.Models;

// Mirrors the JSON sent by the agent (sender/payload.go).
public record CreateMetricRequest
{
    [Required]
    public required string Hostname { get; init; }

    public required DateTimeOffset CollectedAt { get; init; }

    [Required]
    public required CpuMetricsRequest Cpu { get; init; }

    [Required]
    public required MemoryMetricsRequest Memory { get; init; }
}

public record CpuMetricsRequest
{
    [Range(0, 100)]
    public required double UsagePercent { get; init; }

    [Range(0, 100)]
    public required double AveragePercent { get; init; }
}

public record MemoryMetricsRequest
{
    [Range(0, long.MaxValue)]
    public required long TotalBytes { get; init; }

    [Range(0, long.MaxValue)]
    public required long UsedBytes { get; init; }

    [Range(0, 100)]
    public required double UsedPercent { get; init; }
}

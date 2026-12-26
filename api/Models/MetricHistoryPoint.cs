namespace OpenSova.Api.Models;

public record MetricHistoryPoint(
    DateTime Timestamp,
    double AverageCpu,
    double MaxCpu,
    double AverageMemory,
    double MaxMemory);
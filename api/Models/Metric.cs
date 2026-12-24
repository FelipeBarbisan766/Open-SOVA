namespace OpenSova.Api.Models;

// Database entity: one row per collection.
public class Metric
{
    public long Id { get; set; }
    public required string Hostname { get; set; }
    public DateTime CollectedAtUtc { get; set; }
    public double CpuUsagePercent { get; set; }
    public double CpuAveragePercent { get; set; }
    public long MemoryTotalBytes { get; set; }
    public long MemoryUsedBytes { get; set; }
    public double MemoryUsedPercent { get; set; }
}

using Microsoft.EntityFrameworkCore;
using OpenSova.Api.Models;

namespace OpenSova.Api.Data;

public class AppDbContext(DbContextOptions<AppDbContext> options) : DbContext(options)
{
    public DbSet<Metric> Metrics => Set<Metric>();

    protected override void OnModelCreating(ModelBuilder modelBuilder)
    {
        modelBuilder.Entity<Metric>().HasIndex(metric => metric.CollectedAtUtc);
        modelBuilder.Entity<Metric>().HasIndex(m => new { m.Hostname, m.CollectedAtUtc });
    }
}

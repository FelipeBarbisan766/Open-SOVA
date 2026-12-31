using Microsoft.EntityFrameworkCore;
using Microsoft.EntityFrameworkCore.Storage.ValueConversion;
using OpenSova.Api.Models;

namespace OpenSova.Api.Data;

public class AppDbContext(DbContextOptions<AppDbContext> options) : DbContext(options)
{
    public DbSet<Metric> Metrics => Set<Metric>();
    public DbSet<LoginEvent> LoginEvents => Set<LoginEvent>();

    protected override void OnModelCreating(ModelBuilder modelBuilder)
    {
        // SQLite does not store the DateTime kind, so it is restored as UTC on read.
        var utcConverter = new ValueConverter<DateTime, DateTime>(
            value => value,
            value => DateTime.SpecifyKind(value, DateTimeKind.Utc));

        modelBuilder.Entity<Metric>().HasIndex(metric => metric.CollectedAtUtc);
        modelBuilder.Entity<Metric>().HasIndex(metric => new { metric.Hostname, metric.CollectedAtUtc });
        modelBuilder.Entity<Metric>().Property(metric => metric.CollectedAtUtc).HasConversion(utcConverter);

        modelBuilder.Entity<LoginEvent>().HasIndex(login => login.EventId).IsUnique();
        modelBuilder.Entity<LoginEvent>().HasIndex(login => login.OccurredAtUtc);
        modelBuilder.Entity<LoginEvent>().Property(login => login.OccurredAtUtc).HasConversion(utcConverter);
    }
}

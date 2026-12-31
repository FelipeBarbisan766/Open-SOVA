using Microsoft.EntityFrameworkCore;
using OpenSova.Api.Data;
using OpenSova.Api.Repositories;
using OpenSova.Api.Services;

var builder = WebApplication.CreateBuilder(args);

builder.Services.AddControllers();
builder.Services.AddOpenApi();

builder.Services.AddDbContext<AppDbContext>(options =>
    options.UseSqlite(builder.Configuration.GetConnectionString("Default") ?? "Data Source=opensova.db"));

builder.Services.AddScoped<IMetricRepository, MetricRepository>();
builder.Services.AddScoped<IMetricService, MetricService>();
builder.Services.AddScoped<ILoginEventRepository, LoginEventRepository>();
builder.Services.AddScoped<ILoginEventService, LoginEventService>();
builder.Services.AddHostedService<RetentionCleanupService>();

builder.Services.AddCors(options =>
    options.AddPolicy("Dashboard", policy => policy
        .WithOrigins("http://localhost:4200")
        .AllowAnyHeader()
        .AllowAnyMethod()));

var app = builder.Build();

if (app.Environment.IsDevelopment())
{
    app.MapOpenApi();
}

app.UseCors("Dashboard");

app.MapControllers();

app.Run();

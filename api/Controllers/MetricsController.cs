using System.ComponentModel.DataAnnotations;
using Microsoft.AspNetCore.Mvc;
using OpenSova.Api.Models;
using OpenSova.Api.Services;

namespace OpenSova.Api.Controllers;

[ApiController]
[Route("api/metrics")]
public class MetricsController(IMetricService service) : ControllerBase
{
    [HttpPost]
    public async Task<ActionResult<Metric>> Create(CreateMetricRequest request, CancellationToken cancellationToken)
    {
        var metric = await service.CreateAsync(request, cancellationToken);
        return CreatedAtAction(nameof(GetLatest), metric);
    }

    [HttpGet("latest")]
    public async Task<ActionResult<Metric>> GetLatest(CancellationToken cancellationToken)
    {
        var metric = await service.GetLatestAsync(cancellationToken);
        return metric is null ? NotFound() : Ok(metric);
    }
    [HttpGet("history")]
    public async Task<ActionResult<List<MetricHistoryPoint>>> GetHistory(
        [FromQuery, Required] string hostname,
        [FromQuery, Range(1, 24)] int hours = 24)
    {
        return Ok(await service.GetHistoryAsync(hostname, hours));
    }
}

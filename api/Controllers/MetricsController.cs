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
}

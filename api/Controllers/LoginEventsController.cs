using System.ComponentModel.DataAnnotations;
using Microsoft.AspNetCore.Mvc;
using OpenSova.Api.Models;
using OpenSova.Api.Services;

namespace OpenSova.Api.Controllers;

[ApiController]
[Route("api/login-events")]
public class LoginEventsController(ILoginEventService service) : ControllerBase
{
    [HttpPost]
    public async Task<IActionResult> Create(CreateLoginEventRequest request, CancellationToken cancellationToken)
    {
        await service.RegisterAsync(request, cancellationToken);
        return Ok();
    }

    [HttpGet]
    public async Task<ActionResult<List<LoginEvent>>> GetRecent(
        CancellationToken cancellationToken,
        [FromQuery, Range(1, 500)] int limit = 100)
    {
        return Ok(await service.GetRecentAsync(limit, cancellationToken));
    }
}
